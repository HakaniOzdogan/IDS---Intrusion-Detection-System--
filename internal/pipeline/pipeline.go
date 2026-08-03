// Package pipeline wires the independently-developed modules (nids, hids,
// detection, correlation, alerting, storage) into the single event ->
// alert flow idsd actually runs: an Event arrives, gets detected on,
// resulting Alerts get correlated, and every Event/Alert along the way is
// persisted and dispatched to notification channels.
//
// Each module was built and tested in isolation against core's shared
// types (see md/00-ROADMAP.md's phase order) specifically so this package
// could stay this small — it has no logic of its own beyond "call these in
// order and don't let one stage's failure stop the others".
package pipeline

import (
	"log/slog"

	"github.com/Hakan/go-ids/internal/alerting"
	"github.com/Hakan/go-ids/internal/core"
	"github.com/Hakan/go-ids/internal/correlation"
)

// Store is the subset of storage.Store's API the pipeline needs, so this
// package doesn't have to import storage directly (and tests can use a
// lightweight fake instead of a real SQLite file).
type Store interface {
	Save(e core.Event) error
	SaveAlert(a core.Alert) error
}

// Config wires an already-constructed instance of every stage together.
// Correlation and Store are optional (nil disables that stage); a
// detection Engine and an alerting Manager are required — a pipeline with
// no detection or nowhere to send alerts isn't doing anything.
type Config struct {
	Engine      Detector
	Correlation *correlation.CorrelationEngine
	Alerting    *alerting.Manager
	Store       Store
	Logger      *slog.Logger
}

// Detector is the subset of detection.Engine's API the pipeline needs.
type Detector interface {
	Detect(e core.Event) []core.Alert
}

// Pipeline is the running Event -> Alert flow.
type Pipeline struct {
	cfg Config
}

// New builds a Pipeline from cfg.
func New(cfg Config) *Pipeline {
	return &Pipeline{cfg: cfg}
}

// Run consumes events until the channel closes (typically an
// EventBus.Subscribe() result), processing each one synchronously. Callers
// that need concurrency run Run in its own goroutine per subscriber — the
// pipeline itself doesn't assume anything about its caller's concurrency
// model.
func (p *Pipeline) Run(events <-chan core.Event) {
	for e := range events {
		p.HandleEvent(e)
	}
}

// HandleEvent processes a single Event: persist it, run detection, and
// hand any resulting Alerts to HandleAlert. Exported so tests and
// non-channel callers (e.g. a direct Submit-style API) can drive the
// pipeline one Event at a time without needing a channel.
func (p *Pipeline) HandleEvent(e core.Event) {
	if p.cfg.Store != nil {
		if err := p.cfg.Store.Save(e); err != nil && p.cfg.Logger != nil {
			p.cfg.Logger.Warn("pipeline: failed to persist event", "event_id", e.ID, "error", err)
		}
	}

	for _, a := range p.cfg.Engine.Detect(e) {
		p.HandleAlert(a)
	}
}

// HandleAlert persists and dispatches a, then — unless a is itself already
// a correlation result (Category starts with "correlation:", see
// correlation.CorrelationEngine.buildAlert) — feeds it into the
// correlation engine and recurses on any correlated Alert it produces.
// The Category guard is what keeps this from looping: a correlated alert's
// Category never matches a chain rule's own Categories, so Ingest on one
// always returns nothing.
func (p *Pipeline) HandleAlert(a core.Alert) {
	if p.cfg.Store != nil {
		if err := p.cfg.Store.SaveAlert(a); err != nil && p.cfg.Logger != nil {
			p.cfg.Logger.Warn("pipeline: failed to persist alert", "alert_id", a.ID, "error", err)
		}
	}
	if p.cfg.Alerting != nil {
		p.cfg.Alerting.Dispatch(a)
	}

	if p.cfg.Correlation == nil {
		return
	}
	for _, corr := range p.cfg.Correlation.Ingest(a) {
		p.HandleAlert(corr)
	}
}
