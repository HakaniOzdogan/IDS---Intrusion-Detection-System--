package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeTempConfig(t *testing.T, content string) string {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "config.yaml")
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("write temp config: %v", err)
	}
	return path
}

const validConfig = `
log:
  level: info
sensors:
  nids:
    enabled: true
    interface: eth0
  hids:
    enabled: true
    log_paths:
      - /var/log/auth.log
modules:
  detection: true
  correlation: true
  alerting: true
  storage: true
thresholds:
  anomaly_zscore: 3.0
  port_scan_window_seconds: 10
  port_scan_distinct_ports: 15
alerting:
  channels:
    - type: console
storage:
  driver: sqlite
  path: data/ids.db
  retention_days: 30
`

func TestLoadValidConfig(t *testing.T) {
	path := writeTempConfig(t, validConfig)

	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.Log.Level != "info" {
		t.Errorf("log.level = %q, want info", cfg.Log.Level)
	}
	if !cfg.Sensors.NIDS.Enabled || cfg.Sensors.NIDS.Interface != "eth0" {
		t.Errorf("unexpected nids config: %+v", cfg.Sensors.NIDS)
	}
	if cfg.Storage.RetentionDays != 30 {
		t.Errorf("storage.retention_days = %d, want 30", cfg.Storage.RetentionDays)
	}
}

func TestLoadMissingFile(t *testing.T) {
	_, err := Load(filepath.Join(t.TempDir(), "does-not-exist.yaml"))
	if err == nil {
		t.Fatal("expected error for missing config file")
	}
}

func TestLoadAppliesDefaults(t *testing.T) {
	minimal := `
log:
  level: debug
sensors:
  nids:
    enabled: false
  hids:
    enabled: false
alerting:
  channels: []
`
	path := writeTempConfig(t, minimal)
	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.Storage.Driver != "sqlite" {
		t.Errorf("default storage.driver = %q, want sqlite", cfg.Storage.Driver)
	}
	if cfg.Thresholds.AnomalyZScore != 3.0 {
		t.Errorf("default thresholds.anomaly_zscore = %v, want 3.0", cfg.Thresholds.AnomalyZScore)
	}
}

func TestValidateInvalidLogLevel(t *testing.T) {
	cfg := &Config{Log: LogConfig{Level: "verbose"}}
	err := Validate(cfg)
	if err == nil || !strings.Contains(err.Error(), "log.level") {
		t.Fatalf("expected log.level error, got %v", err)
	}
}

func TestValidateNIDSEnabledRequiresInterface(t *testing.T) {
	cfg := &Config{
		Log:     LogConfig{Level: "info"},
		Sensors: SensorsConfig{NIDS: NIDSConfig{Enabled: true, Interface: ""}},
	}
	err := Validate(cfg)
	if err == nil || !strings.Contains(err.Error(), "sensors.nids.interface") {
		t.Fatalf("expected sensors.nids.interface error, got %v", err)
	}
}

func TestValidateWebhookRequiresURL(t *testing.T) {
	cfg := &Config{
		Log: LogConfig{Level: "info"},
		Thresholds: ThresholdsConfig{
			AnomalyZScore: 3, PortScanWindowSeconds: 10, PortScanDistinctPorts: 15,
		},
		Alerting: AlertingConfig{Channels: []ChannelConfig{{Type: "webhook", URL: ""}}},
	}
	err := Validate(cfg)
	if err == nil || !strings.Contains(err.Error(), "alerting.channels[0].url") {
		t.Fatalf("expected alerting.channels[0].url error, got %v", err)
	}
}

func TestValidateStorageDriver(t *testing.T) {
	cfg := &Config{
		Log: LogConfig{Level: "info"},
		Thresholds: ThresholdsConfig{
			AnomalyZScore: 3, PortScanWindowSeconds: 10, PortScanDistinctPorts: 15,
		},
		Modules: ModulesConfig{Storage: true},
		Storage: StorageConfig{Driver: "postgres", Path: "x", RetentionDays: 1},
	}
	err := Validate(cfg)
	if err == nil || !strings.Contains(err.Error(), "storage.driver") {
		t.Fatalf("expected storage.driver error, got %v", err)
	}
}
