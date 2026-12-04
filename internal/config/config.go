package config

import (
	"encoding/json"
	"fmt"
	"math"
	"strings"

	"github.com/router-for-me/CLIProxyAPI/v8/sdk/pluginapi"
	"gopkg.in/yaml.v3"
)

const (
	DefaultWeeklyCapPercent    = 95.0
	DefaultDailyHardCapPercent = 25.0
	DefaultCustomTargetDays    = 7
	DefaultUsageEndpoint       = "https://chatgpt.com/backend-api/wham/usage"
)

var (
	DefaultCustomWeights = [7]float64{1.0, 1.0, 1.0, 1.0, 1.0, 0.5, 0.5}
	Weights7D            = [7]float64{1.0, 1.0, 1.0, 1.0, 1.0, 1.0, 1.0}
	Weights6D            = [7]float64{1.0, 1.0, 1.0, 1.0, 1.0, 0.5, 0.5}
	Weights5D            = [7]float64{1.0, 1.0, 1.0, 1.0, 1.0, 0.3, 0.3}
)

type PacingMode string

const (
	ModeFiveDay  PacingMode = "5d"
	ModeSixDay   PacingMode = "6d"
	ModeSevenDay PacingMode = "7d"
	ModeCustom   PacingMode = "custom"
)

func (m PacingMode) Valid() bool {
	switch m {
	case ModeFiveDay, ModeSixDay, ModeSevenDay, ModeCustom:
		return true
	default:
		return false
	}
}

// PacerConfig holds the user-tunable smoothing policy shared between YAML config,
// persisted policy overrides, and the management UI.
type PacerConfig struct {
	Enabled             bool       `json:"enabled" yaml:"enabled"`
	Mode                PacingMode `json:"mode" yaml:"mode"`
	WeeklyCapPercent    float64    `json:"weeklyCapPercent" yaml:"weekly_cap_percent"`
	DailyHardCapPercent float64    `json:"dailyHardCapPercent" yaml:"daily_hard_cap_percent"`
	CustomTargetDays    int        `json:"customTargetDays" yaml:"custom_target_days"`
	CustomWeights       [7]float64 `json:"customWeights" yaml:"custom_weights"`
}

// RuntimeConfig includes PacerConfig plus host-YAML-only runtime paths/endpoints.
type RuntimeConfig struct {
	Policy        PacerConfig
	StateFile     string
	UsageEndpoint string
}

func DefaultPacerConfig() PacerConfig {
	return PacerConfig{
		Enabled:             true,
		Mode:                ModeSixDay,
		WeeklyCapPercent:    DefaultWeeklyCapPercent,
		DailyHardCapPercent: DefaultDailyHardCapPercent,
		CustomTargetDays:    DefaultCustomTargetDays,
		CustomWeights:       DefaultCustomWeights,
	}
}

func DefaultRuntimeConfig() RuntimeConfig {
	return RuntimeConfig{
		Policy:        DefaultPacerConfig(),
		StateFile:     "",
		UsageEndpoint: DefaultUsageEndpoint,
	}
}

type rawYAMLConfig struct {
	Enabled             *bool     `yaml:"enabled"`
	Mode                *string   `yaml:"mode"`
	WeeklyCapPercent    *float64  `yaml:"weekly_cap_percent"`
	DailyHardCapPercent *float64  `yaml:"daily_hard_cap_percent"`
	CustomTargetDays    *int      `yaml:"custom_target_days"`
	CustomWeights       []float64 `yaml:"custom_weights"`
	StateFile           *string   `yaml:"state_file"`
	UsageEndpoint       *string   `yaml:"usage_endpoint"`
}

