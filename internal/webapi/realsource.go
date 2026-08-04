package webapi

import (
	"database/sql"
	"time"

	"github.com/Hakan/go-ids/internal/core"
	"github.com/Hakan/go-ids/internal/detection"
	"github.com/Hakan/go-ids/internal/storage"
)

func sqlNullTime(t time.Time) sql.NullTime {
	return sql.NullTime{Time: t, Valid: true}
}

// realSource backs Server with the actual running pipeline's data:
// persisted Events/Alerts from storage, live Events from the same
// EventBus NIDS/HIDS/detection publish to, and the signature rules idsd
// loaded at startup. Built by cmd/idsd/wiring.go once the pipeline exists.
type realSource struct {
	store         *storage.Store
	bus           *core.EventBus
	rules         []Rule
	activeSensors int
	startedAt     time.Time
}

// newRealSource builds a realSource. activeSensors is a simple count (0-2)
// of which of NIDS/HIDS are enabled in config — the panel's "active
// sensors" stat card, without needing a live health-check protocol between
// sensors and the API server.
func newRealSource(store *storage.Store, bus *core.EventBus, rules []detection.Rule, activeSensors int) *realSource {
	webRules := make([]Rule, len(rules))
	for i, r := range rules {
		webRules[i] = fromDetectionRule(r)
	}
	return &realSource{store: store, bus: bus, rules: webRules, activeSensors: activeSensors, startedAt: time.Now()}
}

func (r *realSource) Status() Status {
	breakdown := map[string]int{}
	total := 0

	if r.store != nil {
		since := time.Now().Add(-24 * time.Hour)
		alerts, err := r.store.QueryAlerts(storage.AlertFilter{From: sqlNullTime(since)})
		if err == nil {
			total = len(alerts)
			for _, a := range alerts {
				breakdown[string(a.Severity)]++
			}
		}
	}

	return Status{
		ActiveSensors:     r.activeSensors,
		AlertsLast24h:     total,
		SeverityBreakdown: breakdown,
		UptimeSeconds:     int64(time.Since(r.startedAt).Seconds()),
	}
}

func (r *realSource) Events() []Event {
	if r.store == nil {
		return nil
	}
	events, err := r.store.Query(core.EventFilter{Limit: 200})
	if err != nil {
		return nil
	}
	out := make([]Event, len(events))
	for i, e := range events {
		out[i] = fromCoreEvent(e)
	}
	return out
}

func (r *realSource) Alerts() []Alert {
	if r.store == nil {
		return nil
	}
	alerts, err := r.store.QueryAlerts(storage.AlertFilter{Limit: 200})
	if err != nil {
		return nil
	}
	out := make([]Alert, len(alerts))
	for i, a := range alerts {
		out[i] = fromCoreAlert(a)
	}
	return out
}

func (r *realSource) Rules() []Rule {
	return r.rules
}

// SubscribeEvents relays Events from the shared EventBus, converting each
// to the panel's JSON shape. The bus subscription itself is unsubscribed
// (not just abandoned) when the caller's unsubscribe func runs — see
// core.EventBus.Subscribe's doc comment for why that matters for a
// long-running service with many short-lived panel connections.
func (r *realSource) SubscribeEvents() (<-chan Event, func()) {
	busCh, busUnsub := r.bus.Subscribe()
	out := make(chan Event, cap(busCh))

	done := make(chan struct{})
	go func() {
		defer close(out)
		for {
			select {
			case <-done:
				return
			case e, ok := <-busCh:
				if !ok {
					return
				}
				select {
				case out <- fromCoreEvent(e):
				default:
				}
			}
		}
	}()

	unsubscribe := func() {
		close(done)
		busUnsub()
	}
	return out, unsubscribe
}
