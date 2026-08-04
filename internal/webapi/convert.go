package webapi

import (
	"github.com/Hakan/go-ids/internal/core"
	"github.com/Hakan/go-ids/internal/detection"
)

func fromCoreEvent(e core.Event) Event {
	return Event{
		ID:        e.ID,
		Timestamp: e.Timestamp,
		Source:    string(e.Source),
		Type:      e.Type,
		Severity:  Severity(e.Severity),
		SourceIP:  e.SourceIP,
		DestIP:    e.DestIP,
		Metadata:  e.Metadata,
	}
}

func fromCoreAlert(a core.Alert) Alert {
	eventIDs := a.EventIDs
	if eventIDs == nil {
		eventIDs = []string{}
	}
	return Alert{
		ID:            a.ID,
		Timestamp:     a.Timestamp,
		Title:         a.Title,
		Description:   a.Description,
		Severity:      Severity(a.Severity),
		Score:         a.Score,
		RuleID:        a.RuleID,
		CorrelationID: a.CorrelationID,
		EventIDs:      eventIDs,
	}
}

func fromDetectionRule(r detection.Rule) Rule {
	protocol := r.EventType
	if protocol == "" {
		protocol = "any"
	}
	return Rule{
		ID:       r.ID,
		Name:     r.Name,
		Protocol: protocol,
		Severity: Severity(r.Severity),
		Enabled:  true, // detection.Rule has no disabled state today; every loaded rule is active
	}
}
