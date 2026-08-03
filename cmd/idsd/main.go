// Command idsd is the main IDS service daemon.
package main

import (
	"flag"
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/Hakan/go-ids/internal/config"
	"github.com/Hakan/go-ids/internal/core"
	"github.com/Hakan/go-ids/internal/storage"
	"github.com/Hakan/go-ids/internal/webapi"
)

func main() {
	configPath := flag.String("config", "configs/config.yaml", "path to config YAML file")
	flag.Parse()

	cfg, err := config.Load(*configPath)
	if err != nil {
		// Config isn't loaded yet, so fall back to a default-level logger just
		// to report why startup failed.
		core.NewLogger(os.Stderr, "info").Error("failed to load config", "path", *configPath, "error", err)
		os.Exit(1)
	}

	logger := core.NewLogger(os.Stdout, cfg.Log.Level)
	logger.Info("idsd starting", "config", *configPath)

	var store *storage.Store
	if cfg.Modules.Storage {
		store, err = storage.Open(cfg.Storage.Path)
		if err != nil {
			logger.Error("failed to open storage", "path", cfg.Storage.Path, "error", err)
			os.Exit(1)
		}
		defer store.Close()
		go runRetentionLoop(store, cfg.Storage.RetentionDays, logger)
	}

	bus, p, err := buildPipeline(cfg, store, os.Stdout, logger)
	if err != nil {
		logger.Error("failed to build detection/alerting pipeline", "error", err)
		os.Exit(1)
	}
	go p.Run(bus.Subscribe())

	if cfg.Sensors.HIDS.Enabled {
		hidsSensor, err := watchHIDS(cfg, bus, logger)
		if err != nil {
			logger.Error("failed to start HIDS watchers", "error", err)
			os.Exit(1)
		}
		defer hidsSensor.Close()
		logger.Info("hids watching", "log_paths", cfg.Sensors.HIDS.LogPaths, "watch_paths", cfg.Sensors.HIDS.WatchPaths)
	}

	if cfg.Sensors.NIDS.Enabled {
		logger.Warn("nids live capture not started: requires building idsd with -tags pcap (see internal/nids/capture_pcap.go)")
	}

	// The panel's API is still served from mock data (Faz 1 scope) — wiring
	// it to the real pipeline above is a separate concern the roadmap
	// doesn't ask this phase to take on.
	addr := ":8090"
	srv := webapi.NewServer(logger)
	if store != nil {
		srv.SetReadyFunc(store.Ping)
	}

	logger.Info("api server listening", "addr", addr)
	if err := http.ListenAndServe(addr, srv.Handler()); err != nil {
		logger.Error("server stopped", "error", err)
		os.Exit(1)
	}
}

func runRetentionLoop(store *storage.Store, retentionDays int, logger *slog.Logger) {
	ticker := time.NewTicker(24 * time.Hour)
	defer ticker.Stop()
	for range ticker.C {
		events, alerts, err := store.RunRetention(retentionDays)
		if err != nil {
			logger.Error("retention run failed", "error", err)
			continue
		}
		logger.Info("retention run complete", "events_deleted", events, "alerts_deleted", alerts)
	}
}
