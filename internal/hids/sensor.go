package hids

import (
	"fmt"
	"log/slog"
	"sync/atomic"
	"time"

	"github.com/Hakan/go-ids/internal/core"
)

var eventSeq atomic.Uint64

func nextEventID() string {
	return fmt.Sprintf("hids-%d-%d", time.Now().UnixNano(), eventSeq.Add(1))
}

// BruteForceWindow is how far back LoginFailureCounter.CountSince looks
// when the Sensor annotates an ssh_login_fail event with a running count —
// a convenience for the detection engine (Faz 5), which still owns the
// actual thresholding decision.
const BruteForceWindow = 60 * time.Second

// Sensor turns tailed log lines and FIM drift into core.Events and
// publishes them on an EventBus, mirroring internal/nids.Sensor's role for
// network data.
type Sensor struct {
	bus           *core.EventBus
	logger        *slog.Logger
	loginFailures *LoginFailureCounter

	// HostIP identifies the machine this Sensor watches, for events that
	// have no remote address of their own (currently: fim_change — a file
	// change has no "source IP", but tagging it with the host's own
	// address lets the correlation engine (which groups by SourceIP)
	// still relate it to network/auth events observed on the same host.
	// Optional; leave empty to omit SourceIP on FIM events entirely.
	HostIP string

	tailers []*Tailer
	fim     *FIMWatcher
}

// NewSensor builds a Sensor that publishes to bus.
func NewSensor(bus *core.EventBus, logger *slog.Logger) *Sensor {
	return &Sensor{
		bus:           bus,
		logger:        logger,
		loginFailures: NewLoginFailureCounter(),
	}
}

// WatchLogFile starts tailing path, converting each new line into a
// core.Event (ssh_login_fail when it matches a failed-password pattern,
// log_line otherwise).
func (s *Sensor) WatchLogFile(path string) error {
	t, err := NewTailer(path, s.handleLogLine, s.logger)
	if err != nil {
		return fmt.Errorf("hids: watching log file %q: %w", path, err)
	}
	s.tailers = append(s.tailers, t)
	return nil
}

// WatchFileIntegrity establishes a FIM baseline over paths and starts
// watching them for drift, publishing fim_change Events.
func (s *Sensor) WatchFileIntegrity(paths []string) error {
	fim, err := NewFIMWatcher(paths, s.handleFIMChange, s.logger)
	if err != nil {
		return fmt.Errorf("hids: watching file integrity: %w", err)
	}
	s.fim = fim
	return nil
}

// Close stops all tailers and the FIM watcher.
func (s *Sensor) Close() {
	for _, t := range s.tailers {
		t.Close()
	}
	if s.fim != nil {
		s.fim.Close()
	}
}

func (s *Sensor) handleLogLine(path, line string) {
	ts := time.Now()
	msg := ParseSyslog(line)

	event := core.Event{
		ID:        nextEventID(),
		Timestamp: ts,
		Source:    core.SourceHIDS,
		Type:      "log_line",
		Severity:  core.SeverityLow,
		Metadata: map[string]any{
			"path":    path,
			"message": msg.Message,
		},
	}
	if msg.Host != "" {
		event.Metadata["host"] = msg.Host
	}
	if msg.Tag != "" {
		event.Metadata["tag"] = msg.Tag
	}

	if user, ip, ok := ParseSSHFailure(msg.Message); ok {
		s.loginFailures.Record(ip, ts)
		event.Type = "ssh_login_fail"
		event.Severity = core.SeverityMedium
		event.SourceIP = ip
		event.Metadata["user"] = user
		event.Metadata["recent_failures"] = s.loginFailures.CountSince(ip, ts.Add(-BruteForceWindow))
	}

	s.publish(event)
}

func (s *Sensor) handleFIMChange(path, changeType string, old, current FileState) {
	severity := core.SeverityHigh
	if changeType == FIMPermissionModified || changeType == FIMOwnershipModified {
		severity = core.SeverityMedium
	}

	s.publish(core.Event{
		ID:        nextEventID(),
		Timestamp: time.Now(),
		Source:    core.SourceHIDS,
		Type:      "fim_change",
		Severity:  severity,
		SourceIP:  s.HostIP,
		Metadata: map[string]any{
			"path":        path,
			"change_type": changeType,
			"old_hash":    old.Hash,
			"new_hash":    current.Hash,
		},
	})
}

func (s *Sensor) publish(e core.Event) {
	if s.bus != nil {
		s.bus.Publish(e)
	}
}
