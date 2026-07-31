// Package webapi provides the HTTP API that the frontend panel talks to.
//
// This is Faz 1 scope: the JSON shapes below are the contract the frontend is
// built against. Faz 2 will introduce the real internal/core.Event/Alert
// types; the handlers here should be swapped to read from real modules
// without changing these shapes.
package webapi

import "time"

// Severity levels used across events and alerts.
type Severity string

const (
	SeverityLow      Severity = "low"
	SeverityMedium   Severity = "medium"
	SeverityHigh     Severity = "high"
	SeverityCritical Severity = "critical"
)

// Event is a single observation from NIDS or HIDS.
type Event struct {
	ID        string         `json:"id"`
	Timestamp time.Time      `json:"timestamp"`
	Source    string         `json:"source"` // "nids" | "hids"
	Type      string         `json:"type"`   // e.g. "port_scan", "ssh_login_fail", "fim_change"
	Severity  Severity       `json:"severity"`
	SourceIP  string         `json:"source_ip,omitempty"`
	DestIP    string         `json:"dest_ip,omitempty"`
	Metadata  map[string]any `json:"metadata,omitempty"`
}

// Alert is one or more correlated Events raised to the operator's attention.
type Alert struct {
	ID            string    `json:"id"`
	Timestamp     time.Time `json:"timestamp"`
	Title         string    `json:"title"`
	Description   string    `json:"description"`
	Severity      Severity  `json:"severity"`
	Score         float64   `json:"score"`
	RuleID        string    `json:"rule_id,omitempty"`
	CorrelationID string    `json:"correlation_id,omitempty"`
	EventIDs      []string  `json:"event_ids"`
}

// Rule is a read-only view of a signature/detection rule.
type Rule struct {
	ID       string   `json:"id"`
	Name     string   `json:"name"`
	Protocol string   `json:"protocol"`
	Severity Severity `json:"severity"`
	Enabled  bool     `json:"enabled"`
}

// Status is the overall system health/summary shown on the Dashboard.
type Status struct {
	ActiveSensors     int            `json:"active_sensors"`
	AlertsLast24h     int            `json:"alerts_last_24h"`
	SeverityBreakdown map[string]int `json:"severity_breakdown"`
	UptimeSeconds     int64          `json:"uptime_seconds"`
}
