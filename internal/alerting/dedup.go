package alerting

import (
	"fmt"
	"sync"
	"time"

	"github.com/Hakan/go-ids/internal/core"
)

// Fingerprint identifies "the same underlying condition" for deduplication
// purposes: same source, same rule/category, same correlation — repeats of
// exactly this combination are what should be suppressed, not merged
// across genuinely different alerts that happen to share a severity.
func Fingerprint(a core.Alert) string {
	rule := a.RuleID
	if rule == "" {
		rule = a.Category
	}
	return fmt.Sprintf("%s|%s|%s", a.SourceIP, rule, a.CorrelationID)
}

type dedupEntry struct {
	firstSeen time.Time
	lastSeen  time.Time
	count     int
}

// Deduplicator suppresses repeat alerts sharing the same Fingerprint within
// Window, instead reporting how many times that same condition has fired —
// so an operator sees "port scan from X.X.X.X (x37)" once, not 37 separate
// notifications.
type Deduplicator struct {
	window time.Duration
	mu     sync.Mutex
	seen   map[string]*dedupEntry
}

// NewDeduplicator builds a Deduplicator suppressing repeats within window.
func NewDeduplicator(window time.Duration) *Deduplicator {
	return &Deduplicator{window: window, seen: make(map[string]*dedupEntry)}
}

// Check records a and reports whether it's a duplicate of one seen within
// the window, plus the running count for that fingerprint (including this
// occurrence). The first occurrence of any fingerprint is never a
// duplicate.
func (d *Deduplicator) Check(a core.Alert) (isDuplicate bool, count int) {
	fp := Fingerprint(a)
	now := a.Timestamp
	if now.IsZero() {
		now = time.Now()
	}

	d.mu.Lock()
	defer d.mu.Unlock()

	entry, ok := d.seen[fp]
	if !ok || now.Sub(entry.lastSeen) > d.window {
		d.seen[fp] = &dedupEntry{firstSeen: now, lastSeen: now, count: 1}
		return false, 1
	}

	entry.lastSeen = now
	entry.count++
	return true, entry.count
}
