package plugin

import (
	"encoding/json"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/SuperMalow/smooth-quota-cpa/internal/config"
	"github.com/SuperMalow/smooth-quota-cpa/internal/hostclient"
	"github.com/SuperMalow/smooth-quota-cpa/internal/management"
	"github.com/SuperMalow/smooth-quota-cpa/internal/pacing"
	"github.com/SuperMalow/smooth-quota-cpa/internal/quota"
	"github.com/SuperMalow/smooth-quota-cpa/internal/state"
	"github.com/router-for-me/CLIProxyAPI/v8/sdk/pluginabi"
	"github.com/router-for-me/CLIProxyAPI/v8/sdk/pluginapi"
)

const (
	PluginID         = "smooth-quota-cpa"
	PluginAuthor     = "SuperMalow"
	PluginRepoURL    = "https://github.com/SuperMalow/smooth-quota-cpa"
	persistMinPeriod = 5 * time.Second
)

type envelope struct {
	OK     bool            `json:"ok"`
	Result json.RawMessage `json:"result,omitempty"`
	Error  *envelopeError  `json:"error,omitempty"`
}

type envelopeError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

type lifecycleRequest struct {
	ConfigYAML    []byte `json:"config_yaml"`
	SchemaVersion uint32 `json:"schema_version,omitempty"`
}

type registrationResult struct {
	SchemaVersion uint32                   `json:"schema_version"`
	Metadata      pluginapi.Metadata       `json:"metadata"`
	Capabilities  registrationCapabilities `json:"capabilities"`
}

type registrationCapabilities struct {
	Scheduler                 bool `json:"scheduler"`
	SchedulerAcrossPriorities bool `json:"scheduler_across_priorities,omitempty"`
	UsagePlugin               bool `json:"usage_plugin"`
	ManagementAPI             bool `json:"management_api"`
}

type rpcSchedulerPickRequest struct {
	pluginapi.SchedulerPickRequest
	HostCallbackID string `json:"host_callback_id,omitempty"`
}

type rpcManagementRequest struct {
	pluginapi.ManagementRequest
	HostCallbackID string `json:"host_callback_id,omitempty"`
}

// Runtime owns the plugin lifecycle, scheduler filtering, passive quota observation,
// state persistence, and management handlers.
type Runtime struct {
	version   string
	host      hostclient.Client
	store     *state.Store
	mgmt      *management.Handler
	nowFn     func() time.Time
	weekdayFn func(int64) int

	cfgMu  sync.RWMutex
	cfg    config.RuntimeConfig

	flushMu   sync.Mutex
	lastFlush time.Time
}

func NewRuntime(version string, host hostclient.Client) *Runtime {
	if strings.TrimSpace(version) == "" {
		version = "0.1.0"
	}
	rt := &Runtime{
		version:   version,
		host:      host,
		store:     state.NewStore(""),
		cfg:       config.DefaultRuntimeConfig(),
		nowFn:     time.Now,
		weekdayFn: pacing.LocalWeekdayIndex,
	}
	rt.mgmt = management.NewHandler(management.Dependencies{
		Host:            host,
		Store:           rt.store,
		GetRuntimeCfg:   rt.RuntimeConfig,
		EnsureStatePath: rt.bindDefaultStatePathFromAuths,
		Reconcile:       rt.Reconcile,
		Now:             func() time.Time { return rt.nowFn() },
		WeekdayFn:       func(ms int64) int { return rt.weekdayFn(ms) },
	})
	return rt
}

func (r *Runtime) RuntimeConfig() config.RuntimeConfig {
	r.cfgMu.RLock()
	defer r.cfgMu.RUnlock()
	return r.cfg
}

func (r *Runtime) Store() *state.Store {
	return r.store
}

// SetClock overrides time & weekday functions for deterministic tests.
func (r *Runtime) SetClock(nowFn func() time.Time, weekdayFn func(int64) int) {
	if nowFn != nil {
		r.nowFn = nowFn
	}
	if weekdayFn != nil {
		r.weekdayFn = weekdayFn
	}
}

func (r *Runtime) Shutdown() {
	_ = r.store.Flush()
}

