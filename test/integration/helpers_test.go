// Package integration wires every module together the way idsd's main.go
// does (see cmd/idsd/wiring.go) and drives it with realistic synthetic
// input, per md/10-INTEGRATION-TESTING.md. Unit tests already proved each
// module correct in isolation; these prove the modules are wired correctly
// to each other.
package integration

import (
	"database/sql"
	"net"
	"path/filepath"
	"testing"
	"time"

	"github.com/google/gopacket"
	"github.com/google/gopacket/layers"

	"github.com/Hakan/go-ids/internal/alerting"
	"github.com/Hakan/go-ids/internal/core"
	"github.com/Hakan/go-ids/internal/correlation"
	"github.com/Hakan/go-ids/internal/detection"
	"github.com/Hakan/go-ids/internal/hids"
	"github.com/Hakan/go-ids/internal/nids"
	"github.com/Hakan/go-ids/internal/pipeline"
	"github.com/Hakan/go-ids/internal/storage"
)

func nullTimeNow(offset time.Duration) sql.NullTime {
	return sql.NullTime{Time: time.Now().Add(offset), Valid: true}
}

// rulesPath is the project's real signature rule set (configs/rules.yaml),
// not a test fixture — these scenarios exercise the rules idsd actually
// ships with.
const rulesPath = "../../configs/rules.yaml"

type recordingNotifier struct {
	alerts chan core.Alert
}

func newRecordingNotifier() *recordingNotifier {
	return &recordingNotifier{alerts: make(chan core.Alert, 64)}
}

func (r *recordingNotifier) Notify(a core.Alert) error {
	r.alerts <- a
	return nil
}

// testSystem bundles one fully-wired pipeline (detection + correlation +
// alerting + storage) plus the sensors feeding it, so each scenario test
// can just inject input and assert on outcomes.
type testSystem struct {
	t   *testing.T
	bus *core.EventBus
	p   *pipeline.Pipeline

	store   *storage.Store
	console *recordingNotifier
	webhook *recordingNotifier

	nidsSensor *nids.Sensor
	hidsSensor *hids.Sensor
}

func newTestSystem(t *testing.T) *testSystem {
	t.Helper()

	dbPath := filepath.Join(t.TempDir(), "integration.db")
	store, err := storage.Open(dbPath)
	if err != nil {
		t.Fatalf("storage.Open: %v", err)
	}
	t.Cleanup(func() { store.Close() })

	sig, err := detection.NewSignatureDetector(rulesPath, nil)
	if err != nil {
		t.Fatalf("NewSignatureDetector: %v", err)
	}
	t.Cleanup(func() { sig.Close() })

	anomaly := detection.NewAnomalyDetector(detection.AnomalyConfig{
		ZScoreThreshold:       3.0,
		PortScanWindow:        10 * time.Second,
		PortScanDistinctPorts: 5,
	})
	engine := detection.NewEngine(nil, sig, anomaly)

	corrWindow := time.Minute
	corrEngine := correlation.NewCorrelationEngine(correlation.EngineConfig{
		Window: corrWindow,
		Rules: []correlation.ChainRule{
			{
				ID:         "chain-attack-sequence",
				Name:       "Port taraması -> SSH başarısız giriş -> FIM değişikliği",
				Categories: []string{"port_scan", "ssh_login_fail", "fim_change"},
				Window:     corrWindow,
			},
			{
				ID:         "chain-ssh-bruteforce",
				Name:       "Tekrarlanan SSH başarısız giriş denemeleri",
				Categories: []string{"ssh_login_fail", "ssh_login_fail", "ssh_login_fail"},
				Window:     30 * time.Second,
			},
		},
		// Repeated/combined signals should score higher than a plain average
		// of the underlying (often individually low-severity) alerts would —
		// see internal/correlation/scoring.go.
		CategoryWeights: map[string]float64{"ssh_login_fail": 3.0},
	})

	console := newRecordingNotifier()
	webhook := newRecordingNotifier()
	mgr := alerting.NewManager(alerting.ManagerConfig{
		Dedup: alerting.NewDeduplicator(time.Millisecond), // don't suppress anything in these tests
		Routes: []alerting.ChannelRoute{
			{Name: "console", Severities: []core.Severity{core.SeverityLow, core.SeverityMedium, core.SeverityHigh, core.SeverityCritical}},
			{Name: "webhook", Severities: []core.Severity{core.SeverityHigh, core.SeverityCritical}},
		},
		Notifiers: map[string]core.Notifier{"console": console, "webhook": webhook},
	}, nil)

	p := pipeline.New(pipeline.Config{
		Engine:      engine,
		Correlation: corrEngine,
		Alerting:    mgr,
		Store:       store,
	})

	bus := core.NewEventBus(1024)
	pipelineEvents, _ := bus.Subscribe()
	go p.Run(pipelineEvents)

	return &testSystem{
		t: t, bus: bus, p: p,
		store: store, console: console, webhook: webhook,
		nidsSensor: nids.NewSensor(bus, nil),
		hidsSensor: hids.NewSensor(bus, nil),
	}
}

// waitForAlert reads from ch until it sees an alert matching want, or fails
// the test after timeout. Other, unrelated alerts on the same channel are
// drained and ignored — a scenario naturally produces several alerts (each
// underlying detection plus the correlated one), and tests only care about
// specific ones arriving.
func waitForAlert(t *testing.T, ch <-chan core.Alert, timeout time.Duration, want func(core.Alert) bool) core.Alert {
	t.Helper()
	deadline := time.After(timeout)
	for {
		select {
		case a := <-ch:
			if want(a) {
				return a
			}
		case <-deadline:
			t.Fatal("timed out waiting for expected alert")
			return core.Alert{}
		}
	}
}

func synthTCPPacket(t *testing.T, srcIP, dstIP string, dstPort layers.TCPPort) []byte {
	t.Helper()
	eth := &layers.Ethernet{
		SrcMAC:       net.HardwareAddr{0x00, 0x01, 0x02, 0x03, 0x04, 0x05},
		DstMAC:       net.HardwareAddr{0x00, 0x0a, 0x0b, 0x0c, 0x0d, 0x0e},
		EthernetType: layers.EthernetTypeIPv4,
	}
	ip := &layers.IPv4{
		Version: 4, TTL: 64,
		SrcIP: net.ParseIP(srcIP).To4(), DstIP: net.ParseIP(dstIP).To4(),
		Protocol: layers.IPProtocolTCP,
	}
	tcp := &layers.TCP{SrcPort: 51234, DstPort: dstPort, SYN: true}
	if err := tcp.SetNetworkLayerForChecksum(ip); err != nil {
		t.Fatalf("SetNetworkLayerForChecksum: %v", err)
	}

	buf := gopacket.NewSerializeBuffer()
	opts := gopacket.SerializeOptions{ComputeChecksums: true, FixLengths: true}
	if err := gopacket.SerializeLayers(buf, opts, eth, ip, tcp); err != nil {
		t.Fatalf("SerializeLayers: %v", err)
	}
	return buf.Bytes()
}
