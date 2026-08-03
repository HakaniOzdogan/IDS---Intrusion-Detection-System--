package webapi

import (
	"fmt"
	"net/http"
	"time"
)

// ReadyFunc reports whether the service is ready to serve traffic (e.g.
// storage reachable, sensors initialized). A nil ReadyFunc on Server means
// "always ready" — fine for the mock-data Faz 1 panel, but real deployments
// should set one once idsd's real pipeline exists to check.
type ReadyFunc func() error

func (s *Server) handleHealthz(w http.ResponseWriter, _ *http.Request) {
	// Liveness: "is the process able to respond at all". Deliberately has
	// no dependency checks — a live-but-not-ready process (e.g. still
	// opening its database) should still answer /healthz so an
	// orchestrator doesn't kill-and-restart it while it's merely starting
	// up; that's what /readyz is for.
	w.WriteHeader(http.StatusOK)
}

func (s *Server) handleReadyz(w http.ResponseWriter, _ *http.Request) {
	if s.ready != nil {
		if err := s.ready(); err != nil {
			w.WriteHeader(http.StatusServiceUnavailable)
			fmt.Fprintf(w, "not ready: %v\n", err)
			return
		}
	}
	w.WriteHeader(http.StatusOK)
}

// handleMetrics exposes a minimal hand-rolled Prometheus text-format
// endpoint. A handful of gauges/counters, not the full client_golang
// library — enough for "is idsd up and how long has it run" scraping
// without pulling in a dependency this project doesn't otherwise need.
func (s *Server) handleMetrics(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/plain; version=0.0.4")
	fmt.Fprintf(w, "# HELP idsd_up 1 if the process is running.\n")
	fmt.Fprintf(w, "# TYPE idsd_up gauge\n")
	fmt.Fprintf(w, "idsd_up 1\n")
	fmt.Fprintf(w, "# HELP idsd_uptime_seconds Seconds since the process started.\n")
	fmt.Fprintf(w, "# TYPE idsd_uptime_seconds counter\n")
	fmt.Fprintf(w, "idsd_uptime_seconds %.0f\n", time.Since(s.startedAt).Seconds())
}
