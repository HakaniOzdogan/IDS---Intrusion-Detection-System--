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

// defaultChainRules are the correlation chains wired in by default,
// mirroring the scenarios md/10-INTEGRATION-TESTING.md describes.
// Operator-defined rules (loaded from a file) are a natural follow-up but
// out of scope here — see md/07-CORRELATION-ENGINE.md's note that this was
// left for a later pass.
func defaultChainRules(window time.Duration) []correlation.ChainRule {
	return []correlation.ChainRule{
		{
			ID:         "chain-attack-sequence",
			Name:       "Port taraması -> SSH başarısız giriş -> Dosya bütünlük değişikliği",
			Categories: []string{"port_scan", "ssh_login_fail", "fim_change"},
			Window:     window,
		},
		{
			ID:         "chain-ssh-bruteforce",
			Name:       "Tekrarlanan SSH başarısız giriş denemeleri",
			Categories: []string{"ssh_login_fail", "ssh_login_fail", "ssh_login_fail"},
			Window:     30 * time.Second,
		},
	}
}

// defaultCategoryWeights makes repeated/combined signals score higher than
// a plain average of the underlying (often individually low-severity)
// alerts would — see internal/correlation/scoring.go: a correlated chain
// is inherently more significant than any one of its parts, and this is
// how that gets reflected in the final Score/Severity.
func defaultCategoryWeights() map[string]float64 {
	return map[string]float64{"ssh_login_fail": 3.0}
}

// buildPipeline wires detection, correlation, alerting, and storage into a
// pipeline.Pipeline, and returns the EventBus everything else (HIDS/NIDS
// sensors) should publish onto.
func buildPipeline(cfg *config.Config, store *storage.Store, consoleOut io.Writer, logger *slog.Logger) (*core.EventBus, *pipeline.Pipeline, error) {
	bus := core.NewEventBus(1024)

	sig, err := detection.NewSignatureDetector("configs/rules.yaml", logger)
	if err != nil {
		return nil, nil, err
	}
	anomaly := detection.NewAnomalyDetector(detection.AnomalyConfig{
		ZScoreThreshold:       cfg.Thresholds.AnomalyZScore,
		PortScanWindow:        time.Duration(cfg.Thresholds.PortScanWindowSeconds) * time.Second,
		PortScanDistinctPorts: cfg.Thresholds.PortScanDistinctPorts,
	})
	engine := detection.NewEngine(logger, sig, anomaly)

	corrWindow := 5 * time.Minute
	corrEngine := correlation.NewCorrelationEngine(correlation.EngineConfig{
		Window:          corrWindow,
		Rules:           defaultChainRules(corrWindow),
		CategoryWeights: defaultCategoryWeights(),
	})

	mgr := buildAlertManager(cfg, consoleOut, logger)

	p := pipeline.New(pipeline.Config{
		Engine:      engine,
		Correlation: corrEngine,
		Alerting:    mgr,
		Store:       store,
		Logger:      logger,
	})

	return bus, p, nil
}

// buildAlertManager sets up notification channels: console always (so an
// operator has a local audit trail regardless of config), plus a webhook
// per configured "webhook" channel in cfg.Alerting.Channels, each with its
// own rate limiter so a flood of alerts can't hammer an external endpoint.
func buildAlertManager(cfg *config.Config, consoleOut io.Writer, logger *slog.Logger) *alerting.Manager {
	allSeverities := []core.Severity{core.SeverityLow, core.SeverityMedium, core.SeverityHigh, core.SeverityCritical}

	notifiers := map[string]core.Notifier{"console": alerting.NewConsoleNotifier(consoleOut)}
	limiters := map[string]*alerting.TokenBucket{}
	routes := []alerting.ChannelRoute{{Name: "console", Severities: allSeverities}}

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

	return alerting.NewManager(alerting.ManagerConfig{
		Dedup:     alerting.NewDeduplicator(alerting.DefaultDedupWindow),
		Routes:    routes,
		Notifiers: notifiers,
		Limiters:  limiters,
	}, logger)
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
