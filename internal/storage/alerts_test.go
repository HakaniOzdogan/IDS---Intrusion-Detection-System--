package storage

import (
	"testing"
	"time"

	"github.com/Hakan/go-ids/internal/core"
)

func sampleAlert(id string, ts time.Time, sev core.Severity, sourceIP string) core.Alert {
	return core.Alert{
		ID:        id,
		Timestamp: ts,
		Title:     "Test alert",
		Severity:  sev,
		Score:     75.5,
		SourceIP:  sourceIP,
		Category:  "port_scan",
		RuleID:    "sig-002",
		EventIDs:  []string{"evt-1", "evt-2"},
	}
}

func TestAlertSaveAndQueryRoundTrip(t *testing.T) {
	s := openTestStore(t)
	a := sampleAlert("alert-1", time.Now().Truncate(time.Millisecond), core.SeverityHigh, "10.0.0.1")

	if err := s.SaveAlert(a); err != nil {
		t.Fatalf("SaveAlert: %v", err)
	}

	got, err := s.QueryAlerts(AlertFilter{})
	if err != nil {
		t.Fatalf("QueryAlerts: %v", err)
	}
	if len(got) != 1 {
		t.Fatalf("got %d alerts, want 1", len(got))
	}
	if got[0].ID != a.ID || got[0].Score != a.Score || len(got[0].EventIDs) != 2 {
		t.Fatalf("got %+v, want fields matching %+v", got[0], a)
	}
}

func TestAlertQueryFiltersByRuleID(t *testing.T) {
	s := openTestStore(t)
	base := time.Now()

	a1 := sampleAlert("alert-1", base, core.SeverityHigh, "10.0.0.1")
	a2 := sampleAlert("alert-2", base.Add(time.Second), core.SeverityHigh, "10.0.0.1")
	a2.RuleID = "sig-099"

	if err := s.SaveAlertBatch([]core.Alert{a1, a2}); err != nil {
		t.Fatalf("SaveAlertBatch: %v", err)
	}

	got, err := s.QueryAlerts(AlertFilter{RuleID: "sig-099"})
	if err != nil {
		t.Fatalf("QueryAlerts: %v", err)
	}
	if len(got) != 1 || got[0].ID != "alert-2" {
		t.Fatalf("got %+v, want just alert-2", got)
	}
}
