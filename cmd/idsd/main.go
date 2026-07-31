// Command idsd is the main IDS service daemon.
package main

import (
	"log/slog"
	"net/http"
	"os"

	"github.com/Hakan/go-ids/internal/webapi"
)

func main() {
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	logger.Info("idsd starting")

	addr := ":8090"
	srv := webapi.NewServer(logger)

	logger.Info("api server listening", "addr", addr)
	if err := http.ListenAndServe(addr, srv.Handler()); err != nil {
		logger.Error("server stopped", "error", err)
		os.Exit(1)
	}
}
