package detection

import (
	"fmt"
	"log/slog"
	"path/filepath"
	"strings"
	"sync/atomic"
	"time"

	"github.com/fsnotify/fsnotify"

	"github.com/Hakan/go-ids/internal/core"
)

// SignatureDetector matches Events against a set of Rules loaded from a
// YAML file. The rule set can be hot-reloaded: edit the file and the next
// Detect call uses the new rules, with no downtime and no dropped events
// mid-reload (the swap is a single atomic pointer store).
type SignatureDetector struct {
	path    string
	logger  *slog.Logger
	rules   atomic.Pointer[[]Rule]
	watcher *fsnotify.Watcher
	done    chan struct{}
}

// NewSignatureDetector loads path once and starts watching it for changes.
func NewSignatureDetector(path string, logger *slog.Logger) (*SignatureDetector, error) {
	rules, err := LoadRules(path)
	if err != nil {
		return nil, err
	}

	watcher, err := fsnotify.NewWatcher()
	if err != nil {
		return nil, err
	}
	if err := watcher.Add(filepath.Dir(path)); err != nil {
		watcher.Close()
		return nil, err
	}

	d := &SignatureDetector{
		path:    filepath.Clean(path),
		logger:  logger,
		watcher: watcher,
		done:    make(chan struct{}),
	}
	d.rules.Store(&rules)

	go d.watch()
	return d, nil
}

// Close stops watching the rules file.
func (d *SignatureDetector) Close() error {
	close(d.done)
	return d.watcher.Close()
}

func (d *SignatureDetector) watch() {
	for {
		select {
		case <-d.done:
			return
		case event, ok := <-d.watcher.Events:
			if !ok {
				return
			}
			if filepath.Clean(event.Name) != d.path {
				continue
			}
			if event.Op&(fsnotify.Write|fsnotify.Create) == 0 {
				continue
			}
			d.reload()
		case err, ok := <-d.watcher.Errors:
			if !ok {
				return
			}
			if d.logger != nil {
				d.logger.Warn("detection: rules watch error", "error", err)
			}
		}
	}
}

func (d *SignatureDetector) reload() {
	rules, err := LoadRules(d.path)
	if err != nil {
		// Keep serving the last-known-good rule set — a bad edit must not
		// leave the detector with zero rules (or crash it).
		if d.logger != nil {
			d.logger.Warn("detection: rules reload failed, keeping previous rule set", "path", d.path, "error", err)
		}
		return
	}
	d.rules.Store(&rules)
	if d.logger != nil {
		d.logger.Info("detection: rules reloaded", "path", d.path, "count", len(rules))
	}
}

// Detect evaluates e against every loaded rule, cheapest checks first:
// event type, then port, then the substring pattern match (the only one
// that scans the event's text).
func (d *SignatureDetector) Detect(e core.Event) ([]core.Alert, error) {
	rules := *d.rules.Load()
	var alerts []core.Alert

	for _, r := range rules {
		if r.EventType != "" && r.EventType != e.Type {
			continue
		}
		if r.Port != 0 {
			port, ok := e.Metadata["dst_port"].(int)
			if !ok || port != r.Port {
				continue
			}
		}
		if r.Pattern != "" && !strings.Contains(eventText(e), r.Pattern) {
			continue
		}

		alerts = append(alerts, core.Alert{
			ID:        fmt.Sprintf("alert-%s-%d", r.ID, time.Now().UnixNano()),
			Timestamp: time.Now(),
			Title:     r.Name,
			Severity:  r.Severity,
			Score:     severityScore(r.Severity),
			SourceIP:  e.SourceIP,
			Category:  e.Type,
			RuleID:    r.ID,
			EventIDs:  []string{e.ID},
		})
	}

	return alerts, nil
}

// eventText returns the free-text field a Pattern rule matches against:
// NIDS events carry a payload preview, HIDS events carry a log message.
func eventText(e core.Event) string {
	if s, ok := e.Metadata["payload_preview"].(string); ok {
		return s
	}
	if s, ok := e.Metadata["message"].(string); ok {
		return s
	}
	return ""
}
