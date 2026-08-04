package webapi

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/Hakan/go-ids/internal/core"
	"github.com/Hakan/go-ids/internal/detection"
	"github.com/Hakan/go-ids/internal/storage"
)

func openTestStore(t *testing.T) *storage.Store {
	t.Helper()
	s, err := storage.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatalf("storage.Open: %v", err)
	}
	t.Cleanup(func() { s.Close() })
	return s
}

func TestRealSourceEventsAndAlertsFromStorage(t *testing.T) {
	store := openTestStore(t)
	now := time.Now()

	if err := store.Save(core.Event{ID: "evt-1", Timestamp: now, Source: core.SourceNIDS, Type: "tcp", Severity: core.SeverityLow}); err != nil {
		t.Fatalf("Save: %v", err)
	}
	if err := store.SaveAlert(core.Alert{ID: "alert-1", Timestamp: now, Title: "Test", Severity: core.SeverityHigh, EventIDs: []string{"evt-1"}}); err != nil {
		t.Fatalf("SaveAlert: %v", err)
	}

	src := newRealSource(store, core.NewEventBus(4), nil, 2)

	events := src.Events()
	if len(events) != 1 || events[0].ID != "evt-1" {
		t.Fatalf("Events() = %+v, want [evt-1]", events)
	}

	alerts := src.Alerts()
	if len(alerts) != 1 || alerts[0].ID != "alert-1" {
		t.Fatalf("Alerts() = %+v, want [alert-1]", alerts)
	}

	status := src.Status()
	if status.ActiveSensors != 2 {
		t.Errorf("ActiveSensors = %d, want 2", status.ActiveSensors)
	}
	if status.AlertsLast24h != 1 {
		t.Errorf("AlertsLast24h = %d, want 1", status.AlertsLast24h)
	}
	if status.SeverityBreakdown["high"] != 1 {
		t.Errorf("SeverityBreakdown = %+v, want high:1", status.SeverityBreakdown)
	}
}

func TestRealSourceRules(t *testing.T) {
	src := newRealSource(nil, core.NewEventBus(4), []detection.Rule{
		{ID: "sig-001", Name: "Test rule", EventType: "http_request", Severity: core.SeverityMedium},
	}, 0)

	rules := src.Rules()
	if len(rules) != 1 || rules[0].ID != "sig-001" || rules[0].Protocol != "http_request" {
		t.Fatalf("Rules() = %+v", rules)
	}
}

func TestRealSourceSubscribeEventsRelaysFromBus(t *testing.T) {
	bus := core.NewEventBus(4)
	src := newRealSource(nil, bus, nil, 0)

	events, unsubscribe := src.SubscribeEvents()
	defer unsubscribe()

	bus.Publish(core.Event{ID: "evt-1", Type: "tcp", SourceIP: "10.0.0.1"})

	select {
	case e := <-events:
		if e.ID != "evt-1" || e.SourceIP != "10.0.0.1" {
			t.Fatalf("got %+v, want evt-1/10.0.0.1", e)
		}
	case <-time.After(time.Second):
		t.Fatal("timed out waiting for relayed event")
	}
}

func TestRealSourceUnsubscribeStopsRelay(t *testing.T) {
	bus := core.NewEventBus(4)
	src := newRealSource(nil, bus, nil, 0)

	events, unsubscribe := src.SubscribeEvents()
	unsubscribe()

	if _, ok := <-events; ok {
		t.Fatal("expected the relay channel to be closed after unsubscribe")
	}
}
