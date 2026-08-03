package integration

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/google/gopacket/layers"

	"github.com/Hakan/go-ids/internal/core"
	"github.com/Hakan/go-ids/internal/storage"
)

func tcpPort(p int) layers.TCPPort { return layers.TCPPort(p) }

func alertFilterLast24h() storage.AlertFilter {
	return storage.AlertFilter{From: nullTimeNow(-24 * time.Hour)}
}

// Senaryo 1: Port taraması -> NIDS tespit -> Correlation -> Alert -> Panel +
// Webhook bildirimi.
func TestScenarioPortScan(t *testing.T) {
	sys := newTestSystem(t)
	const attacker = "203.0.113.10"

	for _, port := range []int{20, 21, 22, 23, 24, 25} {
		sys.nidsSensor.Submit(synthTCPPacket(t, attacker, "10.0.0.100", tcpPort(port)), time.Now())
	}

	a := waitForAlert(t, sys.webhook.alerts, 3*time.Second, func(a core.Alert) bool {
		return a.Category == "port_scan" && a.SourceIP == attacker
	})
	if a.Severity != core.SeverityHigh {
		t.Errorf("port scan alert severity = %q, want high", a.Severity)
	}

	stored, err := sys.store.QueryAlerts(storage.AlertFilter{SourceIP: attacker})
	if err != nil {
		t.Fatalf("QueryAlerts: %v", err)
	}
	if len(stored) == 0 {
		t.Fatal("expected the port scan alert to be persisted to storage")
	}
}

// Senaryo 2: SSH brute-force -> HIDS tespit -> Correlation -> Alert.
func TestScenarioSSHBruteForce(t *testing.T) {
	sys := newTestSystem(t)
	dir := t.TempDir()
	// Registered after TempDir, so (per t.Cleanup's LIFO order) this closes
	// the tailer's open file handle before TempDir tries to remove it —
	// otherwise the removal fails on Windows, where an open file can't be
	// deleted out from under its handle.
	t.Cleanup(func() { sys.hidsSensor.Close() })

	authLog := filepath.Join(dir, "auth.log")
	if err := os.WriteFile(authLog, nil, 0o644); err != nil {
		t.Fatalf("create auth.log: %v", err)
	}
	if err := sys.hidsSensor.WatchLogFile(authLog); err != nil {
		t.Fatalf("WatchLogFile: %v", err)
	}

	const attacker = "198.51.100.23"
	f, err := os.OpenFile(authLog, os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		t.Fatalf("open auth.log: %v", err)
	}
	for i := 0; i < 3; i++ {
		line := "<38>Jan 15 10:23:4" + string(rune('0'+i)) + " host sshd[1]: Failed password for root from " + attacker + " port 22 ssh2\n"
		if _, err := f.WriteString(line); err != nil {
			t.Fatalf("write auth.log: %v", err)
		}
	}
	f.Close()

	bruteForce := waitForAlert(t, sys.webhook.alerts, 5*time.Second, func(a core.Alert) bool {
		return a.RuleID == "chain-ssh-bruteforce" && a.SourceIP == attacker
	})
	if bruteForce.Severity != core.SeverityHigh {
		t.Errorf("brute-force alert severity = %q, want high", bruteForce.Severity)
	}
	if len(bruteForce.EventIDs) < 3 {
		t.Errorf("brute-force alert should reference at least 3 events, got %v", bruteForce.EventIDs)
	}
}

