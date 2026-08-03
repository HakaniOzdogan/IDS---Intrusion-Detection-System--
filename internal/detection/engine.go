package detection

import (
	"log/slog"
	"sync"

	"github.com/Hakan/go-ids/internal/core"
)

// Engine runs every registered core.Detector against each Event in
// parallel and merges their alerts. Signature and anomaly detection are
// independent of each other, so there's no reason for one to wait on the
// other.
type Engine struct {
	detectors []core.Detector
	logger    *slog.Logger
}

// NewEngine builds an Engine running each of detectors on every Detect call.
func NewEngine(logger *slog.Logger, detectors ...core.Detector) *Engine {
	return &Engine{detectors: detectors, logger: logger}
}

// Detect runs every detector against e concurrently and returns the
// combined alerts. A single detector's error is logged and does not stop
// the others from contributing their results.
func (eng *Engine) Detect(e core.Event) []core.Alert {
	var (
		wg     sync.WaitGroup
		mu     sync.Mutex
		merged []core.Alert
	)

	wg.Add(len(eng.detectors))
	for _, det := range eng.detectors {
		go func(det core.Detector) {
			defer wg.Done()
			alerts, err := det.Detect(e)
			if err != nil {
				if eng.logger != nil {
					eng.logger.Warn("detection: detector error", "error", err)
				}
				return
			}
			if len(alerts) == 0 {
				return
			}
			mu.Lock()
			merged = append(merged, alerts...)
			mu.Unlock()
		}(det)
	}
	wg.Wait()

	return merged
}
