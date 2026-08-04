package alerting

import (
	"testing"
	"time"

	"github.com/Hakan/go-ids/internal/core"
)

func TestSSENotifierFansOutToSubscribers(t *testing.T) {
	n := NewSSENotifier(4)
	sub1, _ := n.Subscribe()
	sub2, _ := n.Subscribe()

	a := core.Alert{ID: "alert-1"}
	if err := n.Notify(a); err != nil {
		t.Fatalf("Notify: %v", err)
	}

	for _, sub := range []<-chan core.Alert{sub1, sub2} {
		select {
		case got := <-sub:
			if got.ID != a.ID {
				t.Fatalf("got %+v, want %+v", got, a)
			}
		case <-time.After(time.Second):
			t.Fatal("timed out waiting for alert")
		}
	}
}

func TestSSENotifierDropsWhenSubscriberFull(t *testing.T) {
	n := NewSSENotifier(1)
	sub, _ := n.Subscribe()

	n.Notify(core.Alert{ID: "alert-1"})
	n.Notify(core.Alert{ID: "alert-2"}) // buffer full, must be dropped, not block

	got := <-sub
	if got.ID != "alert-1" {
		t.Fatalf("got %+v, want alert-1", got)
	}
	select {
	case extra := <-sub:
		t.Fatalf("expected no second alert, got %+v", extra)
	default:
	}
}
