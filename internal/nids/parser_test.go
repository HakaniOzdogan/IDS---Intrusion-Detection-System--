package nids

import (
	"net"
	"testing"
	"time"

	"github.com/google/gopacket"
	"github.com/google/gopacket/layers"
)

func buildTCPPacket(t *testing.T, srcIP, dstIP string, srcPort, dstPort layers.TCPPort, payload []byte) []byte {
	t.Helper()

	eth := &layers.Ethernet{
		SrcMAC:       net.HardwareAddr{0x00, 0x01, 0x02, 0x03, 0x04, 0x05},
		DstMAC:       net.HardwareAddr{0x00, 0x0a, 0x0b, 0x0c, 0x0d, 0x0e},
		EthernetType: layers.EthernetTypeIPv4,
	}
	ip := &layers.IPv4{
		Version:  4,
		TTL:      64,
		SrcIP:    net.ParseIP(srcIP).To4(),
		DstIP:    net.ParseIP(dstIP).To4(),
		Protocol: layers.IPProtocolTCP,
	}
	tcp := &layers.TCP{
		SrcPort: srcPort,
		DstPort: dstPort,
		SYN:     true,
	}
	if err := tcp.SetNetworkLayerForChecksum(ip); err != nil {
		t.Fatalf("SetNetworkLayerForChecksum: %v", err)
	}

	buf := gopacket.NewSerializeBuffer()
	opts := gopacket.SerializeOptions{ComputeChecksums: true, FixLengths: true}
	layersToSerialize := []gopacket.SerializableLayer{eth, ip, tcp}
	if len(payload) > 0 {
		layersToSerialize = append(layersToSerialize, gopacket.Payload(payload))
	}
	if err := gopacket.SerializeLayers(buf, opts, layersToSerialize...); err != nil {
		t.Fatalf("SerializeLayers: %v", err)
	}
	return buf.Bytes()
}

func buildUDPDNSPacket(t *testing.T, srcIP, dstIP string) []byte {
	t.Helper()

	eth := &layers.Ethernet{
		SrcMAC:       net.HardwareAddr{0x00, 0x01, 0x02, 0x03, 0x04, 0x05},
		DstMAC:       net.HardwareAddr{0x00, 0x0a, 0x0b, 0x0c, 0x0d, 0x0e},
		EthernetType: layers.EthernetTypeIPv4,
	}
	ip := &layers.IPv4{
		Version:  4,
		TTL:      64,
		SrcIP:    net.ParseIP(srcIP).To4(),
		DstIP:    net.ParseIP(dstIP).To4(),
		Protocol: layers.IPProtocolUDP,
	}
	udp := &layers.UDP{SrcPort: 51234, DstPort: 53}
	dns := &layers.DNS{
		ID: 1, QR: false, OpCode: layers.DNSOpCodeQuery,
		Questions: []layers.DNSQuestion{
			{Name: []byte("example.com"), Type: layers.DNSTypeA, Class: layers.DNSClassIN},
		},
	}
	if err := udp.SetNetworkLayerForChecksum(ip); err != nil {
		t.Fatalf("SetNetworkLayerForChecksum: %v", err)
	}

	buf := gopacket.NewSerializeBuffer()
	opts := gopacket.SerializeOptions{ComputeChecksums: true, FixLengths: true}
	if err := gopacket.SerializeLayers(buf, opts, eth, ip, udp, dns); err != nil {
		t.Fatalf("SerializeLayers: %v", err)
	}
	return buf.Bytes()
}

func TestParsePacketTCP(t *testing.T) {
	data := buildTCPPacket(t, "10.0.0.1", "10.0.0.2", 51234, 22, nil)

	ev, err := ParsePacket(data, time.Now())
	if err != nil {
		t.Fatalf("ParsePacket: %v", err)
	}
	if ev.Type != "tcp" {
		t.Errorf("Type = %q, want tcp", ev.Type)
	}
	if ev.SourceIP != "10.0.0.1" || ev.DestIP != "10.0.0.2" {
		t.Errorf("unexpected IPs: src=%s dst=%s", ev.SourceIP, ev.DestIP)
	}
	if ev.Metadata["dst_port"] != 22 {
		t.Errorf("dst_port = %v, want 22", ev.Metadata["dst_port"])
	}
}

func TestParsePacketHTTPRequest(t *testing.T) {
	payload := []byte("GET /index.html HTTP/1.1\r\nHost: example.com\r\n\r\n")
	data := buildTCPPacket(t, "10.0.0.1", "10.0.0.2", 51234, 80, payload)

	ev, err := ParsePacket(data, time.Now())
	if err != nil {
		t.Fatalf("ParsePacket: %v", err)
	}
	if ev.Type != "http_request" {
		t.Errorf("Type = %q, want http_request", ev.Type)
	}
	if ev.Metadata["http_method"] != "GET" {
		t.Errorf("http_method = %v, want GET", ev.Metadata["http_method"])
	}
}

func TestParsePacketDNSQuery(t *testing.T) {
	data := buildUDPDNSPacket(t, "10.0.0.1", "8.8.8.8")

	ev, err := ParsePacket(data, time.Now())
	if err != nil {
		t.Fatalf("ParsePacket: %v", err)
	}
	if ev.Type != "dns_query" {
		t.Errorf("Type = %q, want dns_query", ev.Type)
	}
	if ev.Metadata["dns_query_name"] != "example.com" {
		t.Errorf("dns_query_name = %v, want example.com", ev.Metadata["dns_query_name"])
	}
}

func TestParsePacketMalformedDoesNotPanic(t *testing.T) {
	cases := [][]byte{
		nil,
		{},
		{0x00},
		{0xFF, 0xFF, 0xFF},
		make([]byte, 14), // ethernet header claiming a type with no payload
	}

	for i, data := range cases {
		_, err := ParsePacket(data, time.Now())
		if err == nil {
			t.Logf("case %d: no error for %v (acceptable if gopacket decoded it as a valid minimal frame)", i, data)
		}
		// The real assertion is implicit: reaching this line means ParsePacket
		// did not panic.
	}
}

func TestParsePacketNonIPDoesNotError(t *testing.T) {
	eth := &layers.Ethernet{
		SrcMAC:       net.HardwareAddr{0x00, 0x01, 0x02, 0x03, 0x04, 0x05},
		DstMAC:       net.HardwareAddr{0xff, 0xff, 0xff, 0xff, 0xff, 0xff},
		EthernetType: layers.EthernetTypeARP,
	}
	arp := &layers.ARP{
		AddrType:          layers.LinkTypeEthernet,
		Protocol:          layers.EthernetTypeIPv4,
		HwAddressSize:     6,
		ProtAddressSize:   4,
		Operation:         layers.ARPRequest,
		SourceHwAddress:   []byte{0x00, 0x01, 0x02, 0x03, 0x04, 0x05},
		SourceProtAddress: []byte{10, 0, 0, 1},
		DstHwAddress:      []byte{0x00, 0x00, 0x00, 0x00, 0x00, 0x00},
		DstProtAddress:    []byte{10, 0, 0, 2},
	}

	buf := gopacket.NewSerializeBuffer()
	opts := gopacket.SerializeOptions{FixLengths: true}
	if err := gopacket.SerializeLayers(buf, opts, eth, arp); err != nil {
		t.Fatalf("SerializeLayers: %v", err)
	}

	ev, err := ParsePacket(buf.Bytes(), time.Now())
	if err != nil {
		t.Fatalf("ParsePacket: %v", err)
	}
	if ev.Type != "non_ip" {
		t.Errorf("Type = %q, want non_ip", ev.Type)
	}
}
