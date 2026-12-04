package config

import (
	"testing"
)

func TestParseRuntimeYAMLDefaults(t *testing.T) {
	cfg, err := ParseRuntimeYAML(nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !cfg.Policy.Enabled {
		t.Fatalf("expected default enabled=true")
	}
	if cfg.Policy.Mode != ModeSixDay {
		t.Fatalf("expected default mode 6d, got %q", cfg.Policy.Mode)
	}
	if cfg.Policy.WeeklyCapPercent != 95.0 || cfg.Policy.DailyHardCapPercent != 25.0 {
		t.Fatalf("unexpected default caps: %+v", cfg.Policy)
	}
	if cfg.UsageEndpoint != DefaultUsageEndpoint {
		t.Fatalf("unexpected default usage endpoint: %q", cfg.UsageEndpoint)
	}
}

func TestParseRuntimeYAMLCustomAndPacingEnabled(t *testing.T) {
	raw := []byte(`
enabled: true
pacing_enabled: false
priority: 10
mode: custom
weekly_cap_percent: 90
daily_hard_cap_percent: 20
custom_target_days: 5
custom_weights: [1.0, 1.0, 1.0, 1.0, 1.0, 0.0, 0.0]
state_file: /tmp/custom-state.json
usage_endpoint: https://example.test/usage
`)
	cfg, err := ParseRuntimeYAML(raw)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.Policy.Enabled {
		t.Fatalf("expected pacing_enabled=false to take precedence over plugin enabled=true")
	}
	if cfg.Policy.Mode != ModeCustom || cfg.Policy.CustomTargetDays != 5 {
		t.Fatalf("unexpected custom config: %+v", cfg.Policy)
	}
	if cfg.StateFile != "/tmp/custom-state.json" {
		t.Fatalf("unexpected state_file: %q", cfg.StateFile)
	}
	if cfg.UsageEndpoint != "https://example.test/usage" {
		t.Fatalf("unexpected usage_endpoint: %q", cfg.UsageEndpoint)
	}
}

func TestValidateRejectsInvalidBounds(t *testing.T) {
	cases := []struct {
		name string
		edit func(*PacerConfig)
	}{
		{"bad mode", func(c *PacerConfig) { c.Mode = "3d" }},
		{"weekly cap too low", func(c *PacerConfig) { c.WeeklyCapPercent = 5 }},
		{"daily cap too high", func(c *PacerConfig) { c.DailyHardCapPercent = 120 }},
		{"target days zero", func(c *PacerConfig) { c.CustomTargetDays = 0 }},
		{"negative weight", func(c *PacerConfig) { c.CustomWeights[0] = -1 }},
		{"all zero custom weights", func(c *PacerConfig) {
			c.Mode = ModeCustom
			c.CustomWeights = [7]float64{0, 0, 0, 0, 0, 0, 0}
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c := DefaultPacerConfig()
			tc.edit(&c)
			if err := c.Validate(); err == nil {
				t.Fatalf("expected validation error for %s", tc.name)
			}
		})
	}
}
