package alerting

import (
	"log/slog"
	"time"

	"github.com/Hakan/go-ids/internal/core"
)

// ManagerConfig wires together everything Dispatch needs.
type ManagerConfig struct {
	Dedup  *Deduplicator
	Routes []ChannelRoute
	// Notifiers maps a channel name (as used in Routes) to the Notifier
	// that delivers to it.
	Notifiers map[string]core.Notifier
	// Limiters optionally rate-limits individual channels by name; a
	// channel with no entry here is unlimited.
	Limiters map[string]*TokenBucket
}

// Manager is the alerting pipeline's entry point: deduplicate, route by
// severity, rate-limit per channel, deliver — never letting one bad
// channel (down webhook, full buffer) affect delivery on the others, and
// never panicking or erroring the caller over something as routine as a
// hit rate limit.
type Manager struct {
	cfg    ManagerConfig
	logger *slog.Logger
}

// NewManager builds a Manager from cfg.
func NewManager(cfg ManagerConfig, logger *slog.Logger) *Manager {
	return &Manager{cfg: cfg, logger: logger}
}

// Dispatch delivers a to every channel routed for its severity, skipping
// duplicates and rate-limited channels.
func (m *Manager) Dispatch(a core.Alert) {
	if m.cfg.Dedup != nil {
		if dup, count := m.cfg.Dedup.Check(a); dup {
			if m.logger != nil {
				m.logger.Info("alerting: suppressed duplicate alert", "fingerprint", Fingerprint(a), "count", count)
			}
			return
		}
	}

	for _, channel := range channelsFor(m.cfg.Routes, a.Severity) {
		notifier, ok := m.cfg.Notifiers[channel]
		if !ok {
			continue
		}

		if limiter, ok := m.cfg.Limiters[channel]; ok && !limiter.Allow() {
			if m.logger != nil {
				m.logger.Warn("alerting: channel rate limit exceeded, dropping notification", "channel", channel, "alert_id", a.ID)
			}
			continue
		}

		if err := notifier.Notify(a); err != nil && m.logger != nil {
			m.logger.Warn("alerting: notify failed", "channel", channel, "alert_id", a.ID, "error", err)
		}
	}
}

// DefaultDedupWindow is a reasonable out-of-the-box suppression window for
// repeat alerts of the same condition.
const DefaultDedupWindow = 60 * time.Second
