package alerting

import "github.com/Hakan/go-ids/internal/core"

// ChannelRoute names a notification channel and lists the severities that
// should be delivered to it — e.g. {Name: "webhook", Severities: [high,
// critical]} while a "console" route takes everything.
type ChannelRoute struct {
	Name       string
	Severities []core.Severity
}

func (r ChannelRoute) matches(sev core.Severity) bool {
	for _, s := range r.Severities {
		if s == sev {
			return true
		}
	}
	return false
}

// channelsFor returns the names of every route whose severity list
// includes sev.
func channelsFor(routes []ChannelRoute, sev core.Severity) []string {
	var names []string
	for _, r := range routes {
		if r.matches(sev) {
			names = append(names, r.Name)
		}
	}
	return names
}
