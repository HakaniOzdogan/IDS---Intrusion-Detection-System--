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
		go runRetentionLoop(store, cfg.Storage.Path, cfg.Storage.RetentionDays, logger)
	}

	comp, err := buildPipeline(cfg, store, os.Stdout, logger)
	if err != nil {
		logger.Error("failed to build detection/alerting pipeline", "error", err)
		os.Exit(1)
	}
	pipelineEvents, _ := comp.Bus.Subscribe() // lives for the process lifetime, never unsubscribed
	go comp.Pipeline.Run(pipelineEvents)

	activeSensors := 0
	if cfg.Sensors.HIDS.Enabled {
		hidsSensor, err := watchHIDS(cfg, comp.Bus, logger)
		if err != nil {
			logger.Error("failed to start HIDS watchers", "error", err)
			os.Exit(1)
		}
		defer hidsSensor.Close()
		activeSensors++
		logger.Info("hids watching", "log_paths", cfg.Sensors.HIDS.LogPaths, "watch_paths", cfg.Sensors.HIDS.WatchPaths)
	}

	if cfg.Sensors.NIDS.Enabled {
		closeNIDS, err := startNIDS(cfg, comp.Bus, logger)
		if err != nil {
			logger.Error("failed to start NIDS capture", "error", err)
			os.Exit(1)
		}
		if closeNIDS != nil {
			defer closeNIDS()
			activeSensors++
		}
	}

	addr := ":8090"
	srv := webapi.NewServerWithPipeline(logger, store, comp.Bus, comp.Rules, activeSensors)
	if store != nil {
		srv.SetReadyFunc(store.Ping)
	}

	logger.Info("api server listening", "addr", addr)
	if err := http.ListenAndServe(addr, srv.Handler()); err != nil {
		logger.Error("server stopped", "error", err)
		os.Exit(1)
	}
}

// diskSpaceWarnPercent is the disk-usage threshold at which retention runs
// log a warning — an early signal to an operator before storage.RunRetention
// (or plain write failures) can no longer keep up with incoming data.
const diskSpaceWarnPercent = 90.0

func runRetentionLoop(store *storage.Store, storagePath string, retentionDays int, logger *slog.Logger) {
	ticker := time.NewTicker(24 * time.Hour)
	defer ticker.Stop()
	for range ticker.C {
		checkDiskSpace(storagePath, logger)

		events, alerts, err := store.RunRetention(retentionDays)
		if err != nil {
			logger.Error("retention run failed", "error", err)
			continue
		}
		logger.Info("retention run complete", "events_deleted", events, "alerts_deleted", alerts)
	}
}

func checkDiskSpace(storagePath string, logger *slog.Logger) {
	usage, warn, err := storage.CheckDiskSpace(storagePath, diskSpaceWarnPercent)
	if err != nil {
		logger.Warn("disk space check failed", "path", storagePath, "error", err)
		return
	}
	if warn {
		logger.Warn("disk usage above warning threshold", "used_percent", usage.UsedPercent(), "free_bytes", usage.FreeBytes)
	}
}
