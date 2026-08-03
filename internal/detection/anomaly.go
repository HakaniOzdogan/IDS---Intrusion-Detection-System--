package detection

import (
	"fmt"
	"math"
	"sync"
	"time"

	"github.com/Hakan/go-ids/internal/core"
)

// ewmaAlpha weights how fast the per-IP rate baseline adapts to new
// samples. Low so a single burst doesn't immediately redefine "normal" for
// that IP — the baseline is what an attacker's burst is compared *against*.
const ewmaAlpha = 0.1

// rateWindow is the window packet timestamps are kept in to compute an
// IP's current packets/sec rate.
const rateWindow = 10 * time.Second

// minSamplesBeforeAlerting guards against alerting during an IP's warm-up
// period, when the baseline hasn't seen enough samples to be meaningful
// (an empty/near-empty baseline makes the very first packets look like a
// huge deviation).
const minSamplesBeforeAlerting = 5

type ipState struct {
	mu          sync.Mutex
	timestamps  []time.Time // recent packet times, for rate calculation
	mean        float64     // EWMA of packets/sec
	variance    float64     // EWMA of squared deviation
	samples     int
	lastUpdate  time.Time         // when the baseline was last folded in, see baselineUpdateInterval
	seenPorts   map[int]time.Time // port -> first-seen time, for the scan window
	scanAlerted bool
}

// baselineUpdateInterval caps how often the EWMA baseline itself is
// updated, independent of how often Detect is called. Without this, a
// baseline updated on every single packet adapts to a burst just as fast
// as it adapts to genuinely gradual traffic growth — by the time enough
// packets have arrived to be statistically convincing, the baseline has
// already chased the spike and absorbed it as "normal". Decoupling the two
// is standard practice for EWMA-based rate anomaly detection.
const baselineUpdateInterval = time.Second

// AnomalyConfig holds the tunable thresholds; these come from
// config.ThresholdsConfig so operators can retune detection sensitivity
// without a rebuild.
type AnomalyConfig struct {
	ZScoreThreshold       float64
	PortScanWindow        time.Duration
	PortScanDistinctPorts int
}

// AnomalyDetector flags two kinds of statistical deviation per source IP:
// a packet-rate spike (z-score against an EWMA baseline) and a port scan
// (too many distinct destination ports in too short a window).
type AnomalyDetector struct {
	cfg  AnomalyConfig
	mu   sync.Mutex
	byIP map[string]*ipState
}

// NewAnomalyDetector builds an AnomalyDetector with the given thresholds.
func NewAnomalyDetector(cfg AnomalyConfig) *AnomalyDetector {
	return &AnomalyDetector{cfg: cfg, byIP: make(map[string]*ipState)}
}

func (d *AnomalyDetector) stateFor(ip string) *ipState {
	d.mu.Lock()
	defer d.mu.Unlock()
	st, ok := d.byIP[ip]
	if !ok {
		st = &ipState{seenPorts: make(map[int]time.Time)}
		d.byIP[ip] = st
	}
	return st
}

// Detect updates e.SourceIP's baseline/window state and returns any alerts
// triggered by this event.
func (d *AnomalyDetector) Detect(e core.Event) ([]core.Alert, error) {
	if e.SourceIP == "" {
		return nil, nil
	}
	ts := e.Timestamp
	if ts.IsZero() {
		ts = time.Now()
	}

	st := d.stateFor(e.SourceIP)
	st.mu.Lock()
	defer st.mu.Unlock()

	var alerts []core.Alert

	if a := d.checkRate(e, st, ts); a != nil {
		alerts = append(alerts, *a)
	}
	if port, ok := portFromEvent(e); ok {
		if a := d.checkPortScan(e, st, ts, port); a != nil {
			alerts = append(alerts, *a)
		}
	}

	return alerts, nil
}

func portFromEvent(e core.Event) (int, bool) {
	port, ok := e.Metadata["dst_port"].(int)
	return port, ok
}

// checkRate computes the z-score of the current packet rate against st's
// running baseline, *before* folding the current sample into that
// baseline — comparing a spike against the baseline it caused would mask
// the spike.
func (d *AnomalyDetector) checkRate(e core.Event, st *ipState, ts time.Time) *core.Alert {
	st.timestamps = append(st.timestamps, ts)
	cutoff := ts.Add(-rateWindow)
	kept := st.timestamps[:0]
	for _, t := range st.timestamps {
		if t.After(cutoff) {
			kept = append(kept, t)
		}
	}
	st.timestamps = kept
	rate := float64(len(st.timestamps)) / rateWindow.Seconds()

	var alert *core.Alert
	if st.samples >= minSamplesBeforeAlerting && st.variance > 0 {
		z := (rate - st.mean) / math.Sqrt(st.variance)
		if z > d.cfg.ZScoreThreshold {
			alert = &core.Alert{
				ID:        fmt.Sprintf("alert-anomaly-rate-%s-%d", e.SourceIP, ts.UnixNano()),
				Timestamp: ts,
				Title:     "Anormal paket oranı",
				Severity:  core.SeverityMedium,
				Score:     severityScore(core.SeverityMedium),
				SourceIP:  e.SourceIP,
				Category:  "rate_anomaly",
				EventIDs:  []string{e.ID},
			}
		}
	}

	// The baseline itself only updates once per baselineUpdateInterval, using
	// the sample that was just evaluated — see baselineUpdateInterval's doc
	// comment for why this must be decoupled from Detect's call frequency.
	if st.samples == 0 {
		st.mean = rate
		st.lastUpdate = ts
		st.samples++
	} else if ts.Sub(st.lastUpdate) >= baselineUpdateInterval {
		delta := rate - st.mean
		st.mean += ewmaAlpha * delta
		st.variance = (1 - ewmaAlpha) * (st.variance + ewmaAlpha*delta*delta)
		st.lastUpdate = ts
		st.samples++
	}

	return alert
}

// checkPortScan records port as seen from e.SourceIP and alerts once when
// the number of distinct ports touched within the configured window
// reaches the threshold. It alerts exactly once per crossing (not on every
// subsequent packet) via scanAlerted, reset when the window empties back
// below threshold.
func (d *AnomalyDetector) checkPortScan(e core.Event, st *ipState, ts time.Time, port int) *core.Alert {
	st.seenPorts[port] = ts

	cutoff := ts.Add(-d.cfg.PortScanWindow)
	for p, seenAt := range st.seenPorts {
		if seenAt.Before(cutoff) {
			delete(st.seenPorts, p)
		}
	}

	distinct := len(st.seenPorts)
	if distinct < d.cfg.PortScanDistinctPorts {
		st.scanAlerted = false
		return nil
	}
	if st.scanAlerted {
		return nil
	}
	st.scanAlerted = true

	return &core.Alert{
		ID:        fmt.Sprintf("alert-anomaly-portscan-%s-%d", e.SourceIP, ts.UnixNano()),
		Timestamp: ts,
		Title:     "Olası port taraması",
		Severity:  core.SeverityHigh,
		Score:     severityScore(core.SeverityHigh),
		SourceIP:  e.SourceIP,
		Category:  "port_scan",
		EventIDs:  []string{e.ID},
	}
}
