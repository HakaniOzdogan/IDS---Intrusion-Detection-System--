package hids

import (
	"testing"
	"time"
)

func TestParseSSHFailure(t *testing.T) {
	cases := []struct {
		line     string
		wantUser string
		wantIP   string
		wantOK   bool
	}{
		{
			line:     "Failed password for root from 203.0.113.5 port 51234 ssh2",
			wantUser: "root", wantIP: "203.0.113.5", wantOK: true,
		},
		{
			line:     "Failed password for invalid user admin from 198.51.100.9 port 22 ssh2",
			wantUser: "admin", wantIP: "198.51.100.9", wantOK: true,
		},
		{
			line:   "Accepted password for deploy from 10.0.0.5 port 22 ssh2",
			wantOK: false,
		},
	}

	for _, c := range cases {
		user, ip, ok := ParseSSHFailure(c.line)
		if ok != c.wantOK || user != c.wantUser || ip != c.wantIP {
			t.Errorf("ParseSSHFailure(%q) = (%q, %q, %v), want (%q, %q, %v)",
				c.line, user, ip, ok, c.wantUser, c.wantIP, c.wantOK)
		}
	}
}

func TestLoginFailureCounter(t *testing.T) {
	c := NewLoginFailureCounter()
	base := time.Now()

	c.Record("10.0.0.1", base)
	c.Record("10.0.0.1", base.Add(1*time.Second))
	c.Record("10.0.0.1", base.Add(2*time.Second))
	c.Record("10.0.0.2", base)

	if got := c.CountSince("10.0.0.1", base); got != 3 {
		t.Errorf("CountSince(10.0.0.1) = %d, want 3", got)
	}
	if got := c.CountSince("10.0.0.2", base); got != 1 {
		t.Errorf("CountSince(10.0.0.2) = %d, want 1", got)
	}

	// Entries older than `since` must be pruned, not just excluded from the count.
	if got := c.CountSince("10.0.0.1", base.Add(90*time.Second)); got != 0 {
		t.Errorf("CountSince after window expiry = %d, want 0", got)
	}
	if got := c.CountSince("10.0.0.1", base); got != 0 {
		t.Errorf("expected earlier entries to have been pruned, still got %d", got)
	}
}

func TestParseSyslog(t *testing.T) {
	line := "<38>Jan 15 10:23:45 myhost sshd[1234]: Failed password for root from 1.2.3.4 port 22 ssh2"
	msg := ParseSyslog(line)

	if msg.Priority != 38 {
		t.Errorf("Priority = %d, want 38", msg.Priority)
	}
	if msg.Host != "myhost" {
		t.Errorf("Host = %q, want myhost", msg.Host)
	}
	if msg.Tag != "sshd" {
		t.Errorf("Tag = %q, want sshd", msg.Tag)
	}
	if msg.Message != "Failed password for root from 1.2.3.4 port 22 ssh2" {
		t.Errorf("Message = %q", msg.Message)
	}
}

func TestParseSyslogFallsBackOnUnrecognizedFormat(t *testing.T) {
	line := "not a syslog line at all"
	msg := ParseSyslog(line)
	if msg.Priority != -1 || msg.Message != line {
		t.Errorf("unexpected fallback parse: %+v", msg)
	}
}
