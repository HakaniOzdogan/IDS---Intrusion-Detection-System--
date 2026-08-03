// Package alerting delivers core.Alerts to configured channels
// (console, webhook, SSE, ...), deduplicating repeats and rate-limiting
// each channel so a single noisy detector can't flood an operator or an
// external service.
package alerting

import (
	"fmt"
	"io"
	"sync"

	"github.com/Hakan/go-ids/internal/core"
)

// ConsoleNotifier writes each Alert as a single line to w (stdout in
// production). Safe for concurrent use.
type ConsoleNotifier struct {
	mu sync.Mutex
	w  io.Writer
}

// NewConsoleNotifier builds a ConsoleNotifier writing to w.
func NewConsoleNotifier(w io.Writer) *ConsoleNotifier {
	return &ConsoleNotifier{w: w}
}

// Notify implements core.Notifier.
func (n *ConsoleNotifier) Notify(a core.Alert) error {
	n.mu.Lock()
	defer n.mu.Unlock()
	_, err := fmt.Fprintf(n.w, "[%s] %s severity=%s score=%.1f source_ip=%s rule=%s\n",
		a.Timestamp.Format("2006-01-02T15:04:05Z07:00"), a.Title, a.Severity, a.Score, a.SourceIP, a.RuleID)
	return err
}
