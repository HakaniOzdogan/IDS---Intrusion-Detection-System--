// Package core defines the data model and interfaces shared by every IDS
// module (nids, hids, detection, correlation, alerting, storage). Changing
// these types after other modules depend on them is a breaking change, so
// keep them stable.
package core

import "time"

// Severity is the impact level assigned to an Event or Alert.
type Severity string

const (
	SeverityLow      Severity = "low"
	SeverityMedium   Severity = "medium"
	SeverityHigh     Severity = "high"
	SeverityCritical Severity = "critical"
)

// Source identifies which subsystem produced an Event.
type Source string

const (
	SourceNIDS Source = "nids"
	SourceHIDS Source = "hids"
)

// Event is a single observation produced by NIDS or HIDS, e.g. a parsed
// packet, a log line match, or a file integrity change.
type Event struct {
	ID        string         `json:"id"`
	Timestamp time.Time      `json:"timestamp"`
	Source    Source         `json:"source"`
	Type      string         `json:"type"`
	Severity  Severity       `json:"severity"`
	SourceIP  string         `json:"source_ip,omitempty"`
	DestIP    string         `json:"dest_ip,omitempty"`
	Metadata  map[string]any `json:"metadata,omitempty"`
}

// Alert is raised by a Detector or the CorrelationEngine when one or more
// Events indicate a possible threat.
type Alert struct {
	ID          string    `json:"id"`
	Timestamp   time.Time `json:"timestamp"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Severity    Severity  `json:"severity"`
	Score       float64   `json:"score"`
	// SourceIP carries the triggering Event's source IP forward so alerts
	// can be grouped/correlated without re-fetching the original Events.
	SourceIP string `json:"source_ip,omitempty"`
	// Category is a coarse, stable classification of what kind of
	// detection produced this alert (e.g. "port_scan", "ssh_login_fail",
	// "fim_change") — the CorrelationEngine's chain rules match on this,
	// not on the free-text Title.
	Category      string   `json:"category,omitempty"`
	RuleID        string   `json:"rule_id,omitempty"`
	CorrelationID string   `json:"correlation_id,omitempty"`
	EventIDs      []string `json:"event_ids"`
}
