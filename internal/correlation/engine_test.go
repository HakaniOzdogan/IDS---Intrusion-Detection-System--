package correlation

import (
	"testing"
	"time"

	"github.com/Hakan/go-ids/internal/core"
)

func attackChainRule() ChainRule {
	return ChainRule{
		ID:         "chain-001",
		Name:       "Port tarama -> SSH brute-force -> FIM değişikliği",
		Categories: []string{"port_scan", "ssh_login_fail", "fim_change"},
		Window:     time.Minute,
		Severity:   core.SeverityCritical,
	}
}

func alert(id, category, sourceIP string, ts time.Time, sev core.Severity, score float64, eventIDs ...string) core.Alert {
	return core.Alert{
		ID:        id,
		Timestamp: ts,
		Category:  category,
		SourceIP:  sourceIP,
		Severity:  sev,
		Score:     score,
		EventIDs:  eventIDs,
	}
}

func TestCorrelationEngineMatchesChain(t *testing.T) {
	eng := NewCorrelationEngine(EngineConfig{
		Window: 5 * time.Minute,
		Rules:  []ChainRule{attackChainRule()},
	})

	base := time.Now()
	ip := "10.0.0.9"

	if got := eng.Ingest(alert("a1", "port_scan", ip, base, core.SeverityHigh, 75, "evt-1")); len(got) != 0 {
		t.Fatalf("expected no correlation yet, got %+v", got)
	}
	if got := eng.Ingest(alert("a2", "ssh_login_fail", ip, base.Add(10*time.Second), core.SeverityMedium, 50, "evt-2")); len(got) != 0 {
		t.Fatalf("expected no correlation yet, got %+v", got)
	}

	got := eng.Ingest(alert("a3", "fim_change", ip, base.Add(20*time.Second), core.SeverityHigh, 75, "evt-3"))
	if len(got) != 1 {
		t.Fatalf("expected one correlated alert, got %+v", got)
	}

	corr := got[0]
	if corr.RuleID != "chain-001" {
		t.Errorf("RuleID = %q, want chain-001", corr.RuleID)
	}
	if corr.SourceIP != ip {
		t.Errorf("SourceIP = %q, want %q", corr.SourceIP, ip)
	}
	wantEvents := []string{"evt-1", "evt-2", "evt-3"}
	if len(corr.EventIDs) != len(wantEvents) {
		t.Fatalf("EventIDs = %v, want %v", corr.EventIDs, wantEvents)
	}
	for i, id := range wantEvents {
		if corr.EventIDs[i] != id {
			t.Errorf("EventIDs[%d] = %q, want %q", i, corr.EventIDs[i], id)
		}
	}
}

func TestCorrelationEngineDoesNotTriggerOnPartialChain(t *testing.T) {
	eng := NewCorrelationEngine(EngineConfig{
		Window: 5 * time.Minute,
		Rules:  []ChainRule{attackChainRule()},
	})
	base := time.Now()
	ip := "10.0.0.9"

	eng.Ingest(alert("a1", "port_scan", ip, base, core.SeverityHigh, 75, "evt-1"))
	got := eng.Ingest(alert("a2", "ssh_login_fail", ip, base.Add(10*time.Second), core.SeverityMedium, 50, "evt-2"))
	if len(got) != 0 {
		t.Fatalf("chain isn't complete yet, expected no alert, got %+v", got)
	}
}

func TestCorrelationEngineRespectsWindow(t *testing.T) {
	rule := attackChainRule()
	rule.Window = 5 * time.Second // tight window

	eng := NewCorrelationEngine(EngineConfig{Window: time.Hour, Rules: []ChainRule{rule}})
	base := time.Now()
	ip := "10.0.0.9"

	eng.Ingest(alert("a1", "port_scan", ip, base, core.SeverityHigh, 75, "evt-1"))
	eng.Ingest(alert("a2", "ssh_login_fail", ip, base.Add(3*time.Second), core.SeverityMedium, 50, "evt-2"))
	// This step lands outside the 5s window measured from a1.
	got := eng.Ingest(alert("a3", "fim_change", ip, base.Add(10*time.Second), core.SeverityHigh, 75, "evt-3"))
	if len(got) != 0 {
		t.Fatalf("expected no correlation once the chain exceeds its window, got %+v", got)
	}
}

func TestCorrelationEngineDoesNotDoubleTrigger(t *testing.T) {
	eng := NewCorrelationEngine(EngineConfig{
		Window: 5 * time.Minute,
		Rules:  []ChainRule{attackChainRule()},
	})
	base := time.Now()
	ip := "10.0.0.9"

	eng.Ingest(alert("a1", "port_scan", ip, base, core.SeverityHigh, 75, "evt-1"))
	eng.Ingest(alert("a2", "ssh_login_fail", ip, base.Add(10*time.Second), core.SeverityMedium, 50, "evt-2"))
	first := eng.Ingest(alert("a3", "fim_change", ip, base.Add(20*time.Second), core.SeverityHigh, 75, "evt-3"))
	if len(first) != 1 {
		t.Fatalf("expected one correlated alert, got %+v", first)
	}

	// An unrelated later alert for the same IP must not re-trigger the
	// same already-completed chain.
	again := eng.Ingest(alert("a4", "ssh_login_fail", ip, base.Add(25*time.Second), core.SeverityLow, 25, "evt-4"))
	if len(again) != 0 {
		t.Fatalf("expected no re-trigger of an already-completed chain, got %+v", again)
	}
}

func TestCorrelationEngineDeterministicScore(t *testing.T) {
	rule := attackChainRule()
	newEngine := func() *CorrelationEngine {
		return NewCorrelationEngine(EngineConfig{
			Window:          5 * time.Minute,
			Rules:           []ChainRule{rule},
			CategoryWeights: map[string]float64{"port_scan": 1.5, "fim_change": 2.0},
		})
	}
	base := time.Now()
	ip := "10.0.0.9"

	run := func() core.Alert {
		eng := newEngine()
		eng.Ingest(alert("a1", "port_scan", ip, base, core.SeverityHigh, 75, "evt-1"))
		eng.Ingest(alert("a2", "ssh_login_fail", ip, base.Add(10*time.Second), core.SeverityMedium, 50, "evt-2"))
		got := eng.Ingest(alert("a3", "fim_change", ip, base.Add(20*time.Second), core.SeverityHigh, 75, "evt-3"))
		if len(got) != 1 {
			t.Fatalf("expected one correlated alert, got %+v", got)
		}
		return got[0]
	}

	a := run()
	b := run()
	if a.Score != b.Score {
		t.Fatalf("non-deterministic score: %v vs %v", a.Score, b.Score)
	}
	if a.Severity != b.Severity {
		t.Fatalf("non-deterministic severity: %v vs %v", a.Severity, b.Severity)
	}

	// (1.5*75 + 1.0*50 + 2.0*75) / 3 = (112.5 + 50 + 150) / 3 = 104.166..., clamped to 100
	if a.Score != 100 {
		t.Errorf("Score = %v, want 100 (clamped)", a.Score)
	}
}

func TestCorrelationEngineIgnoresAlertsWithoutSourceIP(t *testing.T) {
	eng := NewCorrelationEngine(EngineConfig{
		Window: 5 * time.Minute,
		Rules:  []ChainRule{attackChainRule()},
	})
	got := eng.Ingest(alert("a1", "port_scan", "", time.Now(), core.SeverityHigh, 75, "evt-1"))
	if len(got) != 0 {
		t.Fatalf("expected no correlation for an alert without SourceIP, got %+v", got)
	}
}
