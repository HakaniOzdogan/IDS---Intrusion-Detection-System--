package nids

import "sync"

// Metrics accumulates lightweight per-IP and per-port counters that the
// anomaly detector (Faz 5) will build baselines from, plus a drop counter
// for observability. All methods are safe for concurrent use.
type Metrics struct {
	mu             sync.Mutex
	packetsByIP    map[string]uint64
	connsByPort    map[uint16]uint64
	malformedCount uint64
}

// NewMetrics returns an empty Metrics.
func NewMetrics() *Metrics {
	return &Metrics{
		packetsByIP: make(map[string]uint64),
		connsByPort: make(map[uint16]uint64),
	}
}

// RecordPacket increments the packet counter for srcIP. Call once per
// successfully parsed packet.
func (m *Metrics) RecordPacket(srcIP string) {
	if srcIP == "" {
		return
	}
	m.mu.Lock()
	m.packetsByIP[srcIP]++
	m.mu.Unlock()
}

// RecordPort increments the connection counter for a destination port.
// Call once per TCP/UDP packet.
func (m *Metrics) RecordPort(port uint16) {
	m.mu.Lock()
	m.connsByPort[port]++
	m.mu.Unlock()
}

// RecordMalformed increments the malformed-packet counter.
func (m *Metrics) RecordMalformed() {
	m.mu.Lock()
	m.malformedCount++
	m.mu.Unlock()
}

// PacketsByIP returns a snapshot of the per-source-IP packet counters.
func (m *Metrics) PacketsByIP() map[string]uint64 {
	m.mu.Lock()
	defer m.mu.Unlock()
	return copyUint64Map(m.packetsByIP)
}

// ConnsByPort returns a snapshot of the per-destination-port counters.
func (m *Metrics) ConnsByPort() map[uint16]uint64 {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make(map[uint16]uint64, len(m.connsByPort))
	for k, v := range m.connsByPort {
		out[k] = v
	}
	return out
}

// MalformedCount returns how many packets failed to parse.
func (m *Metrics) MalformedCount() uint64 {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.malformedCount
}

func copyUint64Map(in map[string]uint64) map[string]uint64 {
	out := make(map[string]uint64, len(in))
	for k, v := range in {
		out[k] = v
	}
	return out
}
