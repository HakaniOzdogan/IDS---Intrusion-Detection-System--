package storage

import (
	"testing"
	"time"

	"github.com/Hakan/go-ids/internal/core"
)

func TestRetentionDeletesOnlyOldRows(t *testing.T) {
	s := openTestStore(t)
	now := time.Now()

	events := []core.Event{
		sampleEvent("evt-old", now.AddDate(0, 0, -40), core.SeverityLow, "10.0.0.1"),
		sampleEvent("evt-recent", now.AddDate(0, 0, -1), core.SeverityLow, "10.0.0.1"),
	}
	alerts := []core.Alert{
		sampleAlert("alert-old", now.AddDate(0, 0, -40), core.SeverityLow, "10.0.0.1"),
		sampleAlert("alert-recent", now.AddDate(0, 0, -1), core.SeverityLow, "10.0.0.1"),
	}
	if err := s.SaveBatch(events); err != nil {
		t.Fatalf("SaveBatch: %v", err)
	}
	if err := s.SaveAlertBatch(alerts); err != nil {
		t.Fatalf("SaveAlertBatch: %v", err)
	}

	eventsDeleted, alertsDeleted, err := s.RunRetention(30)
	if err != nil {
		t.Fatalf("RunRetention: %v", err)
	}
	if eventsDeleted != 1 || alertsDeleted != 1 {
		t.Fatalf("deleted events=%d alerts=%d, want 1/1", eventsDeleted, alertsDeleted)
	}

	remainingEvents, err := s.Query(core.EventFilter{})
	if err != nil {
		t.Fatalf("Query: %v", err)
	}
	if len(remainingEvents) != 1 || remainingEvents[0].ID != "evt-recent" {
		t.Fatalf("remaining events = %+v, want just evt-recent", remainingEvents)
	}

	remainingAlerts, err := s.QueryAlerts(AlertFilter{})
	if err != nil {
		t.Fatalf("QueryAlerts: %v", err)
	}
	if len(remainingAlerts) != 1 || remainingAlerts[0].ID != "alert-recent" {
		t.Fatalf("remaining alerts = %+v, want just alert-recent", remainingAlerts)
	}
}
