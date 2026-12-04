package plugin

import (
	"encoding/json"
	"net/http"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/SuperMalow/smooth-quota-cpa/internal/pacing"
	"github.com/router-for-me/CLIProxyAPI/v8/sdk/pluginabi"
	"github.com/router-for-me/CLIProxyAPI/v8/sdk/pluginapi"
)

type fakeHostClient struct {
	auths       []pluginapi.HostAuthFileEntry
	authJSONs   map[string]json.RawMessage
	httpHandler func(callbackID string, req pluginapi.HTTPRequest) (pluginapi.HTTPResponse, error)
	logs        []string
}

func (f *fakeHostClient) ListAuthFiles() ([]pluginapi.HostAuthFileEntry, error) {
	return f.auths, nil
}

func (f *fakeHostClient) GetAuthFile(authIndex string) (pluginapi.HostAuthGetResponse, error) {
	raw := f.authJSONs[authIndex]
	return pluginapi.HostAuthGetResponse{
		AuthIndex: authIndex,
		Name:      authIndex + ".json",
		JSON:      raw,
	}, nil
}

func (f *fakeHostClient) HTTPDo(callbackID string, req pluginapi.HTTPRequest) (pluginapi.HTTPResponse, error) {
	if f.httpHandler != nil {
		return f.httpHandler(callbackID, req)
	}
	return pluginapi.HTTPResponse{StatusCode: http.StatusNotImplemented}, nil
}

func (f *fakeHostClient) Log(_, level, message string, _ map[string]any) {
	f.logs = append(f.logs, level+":"+message)
}

func mustCall(t *testing.T, rt *Runtime, method string, payload any) json.RawMessage {
	t.Helper()
	var raw []byte
	if payload != nil {
		var err error
		raw, err = json.Marshal(payload)
		if err != nil {
			t.Fatalf("marshal %s: %v", method, err)
		}
	}
	out, err := rt.HandleMethod(method, raw)
	if err != nil {
		t.Fatalf("%s returned error: %v", method, err)
	}
	var env envelope
	if err := json.Unmarshal(out, &env); err != nil {
		t.Fatalf("unmarshal %s envelope: %v", method, err)
	}
	if !env.OK {
		t.Fatalf("%s returned error envelope: %+v", method, env.Error)
	}
	return env.Result
}

