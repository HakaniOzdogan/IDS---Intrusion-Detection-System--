package hids

import (
	"regexp"
	"sync"
	"time"
)

// sshFailedRe matches OpenSSH's "Failed password" auth log line, both for
// valid and invalid usernames.
var sshFailedRe = regexp.MustCompile(
	`Failed password for (?:invalid user )?(\S+) from (\S+) port \d+`,
)

// ParseSSHFailure checks whether message is an sshd failed-password line
// and, if so, extracts the attempted username and source IP.
func ParseSSHFailure(message string) (user, ip string, ok bool) {
	m := sshFailedRe.FindStringSubmatch(message)
	if m == nil {
		return "", "", false
	}
	return m[1], m[2], true
}

// LoginFailureCounter tracks failed login timestamps per source IP so a
// caller can ask "how many failures from this IP in the last N seconds",
// the raw signal the detection engine's brute-force rule (Faz 5) will
// threshold on. It only counts; it never itself decides "this is an
// attack" — that's a detection-engine decision, not a data-collection one.
type LoginFailureCounter struct {
	mu   sync.Mutex
	byIP map[string][]time.Time
}

// NewLoginFailureCounter returns an empty counter.
func NewLoginFailureCounter() *LoginFailureCounter {
	return &LoginFailureCounter{byIP: make(map[string][]time.Time)}
}

// Record notes a failed login attempt from ip at ts.
func (c *LoginFailureCounter) Record(ip string, ts time.Time) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.byIP[ip] = append(c.byIP[ip], ts)
}

// CountSince returns how many failures were recorded for ip at or after
// since, pruning older entries for ip as a side effect so the counter
// doesn't grow unbounded over a long-running process.
func (c *LoginFailureCounter) CountSince(ip string, since time.Time) int {
	c.mu.Lock()
	defer c.mu.Unlock()

	kept := c.byIP[ip][:0]
	for _, ts := range c.byIP[ip] {
		if !ts.Before(since) {
			kept = append(kept, ts)
		}
	}
	c.byIP[ip] = kept
	return len(kept)
}
