package hids

import (
	"regexp"
	"strconv"
)

// SyslogMessage is a best-effort decomposition of an RFC 3164/5424-ish
// syslog line.
type SyslogMessage struct {
	Priority int    // -1 if the line had no <PRI> prefix
	Host     string // empty if not present
	Tag      string // empty if not present
	Message  string // the line, or just the free-text part if a prefix was recognized
}

// rfc3164Re matches "<PRI>Mon _2 15:04:05 host tag[pid]: message" and the
// common variant without a PID. Fields we don't need for detection (the
// timestamp) are intentionally not captured — HIDS already has an accurate
// timestamp from the moment it read the line.
var rfc3164Re = regexp.MustCompile(
	`^(?:<(\d+)>)?\w{3}\s+\d{1,2}\s+\d{2}:\d{2}:\d{2}\s+(\S+)\s+([\w./-]+?)(?:\[\d+\])?:\s?(.*)$`,
)

// ParseSyslog decodes line on a best-effort basis. Lines that don't match
// the expected shape are never treated as errors — HIDS must keep working
// on logs it doesn't fully understand, it just falls back to reporting the
// raw line as the message.
func ParseSyslog(line string) SyslogMessage {
	m := rfc3164Re.FindStringSubmatch(line)
	if m == nil {
		return SyslogMessage{Priority: -1, Message: line}
	}

	priority := -1
	if m[1] != "" {
		if p, err := strconv.Atoi(m[1]); err == nil {
			priority = p
		}
	}

	return SyslogMessage{
		Priority: priority,
		Host:     m[2],
		Tag:      m[3],
		Message:  m[4],
	}
}
