package nids

import (
	"testing"
	"time"

	"github.com/Hakan/go-ids/internal/core"
)

func TestSensorPublishesParsedEvent(t *testing.T) {
	bus := core.NewEventBus(4)
	sub, _ := bus.Subscribe()

	s := NewSensor(bus, nil)
	defer s.Close()

	data := buildTCPPacket(t, "10.0.0.1", "10.0.0.2", 51234, 22, nil)
	s.Submit(data, time.Now())

	select {
	case ev := <-sub:
		if ev.SourceIP != "10.0.0.1" {
			t.Errorf("SourceIP = %q, want 10.0.0.1", ev.SourceIP)
		}
	case <-time.After(time.Second):
		t.Fatal("timed out waiting for event on bus")
	}

	if got := s.Metrics().PacketsByIP()["10.0.0.1"]; got != 1 {
		t.Errorf("PacketsByIP[10.0.0.1] = %d, want 1", got)
	}
}

func TestSensorDoesNotPublishMalformedPackets(t *testing.T) {
	bus := core.NewEventBus(4)
	sub, _ := bus.Subscribe()

	s := NewSensor(bus, nil)
	defer s.Close()

	s.Submit([]byte{0xFF, 0xFF, 0xFF}, time.Now())
	// Follow with a valid packet so we have a deterministic signal to wait on.
	data := buildTCPPacket(t, "10.0.0.1", "10.0.0.2", 51234, 22, nil)
	s.Submit(data, time.Now())

	select {
	case ev := <-sub:
		if ev.Type != "tcp" {
			t.Fatalf("expected the valid tcp event, got %+v (malformed packet leaked through?)", ev)
		}
	case <-time.After(time.Second):
		t.Fatal("timed out waiting for event on bus")
	}
}
