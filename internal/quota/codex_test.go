package quota

import (
	"encoding/base64"
	"net/http"
	"testing"
)

func TestExtractCodexWeeklyWindowFromHeadersSecondary(t *testing.T) {
	h := http.Header{}
	h.Set("X-Codex-Primary-Used-Percent", "40")
	h.Set("X-Codex-Primary-Window-Minutes", "300")
	h.Set("X-Codex-Secondary-Used-Percent", "23.5")
	h.Set("X-Codex-Secondary-Window-Minutes", "10080")
	h.Set("X-Codex-Secondary-Reset-At", "1760604800")
	// Additional model limit must be ignored in favor of main secondary window.
	h.Set("X-Codex-Additional-Spark-Secondary-Used-Percent", "99")

	win, ok := ExtractCodexWeeklyWindowFromHeaders(h, 1_760_000_000_000)
	if !ok {
		t.Fatalf("expected weekly window from secondary headers")
	}
	if win.Key != "weekly" || win.UsedPercent != 23.5 || win.ResetAtMS != 1_760_604_800_000 || win.WindowSeconds != 604_800 {
		t.Fatalf("unexpected weekly window: %+v", win)
	}
}

func TestExtractCodexWeeklyWindowFromHeadersResetAfterFallback(t *testing.T) {
	h := http.Header{}
	h.Set("x-codex-secondary-used-percent", "100")
	h.Set("x-codex-secondary-reset-after-seconds", "3600")
	h.Set("x-codex-limit-reached", "true")

	obs := int64(1_760_000_000_000)
	win, ok := ExtractCodexWeeklyWindowFromHeaders(h, obs)
	if !ok {
		t.Fatalf("expected weekly window with reset-after fallback")
	}
	if win.ResetAtMS != obs+3_600_000 || !win.LimitReached {
		t.Fatalf("unexpected fallback window: %+v", win)
	}
}

func TestExtractCodexWeeklyWindowIgnoresNonWeeklyPrimary(t *testing.T) {
	h := http.Header{}
	h.Set("x-codex-primary-used-percent", "80")
	h.Set("x-codex-primary-window-minutes", "300")
	h.Set("x-codex-primary-reset-at", "1760018000")

	if win, ok := ExtractCodexWeeklyWindowFromHeaders(h, 1_760_000_000_000); ok {
		t.Fatalf("expected 5h primary window to be ignored, got %+v", win)
	}
}

func TestParseCodexUsageJSON(t *testing.T) {
	raw := []byte(`{
		"plan_type": "pro",
		"rate_limit": {
			"allowed": true,
			"limit_reached": false,
			"primary_window": {
				"used_percent": 15,
				"limit_window_seconds": 18000,
				"reset_after_seconds": 12000,
				"reset_at": 1760012000
			},
			"secondary_window": {
				"used_percent": 42.5,
				"limit_window_seconds": 604800,
				"reset_after_seconds": 400000,
				"reset_at": 1760400000
			}
		}
	}`)
	win, err := ParseCodexUsageJSON(raw, 1_760_000_000_000)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if win.UsedPercent != 42.5 || win.ResetAtMS != 1_760_400_000_000 || win.LimitReached {
		t.Fatalf("unexpected usage window: %+v", win)
	}
}

func TestExtractCodexAuthCredentialsFallbackJWT(t *testing.T) {
	header := base64.RawURLEncoding.EncodeToString([]byte(`{"alg":"none"}`))
	payload := base64.RawURLEncoding.EncodeToString([]byte(`{"https://api.openai.com/auth":{"chatgpt_account_id":"acct_jwt_123"}}`))
	raw := []byte(`{"access_token":"tok_abc","id_token":"` + header + `.` + payload + `.sig","email":"u@example.com"}`)

	creds, err := ExtractCodexAuthCredentials(raw)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if creds.AccessToken != "tok_abc" || creds.AccountID != "acct_jwt_123" || creds.Email != "u@example.com" {
		t.Fatalf("unexpected creds: %+v", creds)
	}
}
