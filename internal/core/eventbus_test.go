package core

import (
	"testing"
	"time"
)

func TestEventBusFanOut(t *testing.T) {
	bus := NewEventBus(4)
	sub1 := bus.Subscribe()
	sub2 := bus.Subscribe()

	e := Event{ID: "evt-1", Type: "test"}
	bus.Publish(e)

	for _, sub := range []<-chan Event{sub1, sub2} {
		select {
		case got := <-sub:
			if got.ID != e.ID {
				t.Fatalf("got %+v, want %+v", got, e)
			}
		case <-time.After(time.Second):
			t.Fatal("timed out waiting for event")
		}
	}
}

func TestEventBusDropsWhenSubscriberFull(t *testing.T) {
	bus := NewEventBus(1)
	sub := bus.Subscribe()

	bus.Publish(Event{ID: "evt-1"})
	bus.Publish(Event{ID: "evt-2"}) // buffer full, must be dropped, not block

	got := <-sub
	if got.ID != "evt-1" {
		t.Fatalf("got %+v, want evt-1", got)
	}
	select {
	case extra := <-sub:
		t.Fatalf("expected no second event, got %+v", extra)
	default:
	}
}

func TestEventBusCloseClosesSubscribers(t *testing.T) {
	bus := NewEventBus(1)
	sub := bus.Subscribe()
	bus.Close()

	_, ok := <-sub
	if ok {
		t.Fatal("expected subscriber channel to be closed")
	}
}