func (r *Runtime) HandleMethod(method string, request []byte) ([]byte, error) {
	switch method {
	case pluginabi.MethodPluginRegister, pluginabi.MethodPluginReconfigure:
		return r.handleConfigure(request)
	case pluginabi.MethodPluginQuiesce, pluginabi.MethodPluginShutdown:
		r.Shutdown()
		return OkEnvelope(map[string]any{})
	case pluginabi.MethodSchedulerPick:
		return r.handleSchedulerPick(request)
	case pluginabi.MethodUsageHandle:
		return r.handleUsage(request)
	case pluginabi.MethodManagementRegister:
		return OkEnvelope(r.mgmt.Registration())
	case pluginabi.MethodManagementHandle:
		return r.handleManagement(request)
	default:
		return ErrorEnvelope("unknown_method", "unsupported method: "+method), nil
	}
}

func (r *Runtime) handleConfigure(raw []byte) ([]byte, error) {
	var req lifecycleRequest
	if len(raw) > 0 {
		if err := json.Unmarshal(raw, &req); err != nil {
			return nil, fmt.Errorf("decode lifecycle request: %w", err)
		}
	}
	parsed, err := config.ParseRuntimeYAML(req.ConfigYAML)
	if err != nil {
		return nil, err
	}

	r.cfgMu.Lock()
	r.cfg = parsed
	r.cfgMu.Unlock()

	if parsed.StateFile != "" {
		if errCfg := r.store.ConfigurePath(parsed.StateFile); errCfg != nil {
			return nil, errCfg
		}
	} else {
		// Best-effort lazy binding; during initial plugin.register the host auth manager
		// may not be initialized yet, so errors here are non-fatal.
		r.tryBindDefaultStatePath()
	}

	return OkEnvelope(registrationResult{
		SchemaVersion: pluginabi.SchemaVersionRawManagementResponse,
		Metadata: pluginapi.Metadata{
			Name:             PluginID,
			Version:          r.version,
			Author:           PluginAuthor,
			GitHubRepository: PluginRepoURL,
			ConfigFields:     config.ConfigFields(),
		},
		Capabilities: registrationCapabilities{
			Scheduler:                 true,
			SchedulerAcrossPriorities: true,
			UsagePlugin:               true,
			ManagementAPI:             true,
		},
	})
}

func (r *Runtime) handleUsage(raw []byte) ([]byte, error) {
	var record pluginapi.UsageRecord
	if err := json.Unmarshal(raw, &record); err != nil {
		return nil, fmt.Errorf("decode usage record: %w", err)
	}
	if !isCodexUsageRecord(record) {
		return OkEnvelope(map[string]any{})
	}
	accountID := strings.TrimSpace(record.AuthID)
	if accountID == "" {
		accountID = strings.TrimSpace(record.AuthIndex)
	}
	if accountID == "" {
		return OkEnvelope(map[string]any{})
	}

	now := r.nowFn()
	nowMS := now.UnixMilli()
	win, ok := quota.ExtractCodexWeeklyWindowFromHeaders(record.ResponseHeaders, nowMS)
	if !ok {
		return OkEnvelope(map[string]any{})
	}

	r.tryBindDefaultStatePath()
	basePolicy := r.RuntimeConfig().Policy

	var outcome pacing.EvaluationOutcome
	_ = r.store.Update(false, func(s *state.PacerState) error {
		rec := s.EnsureAccount(accountID)
		obs := nowMS
		if s.IsAccountExcluded(accountID) {
			rec.LastWindow = win
			rec.LastObservedAtMS = &obs
			used := win.UsedPercent
			rec.LastUsedPercent = &used
			rec.WindowKey = win.Key
			return nil
		}
		effective := s.EffectiveConfig(basePolicy)
		outcome = pacing.EvaluateAccount(effective, rec, win, &obs, nowMS, r.weekdayFn)
		return nil
	})

	shouldFlushNow := outcome.Action == pacing.ActionPause || outcome.Action == pacing.ActionResume
	r.maybeFlush(now, shouldFlushNow)

	if outcome.Action == pacing.ActionPause || outcome.Action == pacing.ActionResume {
		actionStr := "pause"
		if outcome.Action == pacing.ActionResume {
			actionStr = "resume"
		}
		r.host.Log("", "info", "smooth_quota.usage_transition", map[string]any{
			"account_id": accountID,
			"action":     actionStr,
			"used_pct":   win.UsedPercent,
			"reason":     outcome.Reason,
		})
	}

	return OkEnvelope(map[string]any{})
}

