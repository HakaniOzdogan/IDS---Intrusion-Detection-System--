package core

import (
	"testing"
	"time"
)

func TestEventBusFanOut(t *testing.T) {
	bus := NewEventBus(4)
	sub1, _ := bus.Subscribe()
	sub2, _ := bus.Subscribe()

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
	sub, _ := bus.Subscribe()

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
	sub, _ := bus.Subscribe()
	bus.Close()

	_, ok := <-sub
	if ok {
		t.Fatal("expected subscriber channel to be closed")
	}
}

func TestEventBusUnsubscribeStopsDeliveryAndClosesChannel(t *testing.T) {
	bus := NewEventBus(4)
	sub, unsubscribe := bus.Subscribe()
	other, _ := bus.Subscribe()

	unsubscribe()

	if _, ok := <-sub; ok {
		t.Fatal("expected the unsubscribed channel to be closed")
	}

	// A second call must be a harmless no-op, not a double-close panic.
	unsubscribe()

	bus.Publish(Event{ID: "evt-1"})
	select {
	case got := <-other:
		if got.ID != "evt-1" {
			t.Fatalf("got %+v, want evt-1", got)
		}
	case <-time.After(time.Second):
		t.Fatal("timed out waiting for event on the still-subscribed channel")
	}
}
