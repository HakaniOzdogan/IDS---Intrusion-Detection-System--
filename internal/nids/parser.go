// Package nids captures and parses network traffic into core.Event values.
//
// Parsing (this file) works on raw packet bytes and has no dependency on
// libpcap, so it builds and tests everywhere. Live interface capture (which
// does need libpcap/Npcap) lives in capture_pcap.go behind the "pcap" build
// tag — see that file's doc comment.
package nids

import (
	"bytes"
	"errors"
	"fmt"
	"strings"
	"sync/atomic"
	"time"

	"github.com/google/gopacket"
	"github.com/google/gopacket/layers"

	"github.com/Hakan/go-ids/internal/core"
)

// ErrMalformedPacket is returned by ParsePacket when gopacket could not
// fully decode the given bytes. Callers should count and skip these rather
// than treat them as fatal — a single bad packet must never take the
// service down.
var ErrMalformedPacket = errors.New("nids: malformed packet")

// MaxMetadataPayloadBytes caps how much of an application-layer payload is
// copied into Event.Metadata, to avoid unbounded memory use on large
// packets.
const MaxMetadataPayloadBytes = 256

var eventSeq atomic.Uint64

func nextEventID() string {
	return fmt.Sprintf("nids-%d-%d", time.Now().UnixNano(), eventSeq.Add(1))
}

// ParsePacket decodes raw bytes captured at ts into a core.Event, assuming
// an Ethernet link layer. Use ParsePacketWithLinkType for interfaces that
// capture a different link type (e.g. the loopback adapter, which reports
// DLT_NULL/DLT_RAW rather than Ethernet — feeding those bytes through the
// Ethernet decoder silently misclassifies every packet as non-IP instead of
// erroring, since the first 14 bytes just get read as a bogus Ethernet
// header).
func ParsePacket(data []byte, ts time.Time) (core.Event, error) {
	return ParsePacketWithLinkType(data, ts, layers.LayerTypeEthernet)
}

// ParsePacketWithLinkType decodes raw bytes captured at ts into a
// core.Event, starting decoding at linkType (typically a capture handle's
// own LinkType()). It never panics: any decode failure (truncated/malformed
// input) is converted into ErrMalformedPacket.
func ParsePacketWithLinkType(data []byte, ts time.Time, linkType gopacket.LayerType) (ev core.Event, err error) {
	defer func() {
		if r := recover(); r != nil {
			ev = core.Event{}
			err = fmt.Errorf("%w: %v", ErrMalformedPacket, r)
		}
	}()

	packet := gopacket.NewPacket(data, linkType, gopacket.Default)
	if errLayer := packet.ErrorLayer(); errLayer != nil {
		return core.Event{}, fmt.Errorf("%w: %v", ErrMalformedPacket, errLayer.Error())
	}

	event := core.Event{
		ID:        nextEventID(),
		Timestamp: ts,
		Source:    core.SourceNIDS,
		Severity:  core.SeverityLow,
		Metadata:  map[string]any{},
	}

	switch net := packet.NetworkLayer().(type) {
	case *layers.IPv4:
		event.SourceIP = net.SrcIP.String()
		event.DestIP = net.DstIP.String()
		event.Metadata["ip_version"] = 4
	case *layers.IPv6:
		event.SourceIP = net.SrcIP.String()
		event.DestIP = net.DstIP.String()
		event.Metadata["ip_version"] = 6
	default:
		// No IP layer (e.g. ARP) — still a valid, non-malformed packet.
		event.Type = "non_ip"
		return event, nil
	}

	switch t := packet.TransportLayer().(type) {
	case *layers.TCP:
		event.Type = "tcp"
		event.Metadata["src_port"] = int(t.SrcPort)
		event.Metadata["dst_port"] = int(t.DstPort)
		event.Metadata["syn"] = t.SYN
		event.Metadata["ack"] = t.ACK
		annotateApplicationLayer(&event, packet, uint16(t.DstPort))
	case *layers.UDP:
		event.Type = "udp"
		event.Metadata["src_port"] = int(t.SrcPort)
		event.Metadata["dst_port"] = int(t.DstPort)
		annotateApplicationLayer(&event, packet, uint16(t.DstPort))
	default:
		if icmp, ok := packet.Layer(layers.LayerTypeICMPv4).(*layers.ICMPv4); ok {
			event.Type = "icmp"
			event.Metadata["icmp_type"] = int(icmp.TypeCode.Type())
		} else {
			event.Type = "ip"
		}
	}

	return event, nil
}

// annotateApplicationLayer adds a best-effort application-layer
// classification on top of the transport-layer event. This is intentionally
// shallow (method/query-name level, not full protocol parsing) — deeper
// inspection belongs to the detection engine (Faz 5).
func annotateApplicationLayer(event *core.Event, packet gopacket.Packet, dstPort uint16) {
	if dstPort == 53 {
		event.Type = "dns_query"
		if dns, ok := packet.Layer(layers.LayerTypeDNS).(*layers.DNS); ok && len(dns.Questions) > 0 {
			event.Metadata["dns_query_name"] = string(dns.Questions[0].Name)
		}
		return
	}

	app := packet.ApplicationLayer()
	if app == nil {
		return
	}
	payload := app.Payload()
	if len(payload) == 0 {
		return
	}

	if method, ok := httpMethod(payload); ok {
		event.Type = "http_request"
		event.Metadata["http_method"] = method
	}

	if len(payload) > MaxMetadataPayloadBytes {
		payload = payload[:MaxMetadataPayloadBytes]
	}
	event.Metadata["payload_preview"] = string(payload)
}

var httpMethods = []string{"GET ", "POST ", "PUT ", "DELETE ", "HEAD ", "OPTIONS ", "PATCH "}

func httpMethod(payload []byte) (string, bool) {
	for _, m := range httpMethods {
		if bytes.HasPrefix(payload, []byte(m)) {
			return strings.TrimSpace(m), true
		}
	}
	return "", false
}
