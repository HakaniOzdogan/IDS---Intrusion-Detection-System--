// Package detection evaluates core.Events against signature rules and
// statistical anomaly baselines, producing core.Alerts.
package detection

import (
	"fmt"

	"github.com/Hakan/go-ids/internal/core"
)

// Rule is a single signature: match on cheap fields first (EventType, Port),
// then the more expensive Pattern substring match — evaluation order in
// SignatureDetector.Detect follows this same cheap-first principle so a
// high-traffic event that fails an early field check never pays for a
// pattern scan.
type Rule struct {
	ID        string        `mapstructure:"id"`
	Name      string        `mapstructure:"name"`
	EventType string        `mapstructure:"event_type"` // core.Event.Type to match; empty = any
	Port      int           `mapstructure:"port"`       // metadata["dst_port"] to match; 0 = any
	Pattern   string        `mapstructure:"pattern"`    // substring to find in the event's text; empty = always matches
	Severity  core.Severity `mapstructure:"severity"`
}

func (r Rule) validate() error {
	if r.ID == "" {
		return fmt.Errorf("rule missing required field: id")
	}
	if r.Name == "" {
		return fmt.Errorf("rule %q missing required field: name", r.ID)
	}
	switch r.Severity {
	case core.SeverityLow, core.SeverityMedium, core.SeverityHigh, core.SeverityCritical:
	default:
		return fmt.Errorf("rule %q: invalid severity %q", r.ID, r.Severity)
	}
	return nil
}

// severityScore maps a Severity to the numeric score core.Alert.Score
// carries, consistent across every detector so Correlation (Faz 6) can
// compare alerts from different sources on the same scale.
func severityScore(s core.Severity) float64 {
	switch s {
	case core.SeverityLow:
		return 25
	case core.SeverityMedium:
		return 50
	case core.SeverityHigh:
		return 75
	case core.SeverityCritical:
		return 100
	default:
		return 0
	}
}
