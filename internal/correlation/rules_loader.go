package correlation

import (
	"fmt"
	"time"

	"github.com/spf13/viper"
)

// chainRuleFile is a single entry in a chains.yaml file's "chains" list —
// ChainRule with Window expressed in whole seconds, since YAML has no
// native time.Duration.
type chainRuleFile struct {
	ID            string   `mapstructure:"id"`
	Name          string   `mapstructure:"name"`
	Categories    []string `mapstructure:"categories"`
	WindowSeconds int      `mapstructure:"window_seconds"`
}

// rulesFile is the on-disk shape of a correlation rules YAML file: a list
// of chains plus the category weights scoring.go uses to combine them —
// see md/07-CORRELATION-ENGINE.md 6.2: "Kural tanımlarının config/dosyadan
// okunması (kod değişikliği gerektirmeden yeni korelasyon senaryosu
// eklenebilmeli)".
type rulesFile struct {
	Chains          []chainRuleFile    `mapstructure:"chains"`
	CategoryWeights map[string]float64 `mapstructure:"category_weights"`
}

// LoadRules reads chain rules and category weights from a YAML file
// (see configs/correlation.yaml for the format) for use as
// EngineConfig.Rules / EngineConfig.CategoryWeights.
func LoadRules(path string) ([]ChainRule, map[string]float64, error) {
	v := viper.New()
	v.SetConfigFile(path)
	if err := v.ReadInConfig(); err != nil {
		return nil, nil, fmt.Errorf("correlation: reading rules file %q: %w", path, err)
	}

	var rf rulesFile
	if err := v.Unmarshal(&rf); err != nil {
		return nil, nil, fmt.Errorf("correlation: parsing rules file %q: %w", path, err)
	}

	rules := make([]ChainRule, 0, len(rf.Chains))
	for _, c := range rf.Chains {
		if err := validateChain(c); err != nil {
			return nil, nil, fmt.Errorf("correlation: %q: %w", path, err)
		}
		rules = append(rules, ChainRule{
			ID:         c.ID,
			Name:       c.Name,
			Categories: c.Categories,
			Window:     time.Duration(c.WindowSeconds) * time.Second,
		})
	}

	return rules, rf.CategoryWeights, nil
}

func validateChain(c chainRuleFile) error {
	if c.ID == "" {
		return fmt.Errorf("chain missing required field: id")
	}
	if c.Name == "" {
		return fmt.Errorf("chain %q missing required field: name", c.ID)
	}
	if len(c.Categories) < 2 {
		return fmt.Errorf("chain %q: categories needs at least 2 entries, got %d", c.ID, len(c.Categories))
	}
	if c.WindowSeconds <= 0 {
		return fmt.Errorf("chain %q: window_seconds must be > 0, got %d", c.ID, c.WindowSeconds)
	}
	return nil
}