func TestEndToEndUsageSchedulerManagementFlow(t *testing.T) {
	stateFile := filepath.Join(t.TempDir(), "state.json")
	resetAtMS := int64(2_000_000_000_000)
	cycleStart := resetAtMS - pacing.WeekMS
	nowMS := cycleStart + 3_600_000

	host := &fakeHostClient{
		auths: []pluginapi.HostAuthFileEntry{
			{
				ID:        "codex-a.json",
				AuthIndex: "idx-a",
				Name:      "codex-a.json",
				Provider:  "codex",
				Type:      "codex",
				Email:     "a@example.com",
				Status:    "active",
			},
			{
				ID:        "codex-b.json",
				AuthIndex: "idx-b",
				Name:      "codex-b.json",
				Provider:  "codex",
				Type:      "codex",
				Email:     "b@example.com",
				Status:    "active",
			},
			{
				ID:        "claude-1.json",
				AuthIndex: "idx-c",
				Name:      "claude-1.json",
				Provider:  "claude",
				Type:      "claude",
				Email:     "c@example.com",
				Status:    "active",
			},
		},
		authJSONs: map[string]json.RawMessage{
			"idx-b": json.RawMessage(`{"access_token":"tok_b","account_id":"acct_b","email":"b@example.com"}`),
		},
	}

	rt := NewRuntime("0.1.0", host)
	rt.SetClock(
		func() time.Time { return time.UnixMilli(nowMS) },
		func(ts int64) int {
			diff := ts - cycleStart
			if diff < 0 {
				diff = 0
			}
			return int((diff / pacing.DayMS) % 7)
		},
	)

	// 1. Register plugin with 7d mode and 98% weekly cap -> 14% per slot
	cfgYAML := "enabled: true\nmode: 7d\nweekly_cap_percent: 98\ndaily_hard_cap_percent: 25\nstate_file: " + stateFile + "\n"
	regRaw := mustCall(t, rt, pluginabi.MethodPluginRegister, lifecycleRequest{ConfigYAML: []byte(cfgYAML)})
	var reg registrationResult
	if err := json.Unmarshal(regRaw, &reg); err != nil {
		t.Fatalf("decode registration: %v", err)
	}
	if reg.SchemaVersion != pluginabi.SchemaVersionRawManagementResponse || !reg.Capabilities.Scheduler || !reg.Capabilities.SchedulerAcrossPriorities || !reg.Capabilities.UsagePlugin || !reg.Capabilities.ManagementAPI {
		t.Fatalf("unexpected registration: %+v", reg)
	}

	// 2. Observe baseline 0% for codex-a, then 14.5% -> triggers soft-pause
	mustCall(t, rt, pluginabi.MethodUsageHandle, pluginapi.UsageRecord{
		Provider: "codex",
		AuthID:   "codex-a.json",
		ResponseHeaders: http.Header{
			"X-Codex-Secondary-Used-Percent":   []string{"0"},
			"X-Codex-Secondary-Window-Minutes": []string{"10080"},
			"X-Codex-Secondary-Reset-At":       []string{"2000000000"},
		},
	})
	mustCall(t, rt, pluginabi.MethodUsageHandle, pluginapi.UsageRecord{
		Provider: "codex",
		AuthID:   "codex-a.json",
		ResponseHeaders: http.Header{
			"X-Codex-Secondary-Used-Percent":   []string{"14.5"},
			"X-Codex-Secondary-Window-Minutes": []string{"10080"},
			"X-Codex-Secondary-Reset-At":       []string{"2000000000"},
		},
	})

	// 3. Scheduler pick excludes codex-a, leaves codex-b allowed
	pickRaw := mustCall(t, rt, pluginabi.MethodSchedulerPick, rpcSchedulerPickRequest{
		SchedulerPickRequest: pluginapi.SchedulerPickRequest{
			Provider: "codex",
			Candidates: []pluginapi.SchedulerAuthCandidate{
				{ID: "codex-a.json", Provider: "codex"},
				{ID: "codex-b.json", Provider: "codex"},
			},
		},
	})
	var pickResp pluginapi.SchedulerPickResponse
	if err := json.Unmarshal(pickRaw, &pickResp); err != nil {
		t.Fatalf("decode pickResp: %v", err)
	}
	if pickResp.Handled || len(pickResp.ExcludeCandidates) != 1 || pickResp.ExcludeCandidates[0] != "codex-a.json" {
		t.Fatalf("expected codex-a excluded, got %+v", pickResp)
	}

	// 4. Non-codex provider request is never interfered with
	claudePickRaw := mustCall(t, rt, pluginabi.MethodSchedulerPick, rpcSchedulerPickRequest{
		SchedulerPickRequest: pluginapi.SchedulerPickRequest{
			Provider: "claude",
			Candidates: []pluginapi.SchedulerAuthCandidate{
				{ID: "claude-1.json", Provider: "claude"},
			},
		},
	})
	var claudePick pluginapi.SchedulerPickResponse
	_ = json.Unmarshal(claudePickRaw, &claudePick)
	if claudePick.Handled || len(claudePick.ExcludeCandidates) != 0 {
		t.Fatalf("expected claude untouched, got %+v", claudePick)
	}

	// 5. Management UI serves self-contained HTML
	uiRaw := mustCall(t, rt, pluginabi.MethodManagementHandle, rpcManagementRequest{
		ManagementRequest: pluginapi.ManagementRequest{
			Method: http.MethodGet,
			Path:   "/v0/resource/plugins/smooth-quota-cpa/ui",
		},
	})
	var uiResp pluginapi.ManagementResponse
	_ = json.Unmarshal(uiRaw, &uiResp)
	if uiResp.StatusCode != http.StatusOK || !strings.Contains(string(uiResp.Body), "Smooth Quota CPA") || !strings.Contains(string(uiResp.Body), "<style>") {
		t.Fatalf("unexpected UI response: status=%d len=%d", uiResp.StatusCode, len(uiResp.Body))
	}

	// 6. Management force-enable (+1d) immediately unpauses codex-a
	feRaw := mustCall(t, rt, pluginabi.MethodManagementHandle, rpcManagementRequest{
		ManagementRequest: pluginapi.ManagementRequest{
			Method: http.MethodPost,
			Path:   "/v0/management/smooth-quota/accounts/force-enable",
			Body:   []byte(`{"accountId":"codex-a.json"}`),
		},
	})
	var feResp pluginapi.ManagementResponse
	_ = json.Unmarshal(feRaw, &feResp)
	if feResp.StatusCode != http.StatusOK {
		t.Fatalf("force-enable failed: %d %s", feResp.StatusCode, string(feResp.Body))
	}

	pickAfterBoostRaw := mustCall(t, rt, pluginabi.MethodSchedulerPick, rpcSchedulerPickRequest{
		SchedulerPickRequest: pluginapi.SchedulerPickRequest{
			Provider: "codex",
			Candidates: []pluginapi.SchedulerAuthCandidate{
				{ID: "codex-a.json", Provider: "codex"},
			},
		},
	})
	var pickAfterBoost pluginapi.SchedulerPickResponse
	_ = json.Unmarshal(pickAfterBoostRaw, &pickAfterBoost)
	if len(pickAfterBoost.ExcludeCandidates) != 0 {
		t.Fatalf("expected codex-a unpaused after +1d boost, got %+v", pickAfterBoost)
	}

	// 7. Manual upstream refresh for codex-b via host.http.do
	host.httpHandler = func(cbID string, req pluginapi.HTTPRequest) (pluginapi.HTTPResponse, error) {
		if req.Headers.Get("Authorization") != "Bearer tok_b" || req.Headers.Get("ChatGPT-Account-Id") != "acct_b" {
			t.Fatalf("unexpected refresh headers: %+v", req.Headers)
		}
		return pluginapi.HTTPResponse{
			StatusCode: http.StatusOK,
			Body: []byte(`{
				"rate_limit": {
					"allowed": true,
					"limit_reached": false,
					"secondary_window": {
						"used_percent": 20,
						"limit_window_seconds": 604800,
						"reset_at": 2000000000
					}
				}
			}`),
		}, nil
	}
	refRaw := mustCall(t, rt, pluginabi.MethodManagementHandle, rpcManagementRequest{
		HostCallbackID: "cb-1",
		ManagementRequest: pluginapi.ManagementRequest{
			Method: http.MethodPost,
			Path:   "/v0/management/smooth-quota/accounts/refresh-quota",
			Body:   []byte(`{"accountId":"codex-b.json"}`),
		},
	})
	var refResp pluginapi.ManagementResponse
	_ = json.Unmarshal(refRaw, &refResp)
	if refResp.StatusCode != http.StatusOK || !strings.Contains(string(refResp.Body), `"usedPercent":20`) {
		t.Fatalf("refresh-quota failed: %d %s", refResp.StatusCode, string(refResp.Body))
	}

	// 8. Pause codex-b on usage crossing threshold, then advance clock to next slot -> auto-resumes in scheduler.pick!
	mustCall(t, rt, pluginabi.MethodUsageHandle, pluginapi.UsageRecord{
		Provider: "codex",
		AuthID:   "codex-b.json",
		ResponseHeaders: http.Header{
			"X-Codex-Secondary-Used-Percent":   []string{"35"},
			"X-Codex-Secondary-Window-Minutes": []string{"10080"},
			"X-Codex-Secondary-Reset-At":       []string{"2000000000"},
		},
	})
	pickPausedRaw := mustCall(t, rt, pluginabi.MethodSchedulerPick, rpcSchedulerPickRequest{
		SchedulerPickRequest: pluginapi.SchedulerPickRequest{
			Provider:   "codex",
			Candidates: []pluginapi.SchedulerAuthCandidate{{ID: "codex-b.json", Provider: "codex"}},
		},
	})
	var pickPaused pluginapi.SchedulerPickResponse
	_ = json.Unmarshal(pickPausedRaw, &pickPaused)
	if len(pickPaused.ExcludeCandidates) != 1 || pickPaused.ExcludeCandidates[0] != "codex-b.json" {
		t.Fatalf("expected codex-b paused at 35%%, got %+v", pickPaused)
	}

	// Advance clock to slot 1 -> zero-lag auto-resume
	nowMS = cycleStart + pacing.DayMS + 60_000
	pickNextSlotRaw := mustCall(t, rt, pluginabi.MethodSchedulerPick, rpcSchedulerPickRequest{
		SchedulerPickRequest: pluginapi.SchedulerPickRequest{
			Provider:   "codex",
			Candidates: []pluginapi.SchedulerAuthCandidate{{ID: "codex-b.json", Provider: "codex"}},
		},
	})
	var pickNextSlot pluginapi.SchedulerPickResponse
	_ = json.Unmarshal(pickNextSlotRaw, &pickNextSlot)
	if len(pickNextSlot.ExcludeCandidates) != 0 {
		t.Fatalf("expected codex-b auto-resumed in slot 1, got %+v", pickNextSlot)
	}

	// 9. Exclude account clears pause & exempts from scheduler.pick; config save/reset & restore-all work
	mustCall(t, rt, pluginabi.MethodUsageHandle, pluginapi.UsageRecord{
		Provider: "codex",
		AuthID:   "codex-b.json",
		ResponseHeaders: http.Header{
			"X-Codex-Secondary-Used-Percent":   []string{"55"},
			"X-Codex-Secondary-Window-Minutes": []string{"10080"},
			"X-Codex-Secondary-Reset-At":       []string{"2000000000"},
		},
	})
	exRaw := mustCall(t, rt, pluginabi.MethodManagementHandle, rpcManagementRequest{
		ManagementRequest: pluginapi.ManagementRequest{
			Method: http.MethodPost,
			Path:   "/v0/management/smooth-quota/accounts/exclude",
			Body:   []byte(`{"accountId":"codex-b.json","excluded":true}`),
		},
	})
	var exResp pluginapi.ManagementResponse
	_ = json.Unmarshal(exRaw, &exResp)
	if exResp.StatusCode != http.StatusOK || !strings.Contains(string(exResp.Body), `"excluded":true`) {
		t.Fatalf("exclude failed: %d %s", exResp.StatusCode, string(exResp.Body))
	}

	// Re-include, save custom override config, verify overview, then restore-all
	mustCall(t, rt, pluginabi.MethodManagementHandle, rpcManagementRequest{
		ManagementRequest: pluginapi.ManagementRequest{
			Method: http.MethodPost,
			Path:   "/v0/management/smooth-quota/accounts/exclude",
			Body:   []byte(`{"accountId":"codex-b.json","excluded":false}`),
		},
	})
	cfgSaveRaw := mustCall(t, rt, pluginabi.MethodManagementHandle, rpcManagementRequest{
		ManagementRequest: pluginapi.ManagementRequest{
			Method: http.MethodPost,
			Path:   "/v0/management/smooth-quota/config",
			Body:   []byte(`{"config":{"enabled":true,"mode":"5d","weeklyCapPercent":90,"dailyHardCapPercent":20,"customTargetDays":5,"customWeights":[1,1,1,1,1,0.3,0.3]},"reconcileNow":true}`),
		},
	})
	var cfgSaveResp pluginapi.ManagementResponse
	_ = json.Unmarshal(cfgSaveRaw, &cfgSaveResp)
	if cfgSaveResp.StatusCode != http.StatusOK || !strings.Contains(string(cfgSaveResp.Body), `"hasPolicyOverride":true`) {
		t.Fatalf("config save failed: %d %s", cfgSaveResp.StatusCode, string(cfgSaveResp.Body))
	}

	ovRaw := mustCall(t, rt, pluginabi.MethodManagementHandle, rpcManagementRequest{
		ManagementRequest: pluginapi.ManagementRequest{
			Method: http.MethodGet,
			Path:   "/v0/management/smooth-quota/overview",
		},
	})
	var ovResp pluginapi.ManagementResponse
	_ = json.Unmarshal(ovRaw, &ovResp)
	if ovResp.StatusCode != http.StatusOK || !strings.Contains(string(ovResp.Body), `"total":2`) {
		t.Fatalf("overview failed: %d %s", ovResp.StatusCode, string(ovResp.Body))
	}

	restRaw := mustCall(t, rt, pluginabi.MethodManagementHandle, rpcManagementRequest{
		ManagementRequest: pluginapi.ManagementRequest{
			Method: http.MethodPost,
			Path:   "/v0/management/smooth-quota/accounts/restore-all",
			Body:   []byte(`{"disablePacing":true}`),
		},
	})
	var restResp pluginapi.ManagementResponse
	_ = json.Unmarshal(restRaw, &restResp)
	if restResp.StatusCode != http.StatusOK || !strings.Contains(string(restResp.Body), `"pacingDisabled":true`) {
		t.Fatalf("restore-all failed: %d %s", restResp.StatusCode, string(restResp.Body))
	}

	// Reset config back to YAML defaults
	cfgResetRaw := mustCall(t, rt, pluginabi.MethodManagementHandle, rpcManagementRequest{
		ManagementRequest: pluginapi.ManagementRequest{
			Method: http.MethodPost,
			Path:   "/v0/management/smooth-quota/config",
			Body:   []byte(`{"resetToDefault":true,"reconcileNow":true}`),
		},
	})
	var cfgResetResp pluginapi.ManagementResponse
	_ = json.Unmarshal(cfgResetRaw, &cfgResetResp)
	if cfgResetResp.StatusCode != http.StatusOK || !strings.Contains(string(cfgResetResp.Body), `"hasPolicyOverride":false`) {
		t.Fatalf("config reset failed: %d %s", cfgResetResp.StatusCode, string(cfgResetResp.Body))
	}

	// 10. Quiesce & shutdown flush state cleanly
	mustCall(t, rt, pluginabi.MethodPluginQuiesce, map[string]any{})
	mustCall(t, rt, pluginabi.MethodPluginShutdown, map[string]any{})
}
