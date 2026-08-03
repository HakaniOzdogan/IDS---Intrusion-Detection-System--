package nids

import (
	"log/slog"
	"time"

	"github.com/google/gopacket"
	"github.com/google/gopacket/layers"

	"github.com/Hakan/go-ids/internal/core"
)

// rawPacket is one captured frame plus its capture timestamp, moving through
// the producer/consumer channel between capture and parsing.
type rawPacket struct {
	data []byte
	ts   time.Time
}

// Sensor turns raw captured frames into core.Events, publishing them on an
// EventBus. It decouples the capture source (a live interface, a pcap file,
// a test) from parsing via a buffered channel: a slow consumer never blocks
// the packet source, it just causes packets to queue up to Backlog capacity
// before being dropped.
type Sensor struct {
	bus      *core.EventBus
	metrics  *Metrics
	logger   *slog.Logger
	linkType gopacket.LayerType

	in   chan rawPacket
	done chan struct{}
}

// DefaultBacklog is the producer/consumer channel size used by NewSensor.
const DefaultBacklog = 1024

// NewSensor builds a Sensor that publishes parsed Events to bus, assuming
// an Ethernet link layer. Use NewSensorForLinkType for interfaces that
// capture a different link type (see ParsePacketWithLinkType).
func NewSensor(bus *core.EventBus, logger *slog.Logger) *Sensor {
	return NewSensorForLinkType(bus, logger, layers.LayerTypeEthernet)
}

// NewSensorForLinkType is like NewSensor but decodes packets starting at
// linkType instead of assuming Ethernet.
func NewSensorForLinkType(bus *core.EventBus, logger *slog.Logger, linkType gopacket.LayerType) *Sensor {
	s := &Sensor{
		bus:      bus,
		metrics:  NewMetrics(),
		logger:   logger,
		linkType: linkType,
		in:       make(chan rawPacket, DefaultBacklog),
		done:     make(chan struct{}),
	}
	go s.run()
	return s
}

// Metrics exposes the sensor's packet/port counters.
func (s *Sensor) Metrics() *Metrics {
	return s.metrics
}

// Submit hands a captured frame to the sensor for parsing. It never blocks
// the caller (a capture loop reading off the wire): if the internal backlog
// is full, the packet is dropped and counted, matching the requirement that
// a slow downstream must never stall packet capture.
func (s *Sensor) Submit(data []byte, ts time.Time) {
	cp := make([]byte, len(data))
	copy(cp, data)
	select {
	case s.in <- rawPacket{data: cp, ts: ts}:
	default:
		s.metrics.RecordMalformed() // reuse as a generic "packet lost" counter
		if s.logger != nil {
			s.logger.Warn("nids: backlog full, dropping packet")
		}
	}
}

// Close stops the sensor's processing goroutine.
func (s *Sensor) Close() {
	close(s.done)
}

func (s *Sensor) run() {
	for {
		select {
		case <-s.done:
			return
		case pkt := <-s.in:
			s.process(pkt)
		}
	}
}

func (s *Sensor) process(pkt rawPacket) {
	event, err := ParsePacketWithLinkType(pkt.data, pkt.ts, s.linkType)
	if err != nil {
		s.metrics.RecordMalformed()
		if s.logger != nil {
			s.logger.Debug("nids: dropping malformed packet", "error", err)
		}
		return
	}

	s.metrics.RecordPacket(event.SourceIP)
	if port, ok := event.Metadata["dst_port"].(int); ok {
		s.metrics.RecordPort(uint16(port))
	}

	if s.bus != nil {
		s.bus.Publish(event)
	}
}
