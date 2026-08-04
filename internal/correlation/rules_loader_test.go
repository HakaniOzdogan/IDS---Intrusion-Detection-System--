package correlation

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func writeRulesFile(t *testing.T, yaml string) string {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "correlation.yaml")
	if err := os.WriteFile(path, []byte(yaml), 0o644); err != nil {
		t.Fatalf("write rules file: %v", err)
	}
	return path
}

const validCorrelationRules = `
chains:
  - id: chain-attack-sequence
    name: "Port scan -> SSH fail -> FIM"
    categories: [port_scan, ssh_login_fail, fim_change]
    window_seconds: 300
  - id: chain-ssh-bruteforce
    name: "Repeated SSH failures"
    categories: [ssh_login_fail, ssh_login_fail, ssh_login_fail]
    window_seconds: 30
category_weights:
  ssh_login_fail: 3.0
`

func TestLoadRulesValid(t *testing.T) {
	path := writeRulesFile(t, validCorrelationRules)

	rules, weights, err := LoadRules(path)
	if err != nil {
		t.Fatalf("LoadRules: %v", err)
	}
	if len(rules) != 2 {
		t.Fatalf("got %d rules, want 2", len(rules))
	}
	if rules[0].ID != "chain-attack-sequence" || rules[0].Window != 300*time.Second {
		t.Errorf("rules[0] = %+v", rules[0])
	}
	if rules[1].Window != 30*time.Second {
		t.Errorf("rules[1].Window = %v, want 30s", rules[1].Window)
	}
	if weights["ssh_login_fail"] != 3.0 {
		t.Errorf("weights[ssh_login_fail] = %v, want 3.0", weights["ssh_login_fail"])
	}
}

func TestLoadRulesMissingFile(t *testing.T) {
	_, _, err := LoadRules(filepath.Join(t.TempDir(), "nope.yaml"))
	if err == nil {
		t.Fatal("expected an error for a missing rules file")
	}
}

func TestLoadRulesRejectsMissingID(t *testing.T) {
	path := writeRulesFile(t, `
chains:
  - name: "no id"
    categories: [a, b]
    window_seconds: 10
`)
	if _, _, err := LoadRules(path); err == nil {
		t.Fatal("expected an error for a chain missing id")
	}
}

func TestLoadRulesRejectsTooFewCategories(t *testing.T) {
	path := writeRulesFile(t, `
chains:
  - id: chain-x
    name: "single step"
    categories: [a]
    window_seconds: 10
`)
	if _, _, err := LoadRules(path); err == nil {
		t.Fatal("expected an error for a chain with fewer than 2 categories")
	}
}

func TestLoadRulesRejectsZeroWindow(t *testing.T) {
	path := writeRulesFile(t, `
chains:
  - id: chain-x
    name: "no window"
    categories: [a, b]
    window_seconds: 0
`)
	if _, _, err := LoadRules(path); err == nil {
		t.Fatal("expected an error for a chain with window_seconds <= 0")
	}
}
