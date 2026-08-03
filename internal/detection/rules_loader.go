package detection

import (
	"fmt"

	"github.com/spf13/viper"
)

// rulesFile is the on-disk shape of a rules YAML file: a single top-level
// "rules" list.
type rulesFile struct {
	Rules []Rule `mapstructure:"rules"`
}

// LoadRules reads and validates the rule set at path.
func LoadRules(path string) ([]Rule, error) {
	v := viper.New()
	v.SetConfigFile(path)
	if err := v.ReadInConfig(); err != nil {
		return nil, fmt.Errorf("detection: reading rules file %q: %w", path, err)
	}

	var rf rulesFile
	if err := v.Unmarshal(&rf); err != nil {
		return nil, fmt.Errorf("detection: parsing rules file %q: %w", path, err)
	}

	for _, r := range rf.Rules {
		if err := r.validate(); err != nil {
			return nil, fmt.Errorf("detection: %q: %w", path, err)
		}
	}

	return rf.Rules, nil
}
