//go:build pcap

// This file is only compiled with `go build -tags pcap`. It depends on
// github.com/google/gopacket/pcap, which cgo-links against libpcap/Npcap.
// On some setups that additionally needs the Npcap SDK (pcap.h, wpcap.lib)
// on the compiler's include/lib path — see https://npcap.com/#download
// ("Npcap SDK") if the pcap-tagged build fails to compile.
//
// The rest of the nids package (parsing, metrics, the Sensor) has no such
// dependency and builds/tests everywhere; this file is intentionally
// isolated so `go build ./...` stays green regardless.
package nids

import (
	"fmt"

	"github.com/google/gopacket"
	"github.com/google/gopacket/layers"
	"github.com/google/gopacket/pcap"
)

// LiveCapture reads frames from a network interface and feeds them to a
// Sensor until the returned stop function is called or an unrecoverable
// capture error occurs.
type LiveCapture struct {
	handle *pcap.Handle
	sensor *Sensor
}

// OpenLiveCapture opens iface in promiscuous (or non-promiscuous) mode and
// starts a background goroutine submitting captured frames to sensor.
//
// sensor must have been built for this interface's link type (see
// NewSensorForLinkType and Handle.LinkType) — most physical/virtual NICs
// report Ethernet, but adapters like the Npcap loopback device report
// DLT_NULL/DLT_RAW instead. Mismatching the two silently misclassifies
// every packet rather than erroring, so callers are responsible for
// wiring them up consistently; there's no single link type OpenLiveCapture
// could assume that's correct for every interface.
func OpenLiveCapture(iface string, promiscuous bool, sensor *Sensor) (*LiveCapture, error) {
	handle, err := pcap.OpenLive(iface, 65536, promiscuous, pcap.BlockForever)
	if err != nil {
		return nil, fmt.Errorf("nids: opening interface %q: %w", iface, err)
	}

	lc := &LiveCapture{handle: handle, sensor: sensor}
	go lc.run()
	return lc, nil
}

// LinkType returns the interface's link layer type, as gopacket.LayerType.
// Pass this to NewSensorForLinkType when constructing the Sensor for iface.
//
// Observed on this project's Windows/Npcap dev environment: Handle.LinkType
// sometimes reports a DLT gopacket has no registered decoder for (surfacing
// as LayerTypeZero, i.e. "Unknown"), even for a plain Ethernet NIC. Rather
// than hand back an unusable link type, this falls back to Ethernet, which
// is what the overwhelming majority of real interfaces use — this matches
// ParsePacket's own default.
func LinkType(iface string) (gopacket.LayerType, error) {
	handle, err := pcap.OpenLive(iface, 65536, false, pcap.BlockForever)
	if err != nil {
		return 0, fmt.Errorf("nids: opening interface %q: %w", iface, err)
	}
	defer handle.Close()

	if lt := handle.LinkType().LayerType(); lt != gopacket.LayerTypeZero {
		return lt, nil
	}
	return layers.LayerTypeEthernet, nil
}

func (lc *LiveCapture) run() {
	for {
		data, ci, err := lc.handle.ReadPacketData()
		if err != nil {
			if err == pcap.NextErrorTimeoutExpired {
				continue
			}
			return // handle closed or interface gone
		}
		lc.sensor.Submit(data, ci.Timestamp)
	}
}

// Close stops capture and releases the interface handle.
func (lc *LiveCapture) Close() {
	lc.handle.Close()
}
