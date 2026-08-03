// Package correlation groups alerts from different detectors/sources by
// context (currently: source IP) and looks for chains of related activity,
// producing higher-confidence, scored core.Alerts that reference every
// alert that fed into them.
package correlation

import (
	"sync"
	"time"

	"github.com/Hakan/go-ids/internal/core"
)

// AlertBuffer holds a bounded, time-windowed history of Alerts per key
// (source IP). Alerts are kept in arrival order; Prune drops everything
// older than window, which callers do on every Add so memory use stays
// bounded by (keys currently active) x (alerts per key within window)
// rather than growing without bound over a long-running process.
type AlertBuffer struct {
	mu     sync.Mutex
	window time.Duration
	byKey  map[string][]core.Alert
}

// NewAlertBuffer returns an AlertBuffer that retains, per key, alerts no
// older than window.
func NewAlertBuffer(window time.Duration) *AlertBuffer {
	return &AlertBuffer{window: window, byKey: make(map[string][]core.Alert)}
}

// Add appends a to key's history and prunes anything now outside the
// window, using a's timestamp as "now" (the buffer is driven by alert
// arrival, not a wall clock, so it stays deterministic in tests).
func (b *AlertBuffer) Add(key string, a core.Alert) {
	if key == "" {
		return
	}
	b.mu.Lock()
	defer b.mu.Unlock()

	cutoff := a.Timestamp.Add(-b.window)
	list := append(b.byKey[key], a)
	kept := list[:0]
	for _, x := range list {
		if x.Timestamp.After(cutoff) {
			kept = append(kept, x)
		}
	}
	b.byKey[key] = kept
}

// Recent returns a copy of key's current (already-pruned) alert history,
// oldest first.
func (b *AlertBuffer) Recent(key string) []core.Alert {
	b.mu.Lock()
	defer b.mu.Unlock()
	out := make([]core.Alert, len(b.byKey[key]))
	copy(out, b.byKey[key])
	return out
}
