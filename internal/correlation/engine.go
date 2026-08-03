package correlation

import (
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/Hakan/go-ids/internal/core"
)

// EngineConfig configures a CorrelationEngine.
type EngineConfig struct {
	// Window bounds how far back the AlertBuffer looks — should be at
	// least as large as the widest ChainRule.Window.
	Window time.Duration
	Rules  []ChainRule
	// CategoryWeights lets operators tune which alert categories matter
	// more in a chain's combined score (see scoring.go); nil means every
	// category weighs 1.0.
	CategoryWeights map[string]float64
}

// CorrelationEngine buffers incoming Alerts per source IP and evaluates
// ChainRules against that buffer, producing new, higher-level Alerts for
// matched chains.
type CorrelationEngine struct {
	cfg    EngineConfig
	buffer *AlertBuffer

	mu          sync.Mutex
	lastTrigger map[string]string // "key|ruleID" -> ID of the alert that last completed this chain
}

// NewCorrelationEngine builds a CorrelationEngine from cfg.
func NewCorrelationEngine(cfg EngineConfig) *CorrelationEngine {
	return &CorrelationEngine{
		cfg:         cfg,
		buffer:      NewAlertBuffer(cfg.Window),
		lastTrigger: make(map[string]string),
	}
}

// Ingest records a into the buffer keyed by its SourceIP and returns any
// new correlated Alerts triggered by it. An Alert with no SourceIP can
// still be a valid detection on its own, it just can't participate in
// IP-keyed correlation.
func (e *CorrelationEngine) Ingest(a core.Alert) []core.Alert {
	if a.SourceIP == "" {
		return nil
	}
	e.buffer.Add(a.SourceIP, a)
	history := e.buffer.Recent(a.SourceIP)

	var produced []core.Alert
	for _, rule := range e.cfg.Rules {
		matched, ok := rule.match(history)
		if !ok {
			continue
		}

		// The match must actually involve the alert we just ingested —
		// otherwise the same historical chain re-triggers on every
		// unrelated later alert for this IP, for as long as it stays in
		// the window.
		terminal := matched[len(matched)-1]
		if terminal.ID != a.ID {
			continue
		}

		triggerKey := a.SourceIP + "|" + rule.ID
		e.mu.Lock()
		already := e.lastTrigger[triggerKey] == terminal.ID
		e.lastTrigger[triggerKey] = terminal.ID
		e.mu.Unlock()
		if already {
			continue
		}

		produced = append(produced, e.buildAlert(rule, matched))
	}

	return produced
}

func (e *CorrelationEngine) buildAlert(rule ChainRule, matched []core.Alert) core.Alert {
	eventIDs := make([]string, 0, len(matched))
	alertIDs := make([]string, 0, len(matched))
	for _, a := range matched {
		eventIDs = append(eventIDs, a.EventIDs...)
		alertIDs = append(alertIDs, a.ID)
	}

	sc := score(matched, e.cfg.CategoryWeights)
	correlationID := fmt.Sprintf("corr-%s-%d", rule.ID, matched[len(matched)-1].Timestamp.UnixNano())

	return core.Alert{
		ID:            correlationID,
		Timestamp:     matched[len(matched)-1].Timestamp,
		Title:         rule.Name,
		Description:   fmt.Sprintf("Korelasyon zinciri eşleşti: %s (alarmlar: %s)", strings.Join(rule.Categories, " -> "), strings.Join(alertIDs, ", ")),
		Severity:      severityFromScore(sc),
		Score:         sc,
		SourceIP:      matched[0].SourceIP,
		Category:      "correlation:" + rule.ID,
		RuleID:        rule.ID,
		CorrelationID: correlationID,
		EventIDs:      eventIDs,
	}
}