func (r *Runtime) handleSchedulerPick(raw []byte) ([]byte, error) {
	var req rpcSchedulerPickRequest
	if err := json.Unmarshal(raw, &req); err != nil {
		return nil, fmt.Errorf("decode scheduler.pick request: %w", err)
	}
	if !isCodexSchedulerRequest(req.SchedulerPickRequest) || len(req.Candidates) == 0 {
		return OkEnvelope(pluginapi.SchedulerPickResponse{Handled: false})
	}

	now := r.nowFn()
	nowMS := now.UnixMilli()
	basePolicy := r.RuntimeConfig().Policy

	var excludedIDs []string
	var transitioned bool

	// Evaluate every Codex candidate against its latest cached weekly window so that:
	// 1) accounts entering a new 24h slot or expired cycle resume with zero latency;
	// 2) accounts over the current slot's smooth threshold are soft-excluded immediately.
	_ = r.store.Update(false, func(s *state.PacerState) error {
		effective := s.EffectiveConfig(basePolicy)
		for _, cand := range req.Candidates {
			if cand.Provider != "" && !strings.EqualFold(strings.TrimSpace(cand.Provider), "codex") {
				continue
			}
			accountID := strings.TrimSpace(cand.ID)
			if accountID == "" || s.IsAccountExcluded(accountID) {
				continue
			}
			rec, exists := s.Accounts[accountID]
			if !exists || rec == nil {
				continue
			}
			if rec.LastWindow == nil && !rec.PausedByPlugin {
				continue
			}
			out := pacing.EvaluateAccount(effective, rec, rec.LastWindow, rec.LastObservedAtMS, nowMS, r.weekdayFn)
			if out.Action == pacing.ActionPause || out.Action == pacing.ActionResume {
				transitioned = true
			}
			if rec.PausedByPlugin {
				excludedIDs = append(excludedIDs, accountID)
			}
		}
		return nil
	})

	if transitioned {
		r.maybeFlush(now, true)
	}

	return OkEnvelope(pluginapi.SchedulerPickResponse{
		Handled:           false,
		ExcludeCandidates: excludedIDs,
	})
}

func (r *Runtime) handleManagement(raw []byte) ([]byte, error) {
	var req rpcManagementRequest
	if err := json.Unmarshal(raw, &req); err != nil {
		return nil, fmt.Errorf("decode management request: %w", err)
	}
	resp := r.mgmt.Handle(req.ManagementRequest, req.HostCallbackID)
	return OkEnvelope(resp)
}

