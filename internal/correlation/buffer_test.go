package correlation

import (
	"testing"
	"time"

	"github.com/Hakan/go-ids/internal/core"
)

func TestAlertBufferPrunesOldEntries(t *testing.T) {
	b := NewAlertBuffer(10 * time.Second)
	base := time.Now()

	b.Add("10.0.0.1", core.Alert{ID: "a1", Timestamp: base})
	b.Add("10.0.0.1", core.Alert{ID: "a2", Timestamp: base.Add(6 * time.Second)})
	// This Add's timestamp makes a1 (15s older) fall outside the 10s window.
	b.Add("10.0.0.1", core.Alert{ID: "a3", Timestamp: base.Add(15 * time.Second)})

	got := b.Recent("10.0.0.1")
	ids := make([]string, len(got))
	for i, a := range got {
		ids[i] = a.ID
	}
	if len(ids) != 2 || ids[0] != "a2" || ids[1] != "a3" {
		t.Fatalf("Recent() = %v, want [a2 a3] (a1 pruned)", ids)
	}
}

func TestAlertBufferKeysAreIndependent(t *testing.T) {
	b := NewAlertBuffer(time.Minute)
	now := time.Now()

	b.Add("10.0.0.1", core.Alert{ID: "a1", Timestamp: now})
	b.Add("10.0.0.2", core.Alert{ID: "b1", Timestamp: now})

	if got := b.Recent("10.0.0.1"); len(got) != 1 || got[0].ID != "a1" {
		t.Fatalf("Recent(10.0.0.1) = %+v", got)
	}
	if got := b.Recent("10.0.0.2"); len(got) != 1 || got[0].ID != "b1" {
		t.Fatalf("Recent(10.0.0.2) = %+v", got)
	}
}

func TestAlertBufferIgnoresEmptyKey(t *testing.T) {
	b := NewAlertBuffer(time.Minute)
	b.Add("", core.Alert{ID: "a1", Timestamp: time.Now()})
	if got := b.Recent(""); len(got) != 0 {
		t.Fatalf("expected empty-key adds to be ignored, got %+v", got)
	}
}
