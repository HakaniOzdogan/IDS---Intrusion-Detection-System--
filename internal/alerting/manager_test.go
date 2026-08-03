package alerting

import (
	"testing"
	"time"

	"github.com/Hakan/go-ids/internal/core"
)

type recordingNotifier struct {
	alerts []core.Alert
}

func (r *recordingNotifier) Notify(a core.Alert) error {
	r.alerts = append(r.alerts, a)
	return nil
}

func TestManagerRoutesBySeverity(t *testing.T) {
	console := &recordingNotifier{}
	webhook := &recordingNotifier{}

	m := NewManager(ManagerConfig{
		Dedup: NewDeduplicator(time.Minute),
		Routes: []ChannelRoute{
			{Name: "console", Severities: []core.Severity{core.SeverityLow, core.SeverityMedium, core.SeverityHigh, core.SeverityCritical}},
			{Name: "webhook", Severities: []core.Severity{core.SeverityHigh, core.SeverityCritical}},
		},
		Notifiers: map[string]core.Notifier{"console": console, "webhook": webhook},
	}, nil)

	low := core.Alert{ID: "a1", SourceIP: "10.0.0.1", RuleID: "sig-1", Severity: core.SeverityLow, Timestamp: time.Now()}
	m.Dispatch(low)
	if len(console.alerts) != 1 {
		t.Fatalf("console got %d alerts, want 1", len(console.alerts))
	}
	if len(webhook.alerts) != 0 {
		t.Fatalf("webhook got %d alerts, want 0 (low severity not routed there)", len(webhook.alerts))
	}

	critical := core.Alert{ID: "a2", SourceIP: "10.0.0.2", RuleID: "sig-2", Severity: core.SeverityCritical, Timestamp: time.Now()}
	m.Dispatch(critical)
	if len(console.alerts) != 2 || len(webhook.alerts) != 1 {
		t.Fatalf("after critical alert: console=%d webhook=%d, want 2/1", len(console.alerts), len(webhook.alerts))
	}
}

func TestManagerSuppressesDuplicates(t *testing.T) {
	console := &recordingNotifier{}
	m := NewManager(ManagerConfig{
		Dedup:     NewDeduplicator(time.Minute),
		Routes:    []ChannelRoute{{Name: "console", Severities: []core.Severity{core.SeverityMedium}}},
		Notifiers: map[string]core.Notifier{"console": console},
	}, nil)

	base := time.Now()
	a := core.Alert{ID: "a1", SourceIP: "10.0.0.1", RuleID: "sig-1", Severity: core.SeverityMedium, Timestamp: base}
	m.Dispatch(a)

	repeat := a
	repeat.ID = "a2"
	repeat.Timestamp = base.Add(time.Second)
	m.Dispatch(repeat)

	if len(console.alerts) != 1 {
		t.Fatalf("console got %d alerts, want 1 (duplicate must be suppressed)", len(console.alerts))
	}
}

func TestManagerDropsWhenChannelRateLimited(t *testing.T) {
	webhook := &recordingNotifier{}
	m := NewManager(ManagerConfig{
		Dedup:     NewDeduplicator(time.Millisecond), // effectively no suppression across distinct IDs+timestamps
		Routes:    []ChannelRoute{{Name: "webhook", Severities: []core.Severity{core.SeverityHigh}}},
		Notifiers: map[string]core.Notifier{"webhook": webhook},
		Limiters:  map[string]*TokenBucket{"webhook": NewTokenBucket(1, 0)}, // capacity 1, no refill
	}, nil)

	base := time.Now()
	for i := 0; i < 5; i++ {
		a := core.Alert{
			ID: "a", SourceIP: "10.0.0.1", RuleID: "sig-1",
			Severity:  core.SeverityHigh,
			Timestamp: base.Add(time.Duration(i) * time.Hour), // far enough apart to never dedup
		}
		m.Dispatch(a)
	}

	if len(webhook.alerts) != 1 {
		t.Fatalf("webhook got %d notifications, want exactly 1 (rate limit capacity)", len(webhook.alerts))
	}
}
