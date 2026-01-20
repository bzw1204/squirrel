package config

import (
	"testing"
)

func TestConfig(t *testing.T) {
	cfgFile := "config.yaml"
	cfg, err := LoadConfigFromFile(cfgFile, &Config{})
	if err != nil {
		t.Fatalf("Failed to load config: %v", err)
	}
	t.Logf("Config: %+v", cfg)
}
