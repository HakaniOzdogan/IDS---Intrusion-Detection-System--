package correlation

import "github.com/Hakan/go-ids/internal/core"

// score computes a chain match's combined score as the weighted average of
// its constituent alerts' own scores, weight per Category (operator-tunable
// via CategoryWeights; unlisted categories default to 1.0). It's a pure
// function of its inputs, so the same matched set always produces the same
// score — required by md/07-CORRELATION-ENGINE.md's determinism gate.
func score(matched []core.Alert, weights map[string]float64) float64 {
	if len(matched) == 0 {
		return 0
	}

	var total float64
	for _, a := range matched {
		w := 1.0
		if weights != nil {
			if v, ok := weights[a.Category]; ok {
				w = v
			}
		}
		total += w * a.Score
	}
	avg := total / float64(len(matched))
	if avg > 100 {
		avg = 100
	}
	return avg
}

// severityFromScore buckets a 0-100 score into a Severity, the inverse of
// detection.severityScore's mapping.
func severityFromScore(s float64) core.Severity {
	switch {
	case s >= 90:
		return core.SeverityCritical
	case s >= 65:
		return core.SeverityHigh
	case s >= 40:
		return core.SeverityMedium
	default:
		return core.SeverityLow
	}
}
