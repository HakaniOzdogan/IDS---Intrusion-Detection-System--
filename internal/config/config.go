// Package config loads and validates the IDS's YAML configuration.
package config

// Config is the root configuration for idsd.
type Config struct {
	Log        LogConfig        `mapstructure:"log"`
	Sensors    SensorsConfig    `mapstructure:"sensors"`
	Modules    ModulesConfig    `mapstructure:"modules"`
	Thresholds ThresholdsConfig `mapstructure:"thresholds"`
	Alerting   AlertingConfig   `mapstructure:"alerting"`
	Storage    StorageConfig    `mapstructure:"storage"`
}

// LogConfig controls the structured logger.
type LogConfig struct {
	Level string `mapstructure:"level"` // debug|info|warn|error
}

// SensorsConfig groups per-sensor settings.
type SensorsConfig struct {
	NIDS NIDSConfig `mapstructure:"nids"`
	HIDS HIDSConfig `mapstructure:"hids"`
}

// NIDSConfig configures the network sensor.
type NIDSConfig struct {
	Enabled     bool   `mapstructure:"enabled"`
	Interface   string `mapstructure:"interface"`
	Promiscuous bool   `mapstructure:"promiscuous"`
}

// HIDSConfig configures the host sensor.
type HIDSConfig struct {
	Enabled    bool     `mapstructure:"enabled"`
	WatchPaths []string `mapstructure:"watch_paths"`
	LogPaths   []string `mapstructure:"log_paths"`
}

// ModulesConfig toggles optional pipeline stages.
type ModulesConfig struct {
	Detection   bool `mapstructure:"detection"`
	Correlation bool `mapstructure:"correlation"`
	Alerting    bool `mapstructure:"alerting"`
	Storage     bool `mapstructure:"storage"`
}

// ThresholdsConfig holds tunable detection parameters.
type ThresholdsConfig struct {
	AnomalyZScore         float64 `mapstructure:"anomaly_zscore"`
	PortScanWindowSeconds int     `mapstructure:"port_scan_window_seconds"`
	PortScanDistinctPorts int     `mapstructure:"port_scan_distinct_ports"`
}

// AlertingConfig lists the notification channels alerts are routed to.
type AlertingConfig struct {
	Channels []ChannelConfig `mapstructure:"channels"`
}

// ChannelConfig describes a single notification channel.
type ChannelConfig struct {
	Type string `mapstructure:"type"` // console|webhook|sse|email
	URL  string `mapstructure:"url"`  // webhook target, if type == webhook
}

// StorageConfig configures the persistence layer.
type StorageConfig struct {
	Driver        string `mapstructure:"driver"` // sqlite|bolt
	Path          string `mapstructure:"path"`
	RetentionDays int    `mapstructure:"retention_days"`
}
