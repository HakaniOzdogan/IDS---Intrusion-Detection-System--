package nids

import (
	"sync"
	"testing"
	"time"

	"github.com/Hakan/go-ids/internal/core"
)

// TestSensorLoadPacketLoss submits synthetic packets at ~1000 packets/sec
// (the reference load in md/04-NIDS-MODULE.md's quality gate) while a
// consumer drains the bus concurrently, and checks the packet loss rate
// stays under the documented 0.1% target. This paces submission rather than
// firing a tight burst — a tight burst would only measure how deep the
// backlog channel is, not sustained-load behavior.
func TestSensorLoadPacketLoss(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping load test in -short mode")
	}

	const (
		pps      = 1000
		duration = 500 * time.Millisecond
		total    = int(pps * duration / time.Second)
	)

	bus := core.NewEventBus(DefaultBacklog)
	sub, _ := bus.Subscribe()

	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		for range sub {
		}
	}()

	s := NewSensor(bus, nil)

	data := buildTCPPacket(t, "10.0.0.1", "10.0.0.2", 51234, 22, nil)
	ticker := time.NewTicker(time.Second / pps)
	defer ticker.Stop()
	for i := 0; i < total; i++ {
		<-ticker.C
		s.Submit(data, time.Now())
	}

	// Give the consumer a moment to drain whatever is still in flight.
	deadline := time.Now().Add(time.Second)
	for time.Now().Before(deadline) {
		processed := s.Metrics().PacketsByIP()["10.0.0.1"]
		if int(processed)+int(s.Metrics().MalformedCount()) >= total {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}

	s.Close()
	bus.Close()
	wg.Wait()

	processed := s.Metrics().PacketsByIP()["10.0.0.1"]
	lossRate := float64(total-int(processed)) / float64(total)
	t.Logf("submitted=%d processed=%d loss_rate=%.4f", total, processed, lossRate)

	if lossRate > 0.001 {
		t.Errorf("packet loss rate %.4f exceeds 0.1%% at %d pps", lossRate, pps)
	}
}
