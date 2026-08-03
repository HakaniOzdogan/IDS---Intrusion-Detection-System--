package core

import (
	"encoding/json"
	"testing"
	"time"
)

func TestEventJSONRoundTrip(t *testing.T) {
	orig := Event{
		ID:        "evt-1",
		Timestamp: time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC),
		Source:    SourceNIDS,
		Type:      "port_scan",
		Severity:  SeverityMedium,
		SourceIP:  "10.0.0.1",
		DestIP:    "10.0.0.2",
		Metadata:  map[string]any{"ports": float64(5)},
	}

	b, err := json.Marshal(orig)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}

	var got Event
	if err := json.Unmarshal(b, &got); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}

	if got.ID != orig.ID || got.Type != orig.Type || got.Source != orig.Source ||
		got.Severity != orig.Severity || got.SourceIP != orig.SourceIP || got.DestIP != orig.DestIP {
		t.Fatalf("round-trip mismatch: got %+v, want %+v", got, orig)
	}
	if !got.Timestamp.Equal(orig.Timestamp) {
		t.Fatalf("timestamp mismatch: got %v, want %v", got.Timestamp, orig.Timestamp)
	}
	if got.Metadata["ports"] != orig.Metadata["ports"] {
		t.Fatalf("metadata mismatch: got %+v, want %+v", got.Metadata, orig.Metadata)
	}
}

func TestAlertJSONRoundTrip(t *testing.T) {
	orig := Alert{
		ID:            "alt-1",
		Timestamp:     time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC),
		Title:         "Port scan detected",
		Description:   "many ports in short window",
		Severity:      SeverityHigh,
		Score:         87.5,
		RuleID:        "sig-002",
		CorrelationID: "corr-1",
		EventIDs:      []string{"evt-1", "evt-2"},
	}

	b, err := json.Marshal(orig)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}

	var got Alert
	if err := json.Unmarshal(b, &got); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}

	if got.ID != orig.ID || got.Score != orig.Score || len(got.EventIDs) != len(orig.EventIDs) {
		t.Fatalf("round-trip mismatch: got %+v, want %+v", got, orig)
	}
	if !got.Timestamp.Equal(orig.Timestamp) {
		t.Fatalf("timestamp mismatch: got %v, want %v", got.Timestamp, orig.Timestamp)
	}
}

func BenchmarkEventMarshal(b *testing.B) {
	e := Event{
		ID:        "evt-1",
		Timestamp: time.Now(),
		Source:    SourceNIDS,
		Type:      "port_scan",
		Severity:  SeverityMedium,
		SourceIP:  "10.0.0.1",
		DestIP:    "10.0.0.2",
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := json.Marshal(e); err != nil {
			b.Fatal(err)
		}
	}
}
