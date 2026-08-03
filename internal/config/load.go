package config

import (
	"fmt"
	"strings"

	"github.com/spf13/viper"
)

// Defaults applied before the file and environment are read.
func setDefaults(v *viper.Viper) {
	v.SetDefault("log.level", "info")
	v.SetDefault("modules.detection", true)
	v.SetDefault("modules.correlation", true)
	v.SetDefault("modules.alerting", true)
	v.SetDefault("modules.storage", true)
	v.SetDefault("thresholds.anomaly_zscore", 3.0)
	v.SetDefault("thresholds.port_scan_window_seconds", 10)
	v.SetDefault("thresholds.port_scan_distinct_ports", 15)
	v.SetDefault("storage.driver", "sqlite")
	v.SetDefault("storage.path", "data/ids.db")
	v.SetDefault("storage.retention_days", 30)
}

// Load reads the config file at path, applies IDS_-prefixed environment
// variable overrides (e.g. IDS_LOG_LEVEL overrides log.level), and validates
// the result.
func Load(path string) (*Config, error) {
	v := viper.New()
	setDefaults(v)

	v.SetConfigFile(path)
	v.SetEnvPrefix("IDS")
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	v.AutomaticEnv()

	if err := v.ReadInConfig(); err != nil {
		return nil, fmt.Errorf("reading config file %q: %w", path, err)
	}

	var cfg Config
	if err := v.Unmarshal(&cfg); err != nil {
		return nil, fmt.Errorf("parsing config: %w", err)
	}

	if err := Validate(&cfg); err != nil {
		return nil, err
	}

	return &cfg, nil
}
