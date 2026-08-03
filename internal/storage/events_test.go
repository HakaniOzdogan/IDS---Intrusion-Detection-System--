package storage

import (
	"testing"
	"time"

	"github.com/Hakan/go-ids/internal/core"
)

func sampleEvent(id string, ts time.Time, sev core.Severity, sourceIP string) core.Event {
	return core.Event{
		ID:        id,
		Timestamp: ts,
		Source:    core.SourceNIDS,
		Type:      "tcp",
		Severity:  sev,
		SourceIP:  sourceIP,
		DestIP:    "10.0.0.100",
		Metadata:  map[string]any{"dst_port": float64(22)},
	}
}

func TestEventSaveAndQueryRoundTrip(t *testing.T) {
	s := openTestStore(t)
	e := sampleEvent("evt-1", time.Now().Truncate(time.Millisecond), core.SeverityHigh, "10.0.0.1")

	if err := s.Save(e); err != nil {
		t.Fatalf("Save: %v", err)
	}

	got, err := s.Query(core.EventFilter{})
	if err != nil {
		t.Fatalf("Query: %v", err)
	}
	if len(got) != 1 {
		t.Fatalf("got %d events, want 1", len(got))
	}
	if got[0].ID != e.ID || got[0].SourceIP != e.SourceIP || got[0].Severity != e.Severity {
		t.Fatalf("got %+v, want fields matching %+v", got[0], e)
	}
	if !got[0].Timestamp.Equal(e.Timestamp) {
		t.Fatalf("Timestamp = %v, want %v", got[0].Timestamp, e.Timestamp)
	}
	if got[0].Metadata["dst_port"] != float64(22) {
		t.Fatalf("Metadata = %+v", got[0].Metadata)
	}
}

func TestEventQueryFiltersBySeverityAndSourceIP(t *testing.T) {
	s := openTestStore(t)
	base := time.Now()

	events := []core.Event{
		sampleEvent("evt-1", base, core.SeverityLow, "10.0.0.1"),
		sampleEvent("evt-2", base.Add(time.Second), core.SeverityHigh, "10.0.0.1"),
		sampleEvent("evt-3", base.Add(2*time.Second), core.SeverityHigh, "10.0.0.2"),
	}
	if err := s.SaveBatch(events); err != nil {
		t.Fatalf("SaveBatch: %v", err)
	}

	got, err := s.Query(core.EventFilter{Severity: core.SeverityHigh, SourceIP: "10.0.0.1"})
	if err != nil {
		t.Fatalf("Query: %v", err)
	}
	if len(got) != 1 || got[0].ID != "evt-2" {
		t.Fatalf("got %+v, want just evt-2", got)
	}
}

func TestEventQueryTimeRange(t *testing.T) {
	s := openTestStore(t)
	base := time.Now()

	events := []core.Event{
		sampleEvent("evt-old", base.Add(-time.Hour), core.SeverityLow, "10.0.0.1"),
		sampleEvent("evt-recent", base, core.SeverityLow, "10.0.0.1"),
	}
	if err := s.SaveBatch(events); err != nil {
		t.Fatalf("SaveBatch: %v", err)
	}

	got, err := s.Query(core.EventFilter{From: base.Add(-time.Minute)})
	if err != nil {
		t.Fatalf("Query: %v", err)
	}
	if len(got) != 1 || got[0].ID != "evt-recent" {
		t.Fatalf("got %+v, want just evt-recent (last 24h filter)", got)
	}
}

func TestEventQueryPagination(t *testing.T) {
	s := openTestStore(t)
	base := time.Now()

	var events []core.Event
	for i := 0; i < 5; i++ {
		events = append(events, sampleEvent(
			fmtID("evt", i), base.Add(time.Duration(i)*time.Second), core.SeverityLow, "10.0.0.1"))
	}
	if err := s.SaveBatch(events); err != nil {
		t.Fatalf("SaveBatch: %v", err)
	}

	page1, err := s.Query(core.EventFilter{Limit: 2, Offset: 0})
	if err != nil {
		t.Fatalf("Query page1: %v", err)
	}
	page2, err := s.Query(core.EventFilter{Limit: 2, Offset: 2})
	if err != nil {
		t.Fatalf("Query page2: %v", err)
	}
	if len(page1) != 2 || len(page2) != 2 {
		t.Fatalf("page1=%d page2=%d, want 2/2", len(page1), len(page2))
	}
	// Newest first: page1 should be evt-4,evt-3; page2 should be evt-2,evt-1.
	if page1[0].ID == page2[0].ID {
		t.Fatalf("pages overlap: page1[0]=%s page2[0]=%s", page1[0].ID, page2[0].ID)
	}
}

func fmtID(prefix string, i int) string {
	return prefix + "-" + string(rune('0'+i))
}
