package main

import (
	"io"
	"log/slog"
	"time"

	"github.com/Hakan/go-ids/internal/alerting"
	"github.com/Hakan/go-ids/internal/config"
	"github.com/Hakan/go-ids/internal/core"
	"github.com/Hakan/go-ids/internal/correlation"
	"github.com/Hakan/go-ids/internal/detection"
	"github.com/Hakan/go-ids/internal/hids"
	"github.com/Hakan/go-ids/internal/pipeline"
	"github.com/Hakan/go-ids/internal/storage"
)

// correlationRulesPath is the chain-rule definitions correlation.LoadRules
// reads — see configs/correlation.yaml. Editing that file (adding a chain,
// retuning a category weight) takes effect on the next idsd restart, no
// rebuild needed — see md/07-CORRELATION-ENGINE.md 6.2.
const correlationRulesPath = "configs/correlation.yaml"

// signatureRulesPath is the detection signature rule set (hot-reloaded —
// see internal/detection/signature.go — unlike correlation's, which only
// takes effect on restart; correlation state is a live in-memory buffer
// that a rule-set swap could leave in an inconsistent shape, so this
// project doesn't attempt hot-reload there).
const signatureRulesPath = "configs/rules.yaml"

// Components bundles everything buildPipeline constructs that something
// else (main.go's webapi wiring, in particular) also needs a handle to.
type Components struct {
	Bus      *core.EventBus
	Pipeline *pipeline.Pipeline
	SSE      *alerting.SSENotifier
	Rules    []detection.Rule
}

// buildPipeline wires detection, correlation, alerting, and storage into a
// pipeline.Pipeline, and returns the EventBus everything else (HIDS/NIDS
// sensors) should publish onto.
func buildPipeline(cfg *config.Config, store *storage.Store, consoleOut io.Writer, logger *slog.Logger) (*Components, error) {
	bus := core.NewEventBus(1024)

	sig, err := detection.NewSignatureDetector(signatureRulesPath, logger)
	if err != nil {
		return nil, err
	}
	rules, err := detection.LoadRules(signatureRulesPath)
	if err != nil {
		return nil, err
	}
	anomaly := detection.NewAnomalyDetector(detection.AnomalyConfig{
		ZScoreThreshold:       cfg.Thresholds.AnomalyZScore,
		PortScanWindow:        time.Duration(cfg.Thresholds.PortScanWindowSeconds) * time.Second,
		PortScanDistinctPorts: cfg.Thresholds.PortScanDistinctPorts,
	})
	engine := detection.NewEngine(logger, sig, anomaly)

	chainRules, categoryWeights, err := correlation.LoadRules(correlationRulesPath)
	if err != nil {
		return nil, err
	}
	corrWindow := 5 * time.Minute
	for _, r := range chainRules {
		if r.Window > corrWindow {
			corrWindow = r.Window
		}
	}
	corrEngine := correlation.NewCorrelationEngine(correlation.EngineConfig{
		Window:          corrWindow,
		Rules:           chainRules,
		CategoryWeights: categoryWeights,
	})

	mgr, sse := buildAlertManager(cfg, consoleOut, logger)

	p := pipeline.New(pipeline.Config{
		Engine:      engine,
		Correlation: corrEngine,
		Alerting:    mgr,
		Store:       store,
		Logger:      logger,
	})

	return &Components{Bus: bus, Pipeline: p, SSE: sse, Rules: rules}, nil
}

// buildAlertManager sets up notification channels: console always (so an
// operator has a local audit trail regardless of config), an SSENotifier
// always (so the panel's live Alerts feed has something to subscribe to,
// same as it does for Events via the EventBus), plus a webhook per
// configured "webhook" channel in cfg.Alerting.Channels, each with its own
// rate limiter so a flood of alerts can't hammer an external endpoint.
func buildAlertManager(cfg *config.Config, consoleOut io.Writer, logger *slog.Logger) (*alerting.Manager, *alerting.SSENotifier) {
	allSeverities := []core.Severity{core.SeverityLow, core.SeverityMedium, core.SeverityHigh, core.SeverityCritical}

	sse := alerting.NewSSENotifier(64)
	notifiers := map[string]core.Notifier{
		"console": alerting.NewConsoleNotifier(consoleOut),
		"sse":     sse,
	}
	limiters := map[string]*alerting.TokenBucket{}
	routes := []alerting.ChannelRoute{
		{Name: "console", Severities: allSeverities},
		{Name: "sse", Severities: allSeverities},
	}

	for i, ch := range cfg.Alerting.Channels {
		if ch.Type != "webhook" || ch.URL == "" {
			continue
		}
		name := "webhook"
		if i > 0 {
			name = "webhook-" + string(rune('0'+i))
		}
		notifiers[name] = alerting.NewWebhookNotifier(ch.URL)
		limiters[name] = alerting.NewTokenBucket(5, 1) // burst of 5, refills 1/sec
		routes = append(routes, alerting.ChannelRoute{Name: name, Severities: []core.Severity{core.SeverityHigh, core.SeverityCritical}})
	}

	mgr := alerting.NewManager(alerting.ManagerConfig{
		Dedup:     alerting.NewDeduplicator(alerting.DefaultDedupWindow),
		Routes:    routes,
		Notifiers: notifiers,
		Limiters:  limiters,
	}, logger)
	return mgr, sse
}

// watchHIDS starts log tailing and FIM watching for every path configured
// under sensors.hids, publishing resulting Events onto bus.
func watchHIDS(cfg *config.Config, bus *core.EventBus, logger *slog.Logger) (*hids.Sensor, error) {
	sensor := hids.NewSensor(bus, logger)

	for _, p := range cfg.Sensors.HIDS.LogPaths {
		if err := sensor.WatchLogFile(p); err != nil {
			return nil, err
		}
	}
	if len(cfg.Sensors.HIDS.WatchPaths) > 0 {
		if err := sensor.WatchFileIntegrity(cfg.Sensors.HIDS.WatchPaths); err != nil {
			return nil, err
		}
	}

	return sensor, nil
}
