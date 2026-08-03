package pipeline

import (
	"testing"
	"time"

	"github.com/Hakan/go-ids/internal/alerting"
	"github.com/Hakan/go-ids/internal/core"
	"github.com/Hakan/go-ids/internal/correlation"
)

type stubDetector struct {
	byEventID map[string][]core.Alert
}

func (s stubDetector) Detect(e core.Event) []core.Alert {
	return s.byEventID[e.ID]
}

type fakeStore struct {
	events []core.Event
	alerts []core.Alert
}

func (f *fakeStore) Save(e core.Event) error {
	f.events = append(f.events, e)
	return nil
}

func (f *fakeStore) SaveAlert(a core.Alert) error {
	f.alerts = append(f.alerts, a)
	return nil
}

func TestPipelinePersistsEventsAndAlerts(t *testing.T) {
	store := &fakeStore{}
	det := stubDetector{byEventID: map[string][]core.Alert{
		"evt-1": {{ID: "alert-1", Severity: core.SeverityLow}},
	}}
	console := &recordingNotifier{}
	mgr := alerting.NewManager(alerting.ManagerConfig{
		Dedup:     alerting.NewDeduplicator(time.Minute),
		Routes:    []alerting.ChannelRoute{{Name: "console", Severities: []core.Severity{core.SeverityLow}}},
		Notifiers: map[string]core.Notifier{"console": console},
	}, nil)

	p := New(Config{Engine: det, Alerting: mgr, Store: store})
	p.HandleEvent(core.Event{ID: "evt-1", Timestamp: time.Now()})

	if len(store.events) != 1 || store.events[0].ID != "evt-1" {
		t.Fatalf("stored events = %+v, want [evt-1]", store.events)
	}
	if len(store.alerts) != 1 || store.alerts[0].ID != "alert-1" {
		t.Fatalf("stored alerts = %+v, want [alert-1]", store.alerts)
	}
	if len(console.alerts) != 1 {
		t.Fatalf("console notified %d times, want 1", len(console.alerts))
	}
}

func TestPipelineFeedsCorrelationAndDoesNotLoop(t *testing.T) {
	base := time.Now()
	det := stubDetector{byEventID: map[string][]core.Alert{
		"evt-1": {{ID: "a1", SourceIP: "10.0.0.1", Category: "port_scan", Timestamp: base, EventIDs: []string{"evt-1"}}},
		"evt-2": {{ID: "a2", SourceIP: "10.0.0.1", Category: "ssh_login_fail", Timestamp: base.Add(time.Second), EventIDs: []string{"evt-2"}}},
		"evt-3": {{ID: "a3", SourceIP: "10.0.0.1", Category: "fim_change", Timestamp: base.Add(2 * time.Second), EventIDs: []string{"evt-3"}}},
	}}

	corrEngine := correlation.NewCorrelationEngine(correlation.EngineConfig{
		Window: time.Minute,
		Rules: []correlation.ChainRule{{
			ID:         "chain-001",
			Categories: []string{"port_scan", "ssh_login_fail", "fim_change"},
			Window:     time.Minute,
		}},
	})

	console := &recordingNotifier{}
	mgr := alerting.NewManager(alerting.ManagerConfig{
		Dedup: alerting.NewDeduplicator(time.Millisecond),
		Routes: []alerting.ChannelRoute{{
			Name:       "console",
			Severities: []core.Severity{core.SeverityLow, core.SeverityMedium, core.SeverityHigh, core.SeverityCritical},
		}},
		Notifiers: map[string]core.Notifier{"console": console},
	}, nil)

	store := &fakeStore{}
	p := New(Config{Engine: det, Correlation: corrEngine, Alerting: mgr, Store: store})

	p.HandleEvent(core.Event{ID: "evt-1", Timestamp: base})
	p.HandleEvent(core.Event{ID: "evt-2", Timestamp: base.Add(time.Second)})
	p.HandleEvent(core.Event{ID: "evt-3", Timestamp: base.Add(2 * time.Second)})

	// 3 underlying detection alerts + 1 correlated alert = 4.
	if len(store.alerts) != 4 {
		t.Fatalf("stored %d alerts, want 4 (3 underlying + 1 correlated): %+v", len(store.alerts), store.alerts)
	}

	var correlated *core.Alert
	for i := range store.alerts {
		if store.alerts[i].RuleID == "chain-001" {
			correlated = &store.alerts[i]
		}
	}
	if correlated == nil {
		t.Fatal("expected a correlated chain-001 alert among the stored alerts")
	}
	if len(correlated.EventIDs) == 0 {
		t.Error("correlated alert should reference the underlying events")
	}
}

type recordingNotifier struct {
	alerts []core.Alert
}

func (r *recordingNotifier) Notify(a core.Alert) error {
	r.alerts = append(r.alerts, a)
	return nil
}
