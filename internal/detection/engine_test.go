package detection

import (
	"errors"
	"testing"

	"github.com/Hakan/go-ids/internal/core"
)

type stubDetector struct {
	alerts []core.Alert
	err    error
}

func (s stubDetector) Detect(core.Event) ([]core.Alert, error) {
	return s.alerts, s.err
}

func TestEngineMergesAlertsFromAllDetectors(t *testing.T) {
	d1 := stubDetector{alerts: []core.Alert{{ID: "a1"}}}
	d2 := stubDetector{alerts: []core.Alert{{ID: "a2"}, {ID: "a3"}}}

	eng := NewEngine(nil, d1, d2)
	alerts := eng.Detect(core.Event{ID: "evt"})

	if len(alerts) != 3 {
		t.Fatalf("got %d alerts, want 3: %+v", len(alerts), alerts)
	}
}

func TestEngineToleratesOneDetectorErroring(t *testing.T) {
	good := stubDetector{alerts: []core.Alert{{ID: "a1"}}}
	bad := stubDetector{err: errors.New("boom")}

	eng := NewEngine(nil, good, bad)
	alerts := eng.Detect(core.Event{ID: "evt"})

	if len(alerts) != 1 || alerts[0].ID != "a1" {
		t.Fatalf("got %+v, want just a1 from the good detector", alerts)
	}
}