// Reconcile evaluates all current Codex accounts in CPA against the active policy,
// prunes removed accounts from state, and persists atomically.
func (r *Runtime) Reconcile(callbackID string) (*management.ReconcileOutcome, error) {
	nowMS := r.nowFn().UnixMilli()
	allAuths, err := r.host.ListAuthFiles()
	if err != nil {
		return nil, fmt.Errorf("读取 CPA 凭证列表失败: %w", err)
	}
	r.bindDefaultStatePathFromAuths(allAuths)

	activeIDs := make(map[string]struct{}, len(allAuths))
	codexAuths := make([]pluginapi.HostAuthFileEntry, 0, len(allAuths))
	for _, entry := range allAuths {
		if !hostclient.IsCodexAuth(entry) {
			continue
		}
		id := hostclient.CanonicalAccountID(entry)
		activeIDs[id] = struct{}{}
		codexAuths = append(codexAuths, entry)
	}

	basePolicy := r.RuntimeConfig().Policy
	var summary state.ReconcileSummary

	err = r.store.Update(true, func(s *state.PacerState) error {
		effective := s.EffectiveConfig(basePolicy)

		// Prune stale records for deleted credentials.
		for id := range s.Accounts {
			if _, ok := activeIDs[id]; !ok {
				delete(s.Accounts, id)
			}
		}

		for _, entry := range codexAuths {
			accountID := hostclient.CanonicalAccountID(entry)
			if s.IsAccountExcluded(accountID) {
				summary.SkippedExcludedCount++
				if rec, ok := s.Accounts[accountID]; ok && rec != nil && rec.PausedByPlugin {
					rec.PausedByPlugin = false
					rec.PausedAtMS = nil
					rec.PauseReason = ""
					summary.ResumedCount++
				}
				continue
			}

			hostEnabled := !entry.Disabled && !strings.EqualFold(entry.Status, "disabled")
			if !hostEnabled {
				continue
			}

			summary.CheckedAccounts++
			rec, ok := s.Accounts[accountID]
			if !ok || rec == nil {
				continue
			}

			out := pacing.EvaluateAccount(effective, rec, rec.LastWindow, rec.LastObservedAtMS, nowMS, r.weekdayFn)
			switch out.Action {
			case pacing.ActionPause:
				summary.PausedCount++
			case pacing.ActionResume:
				summary.ResumedCount++
			}
		}

		ts := nowMS
		sumCopy := summary
		s.LastReconcileAtMS = &ts
		s.LastReconcileSummary = &sumCopy
		return nil
	})
	if err != nil {
		return nil, err
	}

	if summary.PausedCount > 0 || summary.ResumedCount > 0 {
		r.host.Log(callbackID, "info", "smooth_quota.reconcile", map[string]any{
			"checked": summary.CheckedAccounts,
			"paused":  summary.PausedCount,
			"resumed": summary.ResumedCount,
		})
	}

	return &management.ReconcileOutcome{
		ExecutedAtMS: nowMS,
		Summary:      summary,
	}, nil
}

func (r *Runtime) tryBindDefaultStatePath() {
	if r.store.Path() != "" || r.host == nil {
		return
	}
	auths, err := r.host.ListAuthFiles()
	if err != nil {
		return
	}
	r.bindDefaultStatePathFromAuths(auths)
}

func (r *Runtime) bindDefaultStatePathFromAuths(auths []pluginapi.HostAuthFileEntry) {
	if r.RuntimeConfig().StateFile != "" {
		return
	}
	paths := make([]string, 0, len(auths))
	for _, a := range auths {
		if strings.TrimSpace(a.Path) != "" {
			paths = append(paths, a.Path)
		}
	}
	_ = r.store.BindDefaultPath(paths)
}

func (r *Runtime) maybeFlush(now time.Time, immediate bool) {
	r.flushMu.Lock()
	if !immediate && !r.lastFlush.IsZero() && now.Sub(r.lastFlush) < persistMinPeriod {
		r.flushMu.Unlock()
		return
	}
	r.lastFlush = now
	r.flushMu.Unlock()
	_ = r.store.Flush()
}

func isCodexUsageRecord(rec pluginapi.UsageRecord) bool {
	return strings.EqualFold(strings.TrimSpace(rec.Provider), "codex") ||
		strings.EqualFold(strings.TrimSpace(rec.AuthType), "codex")
}

func isCodexSchedulerRequest(req pluginapi.SchedulerPickRequest) bool {
	if strings.EqualFold(strings.TrimSpace(req.Provider), "codex") {
		return true
	}
	for _, p := range req.Providers {
		if strings.EqualFold(strings.TrimSpace(p), "codex") {
			return true
		}
	}
	for _, c := range req.Candidates {
		if strings.EqualFold(strings.TrimSpace(c.Provider), "codex") {
			return true
		}
	}
	return false
}

func OkEnvelope(result any) ([]byte, error) {
	raw, err := json.Marshal(result)
	if err != nil {
		return nil, err
	}
	return json.Marshal(envelope{
		OK:     true,
		Result: raw,
	})
}

func ErrorEnvelope(code, message string) []byte {
	raw, _ := json.Marshal(envelope{
		OK: false,
		Error: &envelopeError{
			Code:    code,
			Message: message,
		},
	})
	return raw
}
