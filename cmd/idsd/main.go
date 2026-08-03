// Command idsd is the main IDS service daemon.
package main

import (
	"flag"
	"net/http"
	"os"

	"github.com/Hakan/go-ids/internal/config"
	"github.com/Hakan/go-ids/internal/core"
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

	addr := ":8090"
	srv := webapi.NewServer(logger)

	logger.Info("api server listening", "addr", addr)
	if err := http.ListenAndServe(addr, srv.Handler()); err != nil {
		logger.Error("server stopped", "error", err)
		os.Exit(1)
	}
}