// ParseRuntimeYAML parses plugins.configs.smooth-quota-cpa YAML bytes, filling
// omitted fields with defaults and validating ranges.
func ParseRuntimeYAML(raw []byte) (RuntimeConfig, error) {
	cfg := DefaultRuntimeConfig()
	if len(strings.TrimSpace(string(raw))) == 0 {
		return cfg, nil
	}

	var parsed rawYAMLConfig
	if err := yaml.Unmarshal(raw, &parsed); err != nil {
		return cfg, fmt.Errorf("解析插件 YAML 配置失败: %w", err)
	}

	// Note: CPA's plugins.configs.<id>.enabled controls whether the plugin itself is loaded;
	// if the user puts `enabled` inside the plugin YAML it is normally true. We also accept
	// an explicit `pacing_enabled` alias if someone wants to keep the plugin loaded while
	// disabling automatic pacing from YAML.
	var extra struct {
		PacingEnabled *bool `yaml:"pacing_enabled"`
	}
	_ = yaml.Unmarshal(raw, &extra)

	if extra.PacingEnabled != nil {
		cfg.Policy.Enabled = *extra.PacingEnabled
	} else if parsed.Enabled != nil {
		cfg.Policy.Enabled = *parsed.Enabled
	}
	if parsed.Mode != nil && strings.TrimSpace(*parsed.Mode) != "" {
		cfg.Policy.Mode = PacingMode(strings.ToLower(strings.TrimSpace(*parsed.Mode)))
	}
	if parsed.WeeklyCapPercent != nil {
		cfg.Policy.WeeklyCapPercent = *parsed.WeeklyCapPercent
	}
	if parsed.DailyHardCapPercent != nil {
		cfg.Policy.DailyHardCapPercent = *parsed.DailyHardCapPercent
	}
	if parsed.CustomTargetDays != nil {
		cfg.Policy.CustomTargetDays = *parsed.CustomTargetDays
	}
	if len(parsed.CustomWeights) > 0 {
		if len(parsed.CustomWeights) != 7 {
			return cfg, fmt.Errorf("custom_weights 长度必须为 7（对应周一到周日），当前为 %d", len(parsed.CustomWeights))
		}
		for i := 0; i < 7; i++ {
			cfg.Policy.CustomWeights[i] = parsed.CustomWeights[i]
		}
	}
	if parsed.StateFile != nil {
		cfg.StateFile = strings.TrimSpace(*parsed.StateFile)
	}
	if parsed.UsageEndpoint != nil && strings.TrimSpace(*parsed.UsageEndpoint) != "" {
		cfg.UsageEndpoint = strings.TrimSpace(*parsed.UsageEndpoint)
	}

	if err := cfg.Policy.Validate(); err != nil {
		return cfg, err
	}
	return cfg, nil
}

type rawJSONPacerConfig struct {
	Enabled             *bool     `json:"enabled"`
	Mode                *string   `json:"mode"`
	WeeklyCapPercent    *float64  `json:"weeklyCapPercent"`
	DailyHardCapPercent *float64  `json:"dailyHardCapPercent"`
	CustomTargetDays    *int      `json:"customTargetDays"`
	CustomWeights       []float64 `json:"customWeights"`
}

// ParsePacerJSON decodes a PacerConfig JSON payload with defaults for omitted fields.
func ParsePacerJSON(raw []byte) (PacerConfig, error) {
	cfg := DefaultPacerConfig()
	var parsed rawJSONPacerConfig
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return cfg, fmt.Errorf("配置 JSON 格式无效: %w", err)
	}
	if parsed.Enabled != nil {
		cfg.Enabled = *parsed.Enabled
	}
	if parsed.Mode != nil && strings.TrimSpace(*parsed.Mode) != "" {
		cfg.Mode = PacingMode(strings.ToLower(strings.TrimSpace(*parsed.Mode)))
	}
	if parsed.WeeklyCapPercent != nil {
		cfg.WeeklyCapPercent = *parsed.WeeklyCapPercent
	}
	if parsed.DailyHardCapPercent != nil {
		cfg.DailyHardCapPercent = *parsed.DailyHardCapPercent
	}
	if parsed.CustomTargetDays != nil {
		cfg.CustomTargetDays = *parsed.CustomTargetDays
	}
	if parsed.CustomWeights != nil {
		if len(parsed.CustomWeights) != 7 {
			return cfg, fmt.Errorf("customWeights 长度必须为 7（对应周一到周日），当前为 %d", len(parsed.CustomWeights))
		}
		for i := 0; i < 7; i++ {
			cfg.CustomWeights[i] = parsed.CustomWeights[i]
		}
	}
	if err := cfg.Validate(); err != nil {
		return cfg, err
	}
	return cfg, nil
}