// Senaryo 3: Kritik dosya değişikliği (FIM) -> Alert -> Storage'a yazılma ->
// Panelde geçmiş sorguda görünme.
func TestScenarioFIMChangeIsQueryable(t *testing.T) {
	sys := newTestSystem(t)
	dir := t.TempDir()
	t.Cleanup(func() { sys.hidsSensor.Close() })
	critical := filepath.Join(dir, "critical.conf")
	if err := os.WriteFile(critical, []byte("original"), 0o644); err != nil {
		t.Fatalf("write critical.conf: %v", err)
	}
	if err := sys.hidsSensor.WatchFileIntegrity([]string{critical}); err != nil {
		t.Fatalf("WatchFileIntegrity: %v", err)
	}

	if err := os.WriteFile(critical, []byte("tampered"), 0o644); err != nil {
		t.Fatalf("modify critical.conf: %v", err)
	}

	a := waitForAlert(t, sys.console.alerts, 3*time.Second, func(a core.Alert) bool {
		return a.RuleID == "sig-test-004"
	})

	// "Panelde geçmiş sorguda görünme": query storage the way the panel's
	// history view would — last 24h, no other filters.
	rows, err := sys.store.QueryAlerts(alertFilterLast24h())
	if err != nil {
		t.Fatalf("QueryAlerts: %v", err)
	}
	found := false
	for _, r := range rows {
		if r.ID == a.ID {
			found = true
		}
	}
	if !found {
		t.Fatalf("alert %q not retrievable via storage query, got %d rows", a.ID, len(rows))
	}
}

// Senaryo 4: Karma saldırı — NIDS (port taraması) + HIDS (SSH başarısız
// giriş + FIM değişikliği) event'lerinin birlikte tek bir korelasyon
// zincirinde birleştiği çok adımlı senaryo.
func TestScenarioMixedNIDSHIDSCorrelation(t *testing.T) {
	sys := newTestSystem(t)
	const attacker = "192.0.2.55"
	sys.hidsSensor.HostIP = attacker // see hids.Sensor.HostIP's doc comment

	dir := t.TempDir()
	t.Cleanup(func() { sys.hidsSensor.Close() })
	authLog := filepath.Join(dir, "auth.log")
	critical := filepath.Join(dir, "critical.conf")
	if err := os.WriteFile(authLog, nil, 0o644); err != nil {
		t.Fatalf("create auth.log: %v", err)
	}
	if err := os.WriteFile(critical, []byte("original"), 0o644); err != nil {
		t.Fatalf("write critical.conf: %v", err)
	}
	if err := sys.hidsSensor.WatchLogFile(authLog); err != nil {
		t.Fatalf("WatchLogFile: %v", err)
	}
	if err := sys.hidsSensor.WatchFileIntegrity([]string{critical}); err != nil {
		t.Fatalf("WatchFileIntegrity: %v", err)
	}

	// Step 1: port scan.
	for _, port := range []int{80, 81, 82, 83, 84, 85} {
		sys.nidsSensor.Submit(synthTCPPacket(t, attacker, "10.0.0.100", tcpPort(port)), time.Now())
	}
	waitForAlert(t, sys.webhook.alerts, 3*time.Second, func(a core.Alert) bool {
		return a.Category == "port_scan" && a.SourceIP == attacker
	})

	// Step 2: SSH failure from the same attacker.
	f, err := os.OpenFile(authLog, os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		t.Fatalf("open auth.log: %v", err)
	}
	if _, err := f.WriteString("<38>Jan 15 10:23:45 host sshd[1]: Failed password for root from " + attacker + " port 22 ssh2\n"); err != nil {
		t.Fatalf("write auth.log: %v", err)
	}
	f.Close()

	// Step 3: FIM change on the (attacker-tagged, for this test) host.
	if err := os.WriteFile(critical, []byte("tampered"), 0o644); err != nil {
		t.Fatalf("modify critical.conf: %v", err)
	}

	full := waitForAlert(t, sys.webhook.alerts, 5*time.Second, func(a core.Alert) bool {
		return a.RuleID == "chain-attack-sequence"
	})
	if full.Severity != core.SeverityHigh && full.Severity != core.SeverityCritical {
		t.Errorf("full-chain alert severity = %q, want high or critical", full.Severity)
	}
	if len(full.EventIDs) < 3 {
		t.Errorf("full-chain alert should reference events from all 3 steps, got %v", full.EventIDs)
	}
}
