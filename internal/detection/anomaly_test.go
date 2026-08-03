package detection

import (
	"testing"
	"time"

	"github.com/Hakan/go-ids/internal/core"
)

func testAnomalyConfig() AnomalyConfig {
	return AnomalyConfig{
		ZScoreThreshold:       3.0,
		PortScanWindow:        10 * time.Second,
		PortScanDistinctPorts: 5,
	}
}

func TestAnomalyDetectorPortScan(t *testing.T) {
	d := NewAnomalyDetector(testAnomalyConfig())
	base := time.Now()

	var lastAlerts []core.Alert
	for i, port := range []int{1, 2, 3, 4, 5, 6} {
		e := core.Event{
			ID:        "evt",
			SourceIP:  "10.0.0.9",
			Timestamp: base.Add(time.Duration(i) * time.Millisecond),
			Metadata:  map[string]any{"dst_port": port},
		}
		alerts, err := d.Detect(e)
		if err != nil {
			t.Fatalf("Detect: %v", err)
		}
		if len(alerts) > 0 {
			lastAlerts = alerts
		}
	}

	if len(lastAlerts) != 1 || lastAlerts[0].Severity != core.SeverityHigh {
		t.Fatalf("expected exactly one high-severity port scan alert, got %+v", lastAlerts)
	}

	// A further packet on an already-alerted, still-active scan must not
	// alert again (avoid a flood of duplicate alerts for one ongoing scan).
	e := core.Event{ID: "evt2", SourceIP: "10.0.0.9", Timestamp: base.Add(7 * time.Millisecond), Metadata: map[string]any{"dst_port": 7}}
	if alerts, _ := d.Detect(e); len(alerts) != 0 {
		t.Fatalf("expected no repeat alert for ongoing scan, got %+v", alerts)
	}
}

func TestAnomalyDetectorPortScanBelowThresholdNoAlert(t *testing.T) {
	d := NewAnomalyDetector(testAnomalyConfig())
	base := time.Now()

	for i, port := range []int{1, 2, 3} { // below PortScanDistinctPorts=5
		e := core.Event{
			ID:        "evt",
			SourceIP:  "10.0.0.5",
			Timestamp: base.Add(time.Duration(i) * time.Millisecond),
			Metadata:  map[string]any{"dst_port": port},
		}
		alerts, err := d.Detect(e)
		if err != nil {
			t.Fatalf("Detect: %v", err)
		}
		if len(alerts) != 0 {
			t.Fatalf("unexpected alert below threshold: %+v", alerts)
		}
	}
}

func TestAnomalyDetectorRateSpike(t *testing.T) {
	d := NewAnomalyDetector(testAnomalyConfig())
	base := time.Now()
	ip := "10.0.0.7"

	// Establish a long, flat baseline: exactly one packet/sec, long enough
	// (well past the 10s rate window) for the EWMA mean to converge on 1.0
	// pps and its variance to decay toward ~0 — a steady rate has zero
	// deviation step over step, so variance shrinks by (1-alpha) each time.
	for i := 0; i < 40; i++ {
		e := core.Event{ID: "evt", SourceIP: ip, Timestamp: base.Add(time.Duration(i) * time.Second)}
		if _, err := d.Detect(e); err != nil {
			t.Fatalf("Detect: %v", err)
		}
	}

	// Now inject a burst: many packets landing at (nearly) the same instant
	// right after the baseline. Against a near-zero-variance baseline, even
	// a modest rate increase is a huge z-score — this is the actual "sudden
	// spike against quiet history" scenario, unlike a smooth ramp (which
	// the EWMA baseline legitimately learns to track without alerting).
	burstTime := base.Add(40 * time.Second)
	var alerts []core.Alert
	for i := 0; i < 20; i++ {
		e := core.Event{ID: "evt", SourceIP: ip, Timestamp: burstTime}
		got, err := d.Detect(e)
		if err != nil {
			t.Fatalf("Detect: %v", err)
		}
		alerts = append(alerts, got...)
	}

	if len(alerts) == 0 {
		t.Fatal("expected at least one rate-spike alert during the burst")
	}
	for _, a := range alerts {
		if a.Title != "Anormal paket oranı" {
			t.Errorf("unexpected alert during burst: %+v", a)
		}
	}
}

func TestAnomalyDetectorNoAlertWithoutSourceIP(t *testing.T) {
	d := NewAnomalyDetector(testAnomalyConfig())
	e := core.Event{ID: "evt", Metadata: map[string]any{"dst_port": 22}}
	alerts, err := d.Detect(e)
	if err != nil {
		t.Fatalf("Detect: %v", err)
	}
	if len(alerts) != 0 {
		t.Fatalf("expected no alerts for an event with no SourceIP, got %+v", alerts)
	}
}
