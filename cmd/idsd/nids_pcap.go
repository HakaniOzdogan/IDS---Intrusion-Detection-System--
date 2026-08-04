//go:build pcap

package main

import (
	"fmt"
	"log/slog"

	"github.com/Hakan/go-ids/internal/config"
	"github.com/Hakan/go-ids/internal/core"
	"github.com/Hakan/go-ids/internal/nids"
)

// startNIDS opens sensors.nids.interface for live capture. Only compiled
// into `idsd` when built with `-tags pcap` (see internal/nids/capture_pcap.go
// for why) — the non-pcap build's startNIDS (nids_stub.go) just logs a
// warning instead.
func startNIDS(cfg *config.Config, bus *core.EventBus, logger *slog.Logger) (func(), error) {
	iface := cfg.Sensors.NIDS.Interface

	linkType, err := nids.LinkType(iface)
	if err != nil {
		return nil, fmt.Errorf("nids: determining link type for %q: %w", iface, err)
	}

	sensor := nids.NewSensorForLinkType(bus, logger, linkType)
	capture, err := nids.OpenLiveCapture(iface, cfg.Sensors.NIDS.Promiscuous, sensor)
	if err != nil {
		return nil, err
	}

	logger.Info("nids capturing", "interface", iface, "promiscuous", cfg.Sensors.NIDS.Promiscuous, "link_type", linkType)
	return func() {
		capture.Close()
		sensor.Close()
	}, nil
}
