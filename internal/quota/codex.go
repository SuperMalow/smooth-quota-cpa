package quota

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"strconv"
	"strings"

	"github.com/SuperMalow/smooth-quota-cpa/internal/pacing"
)

// ExtractCodexWeeklyWindowFromHeaders extracts the primary 7-day weekly quota window
// from Codex upstream response headers captured by CPA's UsagePlugin.
//
// It prefers x-codex-secondary-* (standard 7-day window) and falls back to
// x-codex-primary-* only when its window duration lies within 6~8 days.
// Model-specific additional limits (x-codex-additional-*, x-codex-code-review-*)
// are intentionally ignored so the main account weekly quota governs pacing.
func ExtractCodexWeeklyWindowFromHeaders(headers http.Header, observedAtMS int64) (*pacing.WeeklyWindow, bool) {
	if len(headers) == 0 {
		return nil, false
	}
	lower := make(map[string]string, len(headers))
	for k, vals := range headers {
		if len(vals) == 0 {
			continue
		}
		v := strings.TrimSpace(vals[len(vals)-1])
		if v == "" {
			continue
		}
		lower[strings.ToLower(strings.TrimSpace(k))] = v
	}
	if len(lower) == 0 {
		return nil, false
	}

	if win, ok := extractNamedCodexHeaderWindow(lower, "secondary", "weekly", "Weekly", true, observedAtMS); ok {
		return win, true
	}
	if win, ok := extractNamedCodexHeaderWindow(lower, "primary", "primary_weekly", "Weekly", false, observedAtMS); ok {
		return win, true
	}
	return nil, false
}

func extractNamedCodexHeaderWindow(
	lower map[string]string,
	role string,
	key string,
	label string,
	defaultWeeklyIfWindowOmitted bool,
	observedAtMS int64,
) (*pacing.WeeklyWindow, bool) {
	prefix := "x-codex-" + role + "-"
	usedRaw, okUsed := lower[prefix+"used-percent"]
	if !okUsed {
		return nil, false
	}
	usedPct, err := strconv.ParseFloat(usedRaw, 64)
	if err != nil || math.IsNaN(usedPct) || math.IsInf(usedPct, 0) {
		return nil, false
	}

	var windowSeconds int64
	if minsRaw, ok := lower[prefix+"window-minutes"]; ok {
		mins, errMins := strconv.ParseFloat(minsRaw, 64)
		if errMins != nil || math.IsNaN(mins) || math.IsInf(mins, 0) {
			return nil, false
		}
		windowSeconds = int64(math.Round(mins * 60))
	} else if defaultWeeklyIfWindowOmitted {
		windowSeconds = 604_800
	} else {
		return nil, false
	}

	if windowSeconds < pacing.MinWeeklyWindowSeconds || windowSeconds > pacing.MaxWeeklyWindowSeconds {
		return nil, false
	}

	resetAtMS, okReset := parseResetTimestampMS(lower[prefix+"reset-at"], lower[prefix+"reset-after-seconds"], observedAtMS)
	if !okReset {
		return nil, false
	}

	limitReached := parseBoolLoose(lower[prefix+"limit-reached"]) ||
		(hasExplicitFalse(lower[prefix+"allowed"])) ||
		((parseBoolLoose(lower["x-codex-limit-reached"]) || hasExplicitFalse(lower["x-codex-allowed"])) && usedPct >= 99.9)

	return &pacing.WeeklyWindow{
		Key:           key,
		Label:         label,
		WindowSeconds: windowSeconds,
		UsedPercent:   clampPercent(usedPct),
		ResetAtMS:     resetAtMS,
		LimitReached:  limitReached,
	}, true
}

type whamUsagePayload struct {
	PlanType  string         `json:"plan_type"`
	RateLimit *whamRateLimit `json:"rate_limit"`
}

type whamRateLimit struct {
	Allowed         *bool          `json:"allowed"`
	LimitReached    *bool          `json:"limit_reached"`
	PrimaryWindow   *whamWindow    `json:"primary_window"`
	SecondaryWindow *whamWindow    `json:"secondary_window"`
}

type whamWindow struct {
	UsedPercent        *float64 `json:"used_percent"`
	LimitWindowSeconds *int64   `json:"limit_window_seconds"`
	ResetAfterSeconds  *int64   `json:"reset_after_seconds"`
	ResetAt            *int64   `json:"reset_at"`
}

// ParseCodexUsageJSON parses the JSON body returned by ChatGPT Codex /backend-api/wham/usage.
func ParseCodexUsageJSON(body []byte, observedAtMS int64) (*pacing.WeeklyWindow, error) {
	var payload whamUsagePayload
	if err := json.Unmarshal(body, &payload); err != nil {
		return nil, fmt.Errorf("解析 Codex usage JSON 失败: %w", err)
	}
	if payload.RateLimit == nil {
		return nil, fmt.Errorf("Codex usage 响应缺少 rate_limit 字段")
	}

	rateLimitReached := (payload.RateLimit.LimitReached != nil && *payload.RateLimit.LimitReached) ||
		(payload.RateLimit.Allowed != nil && !*payload.RateLimit.Allowed)

	if win, ok := extractWhamWindow(payload.RateLimit.SecondaryWindow, "weekly", "Weekly", rateLimitReached, observedAtMS); ok {
		return win, nil
	}
	if win, ok := extractWhamWindow(payload.RateLimit.PrimaryWindow, "primary_weekly", "Weekly", rateLimitReached, observedAtMS); ok {
		return win, nil
	}
	return nil, fmt.Errorf("Codex usage 响应中未找到 7 天周限窗口")
}

