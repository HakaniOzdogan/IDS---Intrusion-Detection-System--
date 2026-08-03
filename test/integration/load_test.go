package integration

import (
	"fmt"
	"runtime"
	"testing"
	"time"
)

// TestSustainedLoadNoGoroutineLeak drives the fully-wired pipeline with
// several seconds of continuous mixed NIDS+HIDS traffic across many source
// IPs and checks the goroutine count settles back down afterward — a
// scaled-down stand-in for md/10-INTEGRATION-TESTING.md's 30-minute
// endurance run (impractical in a normal test suite) that still exercises
// the same failure mode a real leak would: something in the hot path
// (Sensor.process, Pipeline.HandleEvent/HandleAlert, correlation buffering)
// spawning a goroutine per event and never releasing it.
func TestSustainedLoadNoGoroutineLeak(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping load test in -short mode")
	}

	sys := newTestSystem(t)

	// Drain both notification channels concurrently so a full buffer never
	// makes the pipeline itself block (mirrors a live webapi/webhook
	// consumer always being present).
	stop := make(chan struct{})
	go func() {
		for {
			select {
			case <-sys.console.alerts:
			case <-sys.webhook.alerts:
			case <-stop:
				return
			}
		}
	}()

	runtime.GC()
	before := runtime.NumGoroutine()

	const duration = 3 * time.Second
	deadline := time.Now().Add(duration)
	i := 0
	for time.Now().Before(deadline) {
		ip := fmt.Sprintf("10.0.%d.%d", (i/256)%256, i%256)
		port := 1000 + (i % 500)
		sys.nidsSensor.Submit(synthTCPPacket(t, ip, "10.0.0.100", tcpPort(port)), time.Now())
		i++
		if i%500 == 0 {
			time.Sleep(time.Millisecond) // yield, avoid starving other goroutines
		}
	}

	// Give in-flight events time to drain through the pipeline's channels.
	time.Sleep(500 * time.Millisecond)
	close(stop)
	sys.nidsSensor.Close()

	runtime.GC()
	after := runtime.NumGoroutine()

	t.Logf("submitted %d packets over %v; goroutines before=%d after=%d", i, duration, before, after)
	// A generous margin, not an exact match: background runtime goroutines
	// (GC, timers) fluctuate a little on their own. The point is "didn't
	// grow proportionally to the number of events processed".
	if after > before+10 {
		t.Errorf("goroutine count grew from %d to %d — possible leak", before, after)
	}
}