func (c PacerConfig) Validate() error {
	if !c.Mode.Valid() {
		return fmt.Errorf("不支持的平滑模式 %q，可选值: 5d, 6d, 7d, custom", c.Mode)
	}
	if math.IsNaN(c.WeeklyCapPercent) || math.IsInf(c.WeeklyCapPercent, 0) || c.WeeklyCapPercent < 10.0 || c.WeeklyCapPercent > 100.0 {
		return fmt.Errorf("周目标上限必须在 10%% 到 100%% 之间")
	}
	if math.IsNaN(c.DailyHardCapPercent) || math.IsInf(c.DailyHardCapPercent, 0) || c.DailyHardCapPercent < 1.0 || c.DailyHardCapPercent > 100.0 {
		return fmt.Errorf("单日硬顶必须在 1%% 到 100%% 之间")
	}
	if c.CustomTargetDays < 1 || c.CustomTargetDays > 7 {
		return fmt.Errorf("自定义模式目标天数必须在 1 到 7 天之间")
	}
	hasPositive := false
	for i, w := range c.CustomWeights {
		if math.IsNaN(w) || math.IsInf(w, 0) || w < 0.0 || w > 10.0 {
			return fmt.Errorf("自定义权重第 %d 项必须在 0 到 10 之间", i+1)
		}
		if w > 0.0 {
			hasPositive = true
		}
	}
	if c.Mode == ModeCustom && !hasPositive {
		return fmt.Errorf("自定义模式下周一至周日至少需要有一天的权重大于 0")
	}
	return nil
}

func (c PacerConfig) EffectiveWeights() [7]float64 {
	switch c.Mode {
	case ModeFiveDay:
		return Weights5D
	case ModeSixDay:
		return Weights6D
	case ModeSevenDay:
		return Weights7D
	case ModeCustom:
		return c.CustomWeights
	default:
		return Weights6D
	}
}

func (c PacerConfig) EffectiveTargetDays() int {
	switch c.Mode {
	case ModeFiveDay:
		return 5
	case ModeSixDay:
		return 6
	case ModeSevenDay:
		return 7
	case ModeCustom:
		if c.CustomTargetDays < 1 {
			return 1
		}
		if c.CustomTargetDays > 7 {
			return 7
		}
		return c.CustomTargetDays
	default:
		return 6
	}
}

// ConfigFields returns CPA management metadata for plugin configuration fields.
func ConfigFields() []pluginapi.ConfigField {
	return []pluginapi.ConfigField{
		{
			Name:        "pacing_enabled",
			Type:        pluginapi.ConfigFieldTypeBoolean,
			Default:     true,
			Description: "是否默认开启自动平滑管控（可在插件管理页热切换）",
		},
		{
			Name:        "mode",
			Type:        pluginapi.ConfigFieldTypeEnum,
			Default:     string(ModeSixDay),
			EnumValues:  []string{string(ModeFiveDay), string(ModeSixDay), string(ModeSevenDay), string(ModeCustom)},
			Description: "平滑模式：6d 平衡（默认）、5d 工作日、7d 均衡、custom 自定义周一至周日权重",
		},
		{
			Name:        "weekly_cap_percent",
			Type:        pluginapi.ConfigFieldTypeNumber,
			Default:     DefaultWeeklyCapPercent,
			Description: "每个 7 天周限周期的计划最大使用百分比（10-100，默认 95）",
		},
		{
			Name:        "daily_hard_cap_percent",
			Type:        pluginapi.ConfigFieldTypeNumber,
			Default:     DefaultDailyHardCapPercent,
			Description: "单个 24h 槽内默认平滑允许的最大增量百分比（1-100，默认 25）",
		},
		{
			Name:        "custom_target_days",
			Type:        pluginapi.ConfigFieldTypeInteger,
			Default:     DefaultCustomTargetDays,
			Description: "仅 custom 模式下生效，允许在周重置前提前用完周限的目标天数（1-7）",
		},
		{
			Name:        "custom_weights",
			Type:        pluginapi.ConfigFieldTypeArray,
			Default:     []float64{1.0, 1.0, 1.0, 1.0, 1.0, 0.5, 0.5},
			Description: "长度为 7 的数组，依次对应本机时区周一至周日权重（0-10，0 表示休眠日）",
		},
		{
			Name:        "state_file",
			Type:        pluginapi.ConfigFieldTypeString,
			Default:     "",
			Description: "可选：插件持久化状态 JSON 文件路径（留空则自动存放在 auths 同级父目录或 ~/.cli-proxy-api/ 下）",
		},
		{
			Name:        "usage_endpoint",
			Type:        pluginapi.ConfigFieldTypeString,
			Default:     DefaultUsageEndpoint,
			Description: "可选：管理页手动刷新 Codex 额度时请求的上游 usage 接口地址",
		},
	}
}