func extractWhamWindow(
	w *whamWindow,
	key string,
	label string,
	parentLimitReached bool,
	observedAtMS int64,
) (*pacing.WeeklyWindow, bool) {
	if w == nil || w.UsedPercent == nil {
		return nil, false
	}
	usedPct := *w.UsedPercent
	if math.IsNaN(usedPct) || math.IsInf(usedPct, 0) {
		return nil, false
	}
	var windowSeconds int64 = 604_800
	if w.LimitWindowSeconds != nil {
		windowSeconds = *w.LimitWindowSeconds
	}
	if windowSeconds < pacing.MinWeeklyWindowSeconds || windowSeconds > pacing.MaxWeeklyWindowSeconds {
		return nil, false
	}

	var resetAtMS int64
	switch {
	case w.ResetAt != nil && *w.ResetAt > 0:
		resetAtMS = normalizeEpochMS(*w.ResetAt)
	case w.ResetAfterSeconds != nil && *w.ResetAfterSeconds >= 0 && observedAtMS > 0:
		resetAtMS = observedAtMS + (*w.ResetAfterSeconds)*1000
	default:
		return nil, false
	}

	return &pacing.WeeklyWindow{
		Key:           key,
		Label:         label,
		WindowSeconds: windowSeconds,
		UsedPercent:   clampPercent(usedPct),
		ResetAtMS:     resetAtMS,
		LimitReached:  parentLimitReached && usedPct >= 99.9,
	}, true
}

// CodexAuthCredentials holds the token fields extracted from a CPA Codex auth JSON file.
type CodexAuthCredentials struct {
	AccessToken string
	AccountID   string
	Email       string
	PlanType    string
}

// ExtractCodexAuthCredentials extracts access_token and ChatGPT account_id from a physical CPA auth JSON.
func ExtractCodexAuthCredentials(rawJSON []byte) (CodexAuthCredentials, error) {
	var data map[string]any
	if err := json.Unmarshal(rawJSON, &data); err != nil {
		return CodexAuthCredentials{}, fmt.Errorf("解析凭证 JSON 失败: %w", err)
	}
	creds := CodexAuthCredentials{
		AccessToken: firstNonEmptyString(data, "access_token", "accessToken"),
		AccountID:   firstNonEmptyString(data, "account_id", "chatgpt_account_id", "accountId"),
		Email:       firstNonEmptyString(data, "email"),
		PlanType:    firstNonEmptyString(data, "plan_type", "planType"),
	}
	if creds.AccountID == "" {
		if idToken := firstNonEmptyString(data, "id_token", "idToken"); idToken != "" {
			creds.AccountID = extractAccountIDFromJWT(idToken)
		}
	}
	if creds.AccessToken == "" {
		return creds, fmt.Errorf("该凭证文件中缺少 access_token，无法执行上游刷新")
	}
	return creds, nil
}

func firstNonEmptyString(m map[string]any, keys ...string) string {
	for _, k := range keys {
		if raw, ok := m[k]; ok {
			if s, okStr := raw.(string); okStr {
				if trimmed := strings.TrimSpace(s); trimmed != "" {
					return trimmed
				}
			}
		}
	}
	return ""
}

func extractAccountIDFromJWT(token string) string {
	parts := strings.Split(token, ".")
	if len(parts) < 2 {
		return ""
	}
	payloadBytes, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return ""
	}
	var claims map[string]any
	if err := json.Unmarshal(payloadBytes, &claims); err != nil {
		return ""
	}
	if authObj, ok := claims["https://api.openai.com/auth"].(map[string]any); ok {
		if id := firstNonEmptyString(authObj, "chatgpt_account_id", "account_id"); id != "" {
			return id
		}
	}
	return firstNonEmptyString(claims, "chatgpt_account_id", "account_id")
}

func parseResetTimestampMS(resetAtRaw, resetAfterRaw string, observedAtMS int64) (int64, bool) {
	if s := strings.TrimSpace(resetAtRaw); s != "" {
		if v, err := strconv.ParseInt(s, 10, 64); err == nil && v > 0 {
			return normalizeEpochMS(v), true
		}
		if f, err := strconv.ParseFloat(s, 64); err == nil && !math.IsNaN(f) && !math.IsInf(f, 0) && f > 0 {
			return normalizeEpochMS(int64(math.Round(f))), true
		}
	}
	if s := strings.TrimSpace(resetAfterRaw); s != "" && observedAtMS > 0 {
		if f, err := strconv.ParseFloat(s, 64); err == nil && !math.IsNaN(f) && !math.IsInf(f, 0) && f >= 0 {
			return observedAtMS + int64(math.Round(f*1000)), true
		}
	}
	return 0, false
}

func normalizeEpochMS(v int64) int64 {
	// Unix timestamps in seconds are ~1.7e9; milliseconds are ~1.7e12.
	if v < 1_000_000_000_000 {
		return v * 1000
	}
	return v
}

func clampPercent(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 100 {
		return 100
	}
	return v
}

func parseBoolLoose(raw string) bool {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "true", "1", "yes":
		return true
	default:
		return false
	}
}

func hasExplicitFalse(raw string) bool {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "false", "0", "no":
		return true
	default:
		return false
	}
}
