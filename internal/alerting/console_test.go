package alerting

import (
	"bytes"
	"strings"
	"testing"
	"time"

	"github.com/Hakan/go-ids/internal/core"
)

func TestConsoleNotifierWritesAlertLine(t *testing.T) {
	var buf bytes.Buffer
	n := NewConsoleNotifier(&buf)

	a := core.Alert{
		Title: "Port scan detected", Severity: core.SeverityHigh, Score: 75,
		SourceIP: "10.0.0.1", RuleID: "sig-002", Timestamp: time.Now(),
	}
	if err := n.Notify(a); err != nil {
		t.Fatalf("Notify: %v", err)
	}

	out := buf.String()
	for _, want := range []string{"Port scan detected", "high", "10.0.0.1", "sig-002"} {
		if !strings.Contains(out, want) {
			t.Errorf("output %q missing %q", out, want)
		}
	}
}
