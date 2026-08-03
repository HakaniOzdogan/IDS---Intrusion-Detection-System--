package storage

import (
	"database/sql"
	"testing"
	"time"

	"github.com/Hakan/go-ids/internal/core"
)

func nullTime(t time.Time) sql.NullTime {
	return sql.NullTime{Time: t, Valid: true}
}

func TestOpenFailsOnUnwritablePath(t *testing.T) {
	// Open creates missing parent directories, so this needs a path that's
	// invalid outright (a NUL byte is illegal in a path on every platform)
	// rather than merely a directory that doesn't exist yet.
	_, err := Open("bad\x00path/test.db")
	if err == nil {
		t.Fatal("expected an error opening a db under a nonexistent directory")
	}
}

func TestSaveBatchEmptyIsNoop(t *testing.T) {
	s := openTestStore(t)
	if err := s.SaveBatch(nil); err != nil {
		t.Fatalf("SaveBatch(nil): %v", err)
	}
	if err := s.SaveAlertBatch(nil); err != nil {
		t.Fatalf("SaveAlertBatch(nil): %v", err)
	}
}

func TestEventQueryFiltersByTypeAndSource(t *testing.T) {
	s := openTestStore(t)
	base := time.Now()

	e1 := sampleEvent("evt-1", base, core.SeverityLow, "10.0.0.1")
	e1.Type = "udp"
	e2 := sampleEvent("evt-2", base.Add(time.Second), core.SeverityLow, "10.0.0.1")
	e2.Source = core.SourceHIDS

	if err := s.SaveBatch([]core.Event{e1, e2}); err != nil {
		t.Fatalf("SaveBatch: %v", err)
	}

	byType, err := s.Query(core.EventFilter{Type: "udp"})
	if err != nil {
		t.Fatalf("Query by type: %v", err)
	}
	if len(byType) != 1 || byType[0].ID != "evt-1" {
		t.Fatalf("got %+v, want just evt-1", byType)
	}

	bySource, err := s.Query(core.EventFilter{Source: core.SourceHIDS})
	if err != nil {
		t.Fatalf("Query by source: %v", err)
	}
	if len(bySource) != 1 || bySource[0].ID != "evt-2" {
		t.Fatalf("got %+v, want just evt-2", bySource)
	}
}

func TestAlertQueryFiltersBySeverityAndTimeRange(t *testing.T) {
	s := openTestStore(t)
	base := time.Now()

	a1 := sampleAlert("alert-1", base.Add(-time.Hour), core.SeverityLow, "10.0.0.1")
	a2 := sampleAlert("alert-2", base, core.SeverityCritical, "10.0.0.1")
	if err := s.SaveAlertBatch([]core.Alert{a1, a2}); err != nil {
		t.Fatalf("SaveAlertBatch: %v", err)
	}

	bySeverity, err := s.QueryAlerts(AlertFilter{Severity: core.SeverityCritical})
	if err != nil {
		t.Fatalf("QueryAlerts by severity: %v", err)
	}
	if len(bySeverity) != 1 || bySeverity[0].ID != "alert-2" {
		t.Fatalf("got %+v, want just alert-2", bySeverity)
	}

	byTime, err := s.QueryAlerts(AlertFilter{From: nullTime(base.Add(-time.Minute)), To: nullTime(base.Add(time.Minute))})
	if err != nil {
		t.Fatalf("QueryAlerts by time range: %v", err)
	}
	if len(byTime) != 1 || byTime[0].ID != "alert-2" {
		t.Fatalf("got %+v, want just alert-2", byTime)
	}
}
