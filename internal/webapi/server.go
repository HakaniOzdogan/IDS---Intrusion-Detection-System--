package webapi

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/Hakan/go-ids/internal/core"
	"github.com/Hakan/go-ids/internal/detection"
	"github.com/Hakan/go-ids/internal/storage"
)

// Server serves the IDS API consumed by the frontend panel, plus
// operational endpoints (health/readiness/metrics) for the real service.
type Server struct {
	src       dataSource
	logger    *slog.Logger
	startedAt time.Time
	ready     ReadyFunc
}

// NewServer builds a Server backed by seeded mock data (Faz 1 scope) —
// used for local frontend development/tests. Real deployments use
// NewServerWithPipeline instead.
func NewServer(logger *slog.Logger) *Server {
	return &Server{src: newMockStore(), logger: logger, startedAt: time.Now()}
}

// NewServerWithPipeline builds a Server backed by the real pipeline: past
// Events/Alerts come from store, live Events stream from bus (the same bus
// NIDS/HIDS publish to and detection consumes from), and rules reflects
// the signature rule set idsd loaded at startup. activeSensors is the
// count of enabled sensors (0-2), for the panel's status card.
func NewServerWithPipeline(logger *slog.Logger, store *storage.Store, bus *core.EventBus, rules []detection.Rule, activeSensors int) *Server {
	return &Server{src: newRealSource(store, bus, rules, activeSensors), logger: logger, startedAt: time.Now()}
}

// SetReadyFunc installs the readiness check /readyz reports. Optional —
// omitting it means /readyz always reports ready.
func (s *Server) SetReadyFunc(f ReadyFunc) {
	s.ready = f
}

// Handler returns the http.Handler with all API routes registered.
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/status", s.handleStatus)
	mux.HandleFunc("GET /api/events", s.handleEvents)
	mux.HandleFunc("GET /api/events/stream", s.handleEventStream)
	mux.HandleFunc("GET /api/alerts", s.handleAlerts)
	mux.HandleFunc("GET /api/rules", s.handleRules)
	mux.HandleFunc("GET /healthz", s.handleHealthz)
	mux.HandleFunc("GET /readyz", s.handleReadyz)
	mux.HandleFunc("GET /metrics", s.handleMetrics)
	return withCORS(mux)
}

func withCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, OPTIONS")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(v)
}

func (s *Server) handleStatus(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, s.src.Status())
}

func (s *Server) handleEvents(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, s.src.Events())
}

func (s *Server) handleAlerts(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, s.src.Alerts())
}

func (s *Server) handleRules(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, s.src.Rules())
}

// handleEventStream is a Server-Sent Events endpoint streaming new Events
// as they arrive — mock ones on a timer (NewServer) or real ones off the
// pipeline's EventBus (NewServerWithPipeline), transparently to this
// handler either way.
func (s *Server) handleEventStream(w http.ResponseWriter, r *http.Request) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "streaming unsupported", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")

	events, unsubscribe := s.src.SubscribeEvents()
	defer unsubscribe()

	for {
		select {
		case <-r.Context().Done():
			return
		case e, ok := <-events:
			if !ok {
				return
			}
			b, err := json.Marshal(e)
			if err != nil {
				s.logger.Error("marshal event for SSE", "error", err)
				continue
			}
			fmt.Fprintf(w, "data: %s\n\n", b)
			flusher.Flush()
		}
	}
}
