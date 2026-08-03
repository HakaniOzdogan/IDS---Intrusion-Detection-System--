//go:build pcap

package nids

import (
	"testing"

	"github.com/google/gopacket/pcap"
)

// TestPcapFindAllDevs is a smoke test for the Npcap linkage itself (not
// capture logic, which is exercised via ParsePacket/Sensor tests). It skips
// rather than fails when Npcap isn't usable in the current environment
// (e.g. CI without Npcap installed) — this file only runs under `go test
// -tags pcap` in the first place.
func TestPcapFindAllDevs(t *testing.T) {
	devices, err := pcap.FindAllDevs()
	if err != nil {
		t.Skipf("pcap.FindAllDevs unavailable in this environment: %v", err)
	}
	t.Logf("found %d capturable interfaces", len(devices))
	for _, d := range devices {
		t.Logf("  - %s (%s)", d.Name, d.Description)
	}
}
