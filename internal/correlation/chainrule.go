package correlation

import (
	"time"

	"github.com/Hakan/go-ids/internal/core"
)

// ChainRule describes a sequence of alert Categories that, seen for the
// same key (source IP) in order within Window, together indicate a more
// serious, multi-step situation than any single alert does on its own —
// e.g. Categories: ["port_scan", "ssh_login_fail", "fim_change"]. There's
// no severity field here: the correlated alert's severity is derived from
// its Score (see scoring.go), same as every other alert in the system —
// operators tune how serious a chain ends up looking via
// EngineConfig.CategoryWeights, not by hardcoding it per rule.
type ChainRule struct {
	ID         string
	Name       string
	Categories []string
	Window     time.Duration
}

// match performs a greedy, leftmost, in-order scan of history (assumed
// oldest-first) for one occurrence of each of rule.Categories in sequence.
// It's intentionally the simplest correct algorithm for this: rules have a
// handful of steps, and history within a correlation window is small, so
// there's no case here where a smarter subsequence search would matter.
func (r ChainRule) match(history []core.Alert) ([]core.Alert, bool) {
	if len(r.Categories) == 0 {
		return nil, false
	}

	matched := make([]core.Alert, 0, len(r.Categories))
	step := 0
	for _, a := range history {
		if step >= len(r.Categories) {
			break
		}
		if a.Category == r.Categories[step] {
			matched = append(matched, a)
			step++
		}
	}
	if step != len(r.Categories) {
		return nil, false
	}
	if matched[len(matched)-1].Timestamp.Sub(matched[0].Timestamp) > r.Window {
		return nil, false
	}
	return matched, true
}
