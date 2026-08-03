package alerting

import (
	"testing"
	"time"
)

func TestTokenBucketAllowsUpToCapacity(t *testing.T) {
	b := NewTokenBucket(3, 0) // no refill, isolate the capacity check
	now := time.Now()

	for i := 0; i < 3; i++ {
		if !b.AllowAt(now) {
			t.Fatalf("call %d: expected allowed within capacity", i)
		}
	}
	if b.AllowAt(now) {
		t.Fatal("4th call should be denied: capacity exhausted, no refill")
	}
}

func TestTokenBucketRefillsOverTime(t *testing.T) {
	b := NewTokenBucket(1, 1) // capacity 1, refills 1 token/sec
	now := time.Now()

	if !b.AllowAt(now) {
		t.Fatal("expected first call allowed")
	}
	if b.AllowAt(now) {
		t.Fatal("expected immediate second call denied, no time elapsed")
	}
	if !b.AllowAt(now.Add(time.Second)) {
		t.Fatal("expected call allowed after enough time for a full refill")
	}
}

func TestTokenBucketNeverExceedsCapacityFromRefill(t *testing.T) {
	b := NewTokenBucket(2, 100) // fast refill rate
	now := time.Now()

	// Let a huge amount of (simulated) time pass before drawing anything.
	later := now.Add(time.Hour)
	drawn := 0
	for i := 0; i < 10; i++ {
		if b.AllowAt(later) {
			drawn++
		}
	}
	if drawn != 2 {
		t.Fatalf("drawn = %d, want 2 (bucket must not exceed its capacity regardless of elapsed time)", drawn)
	}
}
