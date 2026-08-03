package config

import (
	"errors"
	"fmt"
)

var validLogLevels = map[string]bool{"debug": true, "info": true, "warn": true, "error": true}
var validChannelTypes = map[string]bool{"console": true, "webhook": true, "sse": true, "email": true}
var validStorageDrivers = map[string]bool{"sqlite": true, "bolt": true}

// Validate checks a Config for missing required fields and invalid values.
// It returns a single error joining every problem found, each naming the
// offending field and the expected value.
func Validate(cfg *Config) error {
	var errs []error

	if !validLogLevels[cfg.Log.Level] {
		errs = append(errs, fmt.Errorf("log.level: invalid value %q, expected one of debug|info|warn|error", cfg.Log.Level))
	}

	if cfg.Sensors.NIDS.Enabled && cfg.Sensors.NIDS.Interface == "" {
		errs = append(errs, errors.New("sensors.nids.interface: required string when sensors.nids.enabled is true"))
	}

	if cfg.Sensors.HIDS.Enabled && len(cfg.Sensors.HIDS.WatchPaths) == 0 && len(cfg.Sensors.HIDS.LogPaths) == 0 {
		errs = append(errs, errors.New("sensors.hids: at least one of watch_paths or log_paths is required when sensors.hids.enabled is true"))
	}

	if cfg.Thresholds.AnomalyZScore <= 0 {
		errs = append(errs, fmt.Errorf("thresholds.anomaly_zscore: expected value > 0, got %v", cfg.Thresholds.AnomalyZScore))
	}
	if cfg.Thresholds.PortScanWindowSeconds <= 0 {
		errs = append(errs, fmt.Errorf("thresholds.port_scan_window_seconds: expected value > 0, got %v", cfg.Thresholds.PortScanWindowSeconds))
	}
	if cfg.Thresholds.PortScanDistinctPorts <= 0 {
		errs = append(errs, fmt.Errorf("thresholds.port_scan_distinct_ports: expected value > 0, got %v", cfg.Thresholds.PortScanDistinctPorts))
	}

	for i, ch := range cfg.Alerting.Channels {
		if !validChannelTypes[ch.Type] {
			errs = append(errs, fmt.Errorf("alerting.channels[%d].type: invalid value %q, expected one of console|webhook|sse|email", i, ch.Type))
			continue
		}
		if ch.Type == "webhook" && ch.URL == "" {
			errs = append(errs, fmt.Errorf("alerting.channels[%d].url: required string when type is webhook", i))
		}
	}

	if cfg.Modules.Storage {
		if !validStorageDrivers[cfg.Storage.Driver] {
			errs = append(errs, fmt.Errorf("storage.driver: invalid value %q, expected one of sqlite|bolt", cfg.Storage.Driver))
		}
		if cfg.Storage.Path == "" {
			errs = append(errs, errors.New("storage.path: required string when modules.storage is true"))
		}
		if cfg.Storage.RetentionDays <= 0 {
			errs = append(errs, fmt.Errorf("storage.retention_days: expected value > 0, got %v", cfg.Storage.RetentionDays))
		}
	}

	return errors.Join(errs...)
}
