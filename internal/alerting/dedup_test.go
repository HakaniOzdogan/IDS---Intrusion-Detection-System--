package alerting

import (
	"testing"
	"time"

	"github.com/Hakan/go-ids/internal/core"
)

func TestDeduplicatorSuppressesRepeats(t *testing.T) {
	d := NewDeduplicator(30 * time.Second)
	base := time.Now()

	a := core.Alert{SourceIP: "10.0.0.1", RuleID: "sig-001", Timestamp: base}
	if dup, count := d.Check(a); dup || count != 1 {
		t.Fatalf("first occurrence: dup=%v count=%d, want false/1", dup, count)
	}

	a2 := a
	a2.Timestamp = base.Add(5 * time.Second)
	if dup, count := d.Check(a2); !dup || count != 2 {
		t.Fatalf("second occurrence: dup=%v count=%d, want true/2", dup, count)
	}

	a3 := a
	a3.Timestamp = base.Add(10 * time.Second)
	if dup, count := d.Check(a3); !dup || count != 3 {
		t.Fatalf("third occurrence: dup=%v count=%d, want true/3", dup, count)
	}
}

func TestDeduplicatorDoesNotMergeDifferentFingerprints(t *testing.T) {
	d := NewDeduplicator(30 * time.Second)
	now := time.Now()

	a1 := core.Alert{SourceIP: "10.0.0.1", RuleID: "sig-001", Timestamp: now}
	a2 := core.Alert{SourceIP: "10.0.0.2", RuleID: "sig-001", Timestamp: now} // different IP
	a3 := core.Alert{SourceIP: "10.0.0.1", RuleID: "sig-002", Timestamp: now} // different rule

	for _, a := range []core.Alert{a1, a2, a3} {
		if dup, count := d.Check(a); dup || count != 1 {
			t.Fatalf("expected each distinct fingerprint to be a fresh occurrence, got dup=%v count=%d for %+v", dup, count, a)
		}
	}
}

func TestDeduplicatorResetsAfterWindowExpires(t *testing.T) {
	d := NewDeduplicator(10 * time.Second)
	base := time.Now()

	a := core.Alert{SourceIP: "10.0.0.1", RuleID: "sig-001", Timestamp: base}
	d.Check(a)

	later := a
	later.Timestamp = base.Add(time.Minute) // well past the window
	if dup, count := d.Check(later); dup || count != 1 {
		t.Fatalf("expected a fresh occurrence after the window expired, got dup=%v count=%d", dup, count)
	}
}
