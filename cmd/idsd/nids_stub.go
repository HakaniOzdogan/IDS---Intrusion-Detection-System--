//go:build !pcap

package main

import (
	"log/slog"

	"github.com/Hakan/go-ids/internal/config"
	"github.com/Hakan/go-ids/internal/core"
)

// startNIDS is the default (non-pcap) build's stand-in: live packet
// capture needs github.com/google/gopacket/pcap, which cgo-links against
// libpcap/Npcap (see internal/nids/capture_pcap.go) — not something the
// default `go build ./...` pulls in, so idsd built normally just logs that
// NIDS is configured but not running rather than failing to build/start.
// Build with `-tags pcap` (see nids_pcap.go) to get the real thing.
func startNIDS(cfg *config.Config, bus *core.EventBus, logger *slog.Logger) (func(), error) {
	logger.Warn("nids live capture not started: idsd was built without -tags pcap (see cmd/idsd/nids_pcap.go)")
	return nil, nil
}
