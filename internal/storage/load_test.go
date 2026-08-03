package storage

import (
	"fmt"
	"testing"
	"time"

	"github.com/Hakan/go-ids/internal/core"
)

// TestBatchInsertThroughput checks the batch-insert path clears the
// 1000 events/sec reference throughput from md/09-STORAGE.md's quality
// gate. It's a smoke-level check (single run, no averaging) — good enough
// to catch a regression that makes batch insert orders of magnitude
// slower, not a rigorous benchmark.
func TestBatchInsertThroughput(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping throughput test in -short mode")
	}

	s := openTestStore(t)

	const n = 5000
	events := make([]core.Event, n)
	base := time.Now()
	for i := 0; i < n; i++ {
		events[i] = sampleEvent(fmt.Sprintf("evt-%d", i), base.Add(time.Duration(i)*time.Microsecond), core.SeverityLow, "10.0.0.1")
	}

	start := time.Now()
	if err := s.SaveBatch(events); err != nil {
		t.Fatalf("SaveBatch: %v", err)
	}
	elapsed := time.Since(start)

	throughput := float64(n) / elapsed.Seconds()
	t.Logf("inserted %d events in %v (%.0f events/sec)", n, elapsed, throughput)
	if throughput < 1000 {
		t.Errorf("throughput %.0f events/sec is below the 1000/sec reference target", throughput)
	}
}
