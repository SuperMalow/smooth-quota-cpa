package management

import (
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"sort"
	"strings"
	"time"

	"github.com/SuperMalow/smooth-quota-cpa/internal/config"
	"github.com/SuperMalow/smooth-quota-cpa/internal/hostclient"
	"github.com/SuperMalow/smooth-quota-cpa/internal/pacing"
	"github.com/SuperMalow/smooth-quota-cpa/internal/quota"
	"github.com/SuperMalow/smooth-quota-cpa/internal/state"
	"github.com/SuperMalow/smooth-quota-cpa/web"
	"github.com/router-for-me/CLIProxyAPI/v8/sdk/pluginapi"
)

const (
	MaxBodyBytes    = 256 * 1024
	MenuLabel       = "平滑周限调度"
	MenuDescription = "Codex 7 天周限平滑调度控制面板：查看各账号 24h 槽进度、热改平滑策略、强制追加单日额度与按账号剔除管控"

	RouteOverview     = "/smooth-quota/overview"
	RouteConfig       = "/smooth-quota/config"
	RouteReconcile    = "/smooth-quota/reconcile"
	RouteForceEnable  = "/smooth-quota/accounts/force-enable"
	RouteExclude      = "/smooth-quota/accounts/exclude"
	RouteRefreshQuota = "/smooth-quota/accounts/refresh-quota"
	RouteRestoreAll   = "/smooth-quota/accounts/restore-all"
	ResourceUIPath    = "/ui"
)

// Dependencies bridges management handlers to the plugin runtime.
type Dependencies struct {
	Host            hostclient.Client
	Store           *state.Store
	GetRuntimeCfg   func() config.RuntimeConfig
	EnsureStatePath func(auths []pluginapi.HostAuthFileEntry)
	Reconcile       func(callbackID string) (*ReconcileOutcome, error)
	Now             func() time.Time
	WeekdayFn       func(int64) int
}

type ReconcileOutcome struct {
	ExecutedAtMS int64                  `json:"executedAtMs"`
	Summary      state.ReconcileSummary `json:"summary"`
}

// Handler serves CPA Management API routes and the embedded Resource UI page.
type Handler struct {
	deps Dependencies
}

func NewHandler(deps Dependencies) *Handler {
	if deps.Now == nil {
		deps.Now = time.Now
	}
	if deps.WeekdayFn == nil {
		deps.WeekdayFn = pacing.LocalWeekdayIndex
	}
	return &Handler{deps: deps}
}

type RegistrationRoute struct {
	Method string `json:"Method"`
	Path   string `json:"Path"`
}

type RegistrationResource struct {
	Path        string `json:"Path"`
	Menu        string `json:"Menu"`
	Description string `json:"Description"`
}

type RegistrationResponse struct {
	Routes    []RegistrationRoute    `json:"routes,omitempty"`
	Resources []RegistrationResource `json:"resources,omitempty"`
}

func (h *Handler) Registration() RegistrationResponse {
	return RegistrationResponse{
		Routes: []RegistrationRoute{
			{Method: http.MethodGet, Path: RouteOverview},
			{Method: http.MethodPost, Path: RouteConfig},
			{Method: http.MethodPost, Path: RouteReconcile},
			{Method: http.MethodPost, Path: RouteForceEnable},
			{Method: http.MethodPost, Path: RouteExclude},
			{Method: http.MethodPost, Path: RouteRefreshQuota},
			{Method: http.MethodPost, Path: RouteRestoreAll},
		},
		Resources: []RegistrationResource{
			{
				Path:        ResourceUIPath,
				Menu:        MenuLabel,
				Description: MenuDescription,
			},
		},
	}
}

func (h *Handler) Handle(req pluginapi.ManagementRequest, callbackID string) pluginapi.ManagementResponse {
	if len(req.Body) > MaxBodyBytes {
		return errorResponse(http.StatusRequestEntityTooLarge, "body_too_large", "请求正文超过 256KB 限制")
	}

	method := strings.ToUpper(strings.TrimSpace(req.Method))
	path := normalizeRequestPath(req.Path)

	// Embedded Resource UI page
	if method == http.MethodGet && (path == ResourceUIPath || strings.HasSuffix(path, "/ui")) {
		return h.serveUI()
	}

	switch {
	case method == http.MethodGet && path == RouteOverview:
		return h.handleOverview()
	case method == http.MethodPost && path == RouteConfig:
		return h.handleSaveConfig(req.Body, callbackID)
	case method == http.MethodPost && path == RouteReconcile:
		return h.handleReconcile(callbackID)
	case method == http.MethodPost && path == RouteForceEnable:
		return h.handleForceEnable(req.Body, callbackID)
	case method == http.MethodPost && path == RouteExclude:
		return h.handleSetExcluded(req.Body)
	case method == http.MethodPost && path == RouteRefreshQuota:
		return h.handleRefreshQuota(req.Body, callbackID)
	case method == http.MethodPost && path == RouteRestoreAll:
		return h.handleRestoreAll(req.Body, callbackID)
	default:
		return errorResponse(http.StatusNotFound, "not_found", "未找到插件管理接口: "+path)
	}
}

func normalizeRequestPath(raw string) string {
	p := strings.TrimSpace(raw)
	if p == "" {
		return "/"
	}
	if !strings.HasPrefix(p, "/") {
		p = "/" + p
	}
	if strings.HasPrefix(p, "/v0/management/") {
		p = strings.TrimPrefix(p, "/v0/management")
	} else if strings.HasPrefix(p, "/v8/management/") {
		p = strings.TrimPrefix(p, "/v8/management")
	}
	if len(p) > 1 {
		p = strings.TrimRight(p, "/")
	}
	return p
}

func (h *Handler) serveUI() pluginapi.ManagementResponse {
	page := web.BundledHTML()
	return pluginapi.ManagementResponse{
		StatusCode: http.StatusOK,
		Headers: http.Header{
			"Content-Type":  []string{"text/html; charset=utf-8"},
			"Cache-Control": []string{"no-store"},
		},
		Body: []byte(page),
	}
}

type OverviewResponse struct {
	NowMS                int64                  `json:"nowMs"`
	Config               config.PacerConfig     `json:"config"`
	HasPolicyOverride    bool                   `json:"hasPolicyOverride"`
	StateFile            string                 `json:"stateFile"`
	LastReconcileAtMS    *int64                 `json:"lastReconcileAtMs,omitempty"`
	LastReconcileSummary *state.ReconcileSummary `json:"lastReconcileSummary,omitempty"`
	ExcludedAccountIDs   []string               `json:"excludedAccountIds"`
	Counts               OverviewCounts         `json:"counts"`
	Accounts             []AccountOverviewItem  `json:"accounts"`
}

type OverviewCounts struct {
	Total           int `json:"total"`
	Active          int `json:"active"`
	PausedByPlugin  int `json:"pausedByPlugin"`
	Boosted         int `json:"boosted"`
	Excluded        int `json:"excluded"`
	DisabledByAdmin int `json:"disabledByAdmin"`
	NoWeeklyQuota   int `json:"noWeeklyQuota"`
}

type AccountOverviewItem struct {
	AccountID      string            `json:"accountId"`
	AuthIndex      string            `json:"authIndex,omitempty"`
	Name           string            `json:"name"`
	Email          string            `json:"email,omitempty"`
	Priority       int               `json:"priority"`
	Note           string            `json:"note,omitempty"`
	RuntimeOnly    bool              `json:"runtimeOnly"`
	HostEnabled    bool              `json:"hostEnabled"`
	Excluded       bool              `json:"excluded"`
	Status         string            `json:"status"`
	WeeklyWindow   *WeeklyWindowView `json:"weeklyWindow,omitempty"`
	Slot           *SlotBudgetView   `json:"slot,omitempty"`
	PausedAtMS     *int64            `json:"pausedAtMs,omitempty"`
	PauseReason    string            `json:"pauseReason,omitempty"`
	NextResumeAtMS *int64            `json:"nextResumeAtMs,omitempty"`
}

type WeeklyWindowView struct {
	Key          string  `json:"key"`
	Label        string  `json:"label"`
	UsedPercent  float64 `json:"usedPercent"`
	ResetAtMS    int64   `json:"resetAtMs"`
	LimitReached bool    `json:"limitReached"`
	ObservedAtMS *int64  `json:"observedAtMs,omitempty"`
	CycleExpired bool    `json:"cycleExpired"`
}

type SlotBudgetView struct {
	SlotNumber             int     `json:"slotNumber"`
	SlotStartMS            int64   `json:"slotStartMs"`
	SlotEndMS              int64   `json:"slotEndMs"`
	WeekdayIndex           int     `json:"weekdayIndex"`
	WeekdayWeight          float64 `json:"weekdayWeight"`
	BaselineUsedPercent    float64 `json:"baselineUsedPercent"`
	BaseAllowancePercent   float64 `json:"baseAllowancePercent"`
	GrantStepPercent       float64 `json:"grantStepPercent"`
	ManualGrants           uint32  `json:"manualGrants"`
	StopThresholdPercent   float64 `json:"stopThresholdPercent"`
	RemainingInSlotPercent float64 `json:"remainingInSlotPercent"`
}

func (h *Handler) handleOverview() pluginapi.ManagementResponse {
	nowMS := h.deps.Now().UnixMilli()
	allAuths, err := h.deps.Host.ListAuthFiles()
	if err != nil {
		return errorResponse(http.StatusBadGateway, "host_auth_list_failed", "读取 CPA 凭证列表失败: "+err.Error())
	}
	if h.deps.EnsureStatePath != nil {
		h.deps.EnsureStatePath(allAuths)
	}

	codexAuths := make([]pluginapi.HostAuthFileEntry, 0, len(allAuths))
	for _, entry := range allAuths {
		if hostclient.IsCodexAuth(entry) {
			codexAuths = append(codexAuths, entry)
		}
	}

	snap := h.deps.Store.Snapshot()
	baseCfg := h.deps.GetRuntimeCfg().Policy
	effective := snap.EffectiveConfig(baseCfg)

	counts := OverviewCounts{Total: len(codexAuths)}
	items := make([]AccountOverviewItem, 0, len(codexAuths))

	for _, entry := range codexAuths {
		accountID := hostclient.CanonicalAccountID(entry)
		hostEnabled := !entry.Disabled && !strings.EqualFold(entry.Status, "disabled")
		excluded := snap.IsAccountExcluded(accountID)

		rec := snap.Accounts[accountID]
		if rec == nil {
			rec = &pacing.AccountRecord{}
		}

		// Project live slot/resume state at nowMS on a copy so UI never shows stale expired pauses.
		projected := rec.Clone()
		if !excluded && hostEnabled {
			pacing.EvaluateAccount(effective, projected, projected.LastWindow, projected.LastObservedAtMS, nowMS, h.deps.WeekdayFn)
		}

		var weeklyView *WeeklyWindowView
		var slotView *SlotBudgetView
		if win := projected.LastWindow; win != nil {
			slot, active := pacing.ComputeCyclePosition(win.ResetAtMS, nowMS)
			weeklyView = &WeeklyWindowView{
				Key:          win.Key,
				Label:        win.Label,
				UsedPercent:  pacing.Round2(win.UsedPercent),
				ResetAtMS:    win.ResetAtMS,
				LimitReached: win.LimitReached,
				ObservedAtMS: projected.LastObservedAtMS,
				CycleExpired: !active,
			}
			if active {
				sameSlot := projected.CycleResetAtMS != nil && *projected.CycleResetAtMS == slot.ResetAtMS &&
					projected.SlotIndex != nil && *projected.SlotIndex == slot.SlotIndex
				baseline := win.UsedPercent
				var grants uint32
				if sameSlot {
					if projected.BaselineUsedPercent != nil {
						baseline = math.Min(*projected.BaselineUsedPercent, win.UsedPercent)
					}
					grants = projected.ManualGrants
				}
				budget := pacing.ComputeSlotBudget(effective, slot, baseline, grants, h.deps.WeekdayFn)
				remaining := math.Max(0.0, budget.StopThresholdPercent-win.UsedPercent)
				slotView = &SlotBudgetView{
					SlotNumber:             slot.SlotIndex + 1,
					SlotStartMS:            slot.SlotStartMS,
					SlotEndMS:              slot.SlotEndMS,
					WeekdayIndex:           budget.WeekdayIndex,
					WeekdayWeight:          budget.WeekdayWeight,
					BaselineUsedPercent:    pacing.Round2(baseline),
					BaseAllowancePercent:   budget.BaseAllowancePercent,
					GrantStepPercent:       budget.GrantStepPercent,
					ManualGrants:           grants,
					StopThresholdPercent:   budget.StopThresholdPercent,
					RemainingInSlotPercent: pacing.Round2(remaining),
				}
			}
		}

		var status string
		switch {
		case excluded:
			counts.Excluded++
			status = "excluded"
		case !hostEnabled:
			counts.DisabledByAdmin++
			status = "disabled_by_admin"
		case projected.PausedByPlugin:
			counts.PausedByPlugin++
			status = "paused_by_plugin"
		case weeklyView == nil:
			counts.NoWeeklyQuota++
			status = "no_weekly_quota"
		case slotView != nil && slotView.ManualGrants > 0:
			counts.Boosted++
			counts.Active++
			status = "boosted"
		default:
			counts.Active++
			status = "active"
		}

		displayName := strings.TrimSpace(entry.Label)
		if displayName == "" {
			displayName = strings.TrimSpace(entry.Name)
		}
		if displayName == "" {
			displayName = accountID
		}

		items = append(items, AccountOverviewItem{
			AccountID:      accountID,
			AuthIndex:      entry.AuthIndex,
			Name:           displayName,
			Email:          entry.Email,
			Priority:       entry.Priority,
			Note:           entry.Note,
			RuntimeOnly:    entry.RuntimeOnly,
			HostEnabled:    hostEnabled,
			Excluded:       excluded,
			Status:         status,
			WeeklyWindow:   weeklyView,
			Slot:           slotView,
			PausedAtMS:     projected.PausedAtMS,
			PauseReason:    projected.PauseReason,
			NextResumeAtMS: projected.NextResumeAtMS,
		})
	}

	sort.Slice(items, func(i, j int) bool {
		ri, rj := statusSortRank(items[i].Status), statusSortRank(items[j].Status)
		if ri != rj {
			return ri < rj
		}
		if items[i].Name != items[j].Name {
			return items[i].Name < items[j].Name
		}
		return items[i].AccountID < items[j].AccountID
	})

	return jsonResponse(http.StatusOK, OverviewResponse{
		NowMS:                nowMS,
		Config:               effective,
		HasPolicyOverride:    snap.PolicyOverride != nil,
		StateFile:            h.deps.Store.Path(),
		LastReconcileAtMS:    snap.LastReconcileAtMS,
		LastReconcileSummary: snap.LastReconcileSummary,
		ExcludedAccountIDs:   snap.ExcludedAccountIDs,
		Counts:               counts,
		Accounts:             items,
	})
}

func statusSortRank(status string) int {
	switch status {
	case "paused_by_plugin":
		return 0
	case "boosted":
		return 1
	case "active":
		return 2
	case "no_weekly_quota":
		return 3
	case "excluded":
		return 4
	case "disabled_by_admin":
		return 5
	default:
		return 6
	}
}

type saveConfigRequest struct {
	ResetToDefault bool            `json:"resetToDefault"`
	Config         json.RawMessage `json:"config"`
	ReconcileNow   *bool           `json:"reconcileNow"`
}

func (h *Handler) handleSaveConfig(body []byte, callbackID string) pluginapi.ManagementResponse {
	var req saveConfigRequest
	if err := json.Unmarshal(body, &req); err != nil {
		return errorResponse(http.StatusBadRequest, "invalid_json", "配置请求 JSON 无效: "+err.Error())
	}

	var parsedCfg *config.PacerConfig
	if !req.ResetToDefault {
		if len(strings.TrimSpace(string(req.Config))) == 0 || strings.TrimSpace(string(req.Config)) == "null" {
			return errorResponse(http.StatusBadRequest, "missing_config", "缺少 config 字段")
		}
		cfg, err := config.ParsePacerJSON(req.Config)
		if err != nil {
			return errorResponse(http.StatusBadRequest, "invalid_config", err.Error())
		}
		parsedCfg = &cfg
	}

	if err := h.deps.Store.Update(true, func(s *state.PacerState) error {
		if req.ResetToDefault {
			s.PolicyOverride = nil
		} else {
			s.PolicyOverride = parsedCfg
		}
		return nil
	}); err != nil {
		return errorResponse(http.StatusInternalServerError, "state_save_failed", err.Error())
	}

	reconcileNow := req.ReconcileNow == nil || *req.ReconcileNow
	var outcome *ReconcileOutcome
	if reconcileNow && h.deps.Reconcile != nil {
		var err error
		outcome, err = h.deps.Reconcile(callbackID)
		if err != nil {
			return errorResponse(http.StatusInternalServerError, "reconcile_failed", err.Error())
		}
	}

	snap := h.deps.Store.Snapshot()
	effective := snap.EffectiveConfig(h.deps.GetRuntimeCfg().Policy)
	return jsonResponse(http.StatusOK, map[string]any{
		"config":            effective,
		"hasPolicyOverride": snap.PolicyOverride != nil,
		"reconcile":         outcome,
	})
}

func (h *Handler) handleReconcile(callbackID string) pluginapi.ManagementResponse {
	if h.deps.Reconcile == nil {
		return errorResponse(http.StatusInternalServerError, "reconcile_unavailable", "对账引擎未初始化")
	}
	outcome, err := h.deps.Reconcile(callbackID)
	if err != nil {
		return errorResponse(http.StatusBadGateway, "reconcile_failed", err.Error())
	}
	return jsonResponse(http.StatusOK, outcome)
}

type forceEnableRequest struct {
	AccountID string `json:"accountId"`
}

func (h *Handler) handleForceEnable(body []byte, callbackID string) pluginapi.ManagementResponse {
	var req forceEnableRequest
	if err := json.Unmarshal(body, &req); err != nil {
		return errorResponse(http.StatusBadRequest, "invalid_json", "请求 JSON 无效: "+err.Error())
	}
	accountID := strings.TrimSpace(req.AccountID)
	if accountID == "" {
		return errorResponse(http.StatusBadRequest, "missing_account_id", "accountId 不能为空")
	}

	nowMS := h.deps.Now().UnixMilli()
	baseCfg := h.deps.GetRuntimeCfg().Policy

	var (
		manualGrants uint32
		newThreshold *float64
		grantStep    *float64
	)

	err := h.deps.Store.Update(true, func(s *state.PacerState) error {
		effective := s.EffectiveConfig(baseCfg)
		rec := s.EnsureAccount(accountID)
		rec.PausedByPlugin = false
		rec.PausedAtMS = nil
		rec.PauseReason = ""

		if win := rec.LastWindow; win != nil {
			if slot, active := pacing.ComputeCyclePosition(win.ResetAtMS, nowMS); active {
				sameSlot := rec.CycleResetAtMS != nil && *rec.CycleResetAtMS == slot.ResetAtMS &&
					rec.SlotIndex != nil && *rec.SlotIndex == slot.SlotIndex
				if !sameSlot {
					resetCopy := slot.ResetAtMS
					idxCopy := slot.SlotIndex
					startCopy := slot.SlotStartMS
					endCopy := slot.SlotEndMS
					baseCopy := win.UsedPercent
					rec.CycleResetAtMS = &resetCopy
					rec.SlotIndex = &idxCopy
					rec.SlotStartMS = &startCopy
					rec.SlotEndMS = &endCopy
					rec.BaselineUsedPercent = &baseCopy
					rec.ManualGrants = 0
				}
				if rec.BaselineUsedPercent == nil {
					baseCopy := win.UsedPercent
					rec.BaselineUsedPercent = &baseCopy
				}
				baseline := *rec.BaselineUsedPercent

				rec.ManualGrants++
				budget := pacing.ComputeSlotBudget(effective, slot, baseline, rec.ManualGrants, h.deps.WeekdayFn)
				for budget.StopThresholdPercent <= win.UsedPercent+0.1 &&
					budget.StopThresholdPercent < 100.0 &&
					rec.ManualGrants < 20 {
					rec.ManualGrants++
					budget = pacing.ComputeSlotBudget(effective, slot, baseline, rec.ManualGrants, h.deps.WeekdayFn)
				}
				tVal := budget.StopThresholdPercent
				gVal := budget.GrantStepPercent
				newThreshold = &tVal
				grantStep = &gVal
			} else {
				rec.ManualGrants++
			}
		} else {
			rec.ManualGrants++
		}
		manualGrants = rec.ManualGrants
		return nil
	})
	if err != nil {
		return errorResponse(http.StatusInternalServerError, "state_save_failed", err.Error())
	}

	h.deps.Host.Log(callbackID, "info", "smooth_quota.force_enable", map[string]any{
		"account_id":             accountID,
		"manual_grants":          manualGrants,
		"stop_threshold_percent": newThreshold,
	})

	return jsonResponse(http.StatusOK, map[string]any{
		"accountId":            accountID,
		"manualGrants":         manualGrants,
		"stopThresholdPercent": newThreshold,
		"grantStepPercent":     grantStep,
	})
}

type setExcludedRequest struct {
	AccountID string `json:"accountId"`
	Excluded  bool   `json:"excluded"`
}

func (h *Handler) handleSetExcluded(body []byte) pluginapi.ManagementResponse {
	var req setExcludedRequest
	if err := json.Unmarshal(body, &req); err != nil {
		return errorResponse(http.StatusBadRequest, "invalid_json", "请求 JSON 无效: "+err.Error())
	}
	accountID := strings.TrimSpace(req.AccountID)
	if accountID == "" {
		return errorResponse(http.StatusBadRequest, "missing_account_id", "accountId 不能为空")
	}

	var excludedIDs []string
	var resumed bool
	err := h.deps.Store.Update(true, func(s *state.PacerState) error {
		s.SetAccountExcluded(accountID, req.Excluded)
		if req.Excluded {
			if rec, ok := s.Accounts[accountID]; ok && rec != nil && rec.PausedByPlugin {
				rec.PausedByPlugin = false
				rec.PausedAtMS = nil
				rec.PauseReason = ""
				resumed = true
			}
		}
		excludedIDs = append([]string{}, s.ExcludedAccountIDs...)
		return nil
	})
	if err != nil {
		return errorResponse(http.StatusInternalServerError, "state_save_failed", err.Error())
	}

	return jsonResponse(http.StatusOK, map[string]any{
		"accountId":          accountID,
		"excluded":           req.Excluded,
		"resumed":            resumed,
		"excludedAccountIds": excludedIDs,
	})
}

type refreshQuotaRequest struct {
	AccountID string `json:"accountId"`
}

func (h *Handler) handleRefreshQuota(body []byte, callbackID string) pluginapi.ManagementResponse {
	var req refreshQuotaRequest
	if err := json.Unmarshal(body, &req); err != nil {
		return errorResponse(http.StatusBadRequest, "invalid_json", "请求 JSON 无效: "+err.Error())
	}
	accountID := strings.TrimSpace(req.AccountID)
	if accountID == "" {
		return errorResponse(http.StatusBadRequest, "missing_account_id", "accountId 不能为空")
	}

	allAuths, err := h.deps.Host.ListAuthFiles()
	if err != nil {
		return errorResponse(http.StatusBadGateway, "host_auth_list_failed", "读取 CPA 凭证列表失败: "+err.Error())
	}

	var target *pluginapi.HostAuthFileEntry
	for i := range allAuths {
		if !hostclient.IsCodexAuth(allAuths[i]) {
			continue
		}
		if hostclient.CanonicalAccountID(allAuths[i]) == accountID || allAuths[i].AuthIndex == accountID {
			target = &allAuths[i]
			break
		}
	}
	if target == nil {
		return errorResponse(http.StatusNotFound, "account_not_found", "未找到对应的 Codex 凭证: "+accountID)
	}
	if target.RuntimeOnly || strings.TrimSpace(target.AuthIndex) == "" {
		return errorResponse(http.StatusBadRequest, "runtime_only_unsupported", "该凭证为内存凭证，不支持主动上游刷新，仅支持被动响应头观测")
	}

	authFile, err := h.deps.Host.GetAuthFile(target.AuthIndex)
	if err != nil {
		return errorResponse(http.StatusBadGateway, "host_auth_get_failed", "读取凭证文件失败: "+err.Error())
	}
	creds, err := quota.ExtractCodexAuthCredentials(authFile.JSON)
	if err != nil {
		return errorResponse(http.StatusBadRequest, "invalid_credentials", err.Error())
	}

	endpoint := strings.TrimSpace(h.deps.GetRuntimeCfg().UsageEndpoint)
	if endpoint == "" {
		endpoint = config.DefaultUsageEndpoint
	}
	headers := http.Header{
		"Authorization": []string{"Bearer " + creds.AccessToken},
		"Accept":        []string{"application/json"},
		"User-Agent":    []string{"codex_cli_rs"},
	}
	if creds.AccountID != "" {
		headers.Set("ChatGPT-Account-Id", creds.AccountID)
	}

	httpResp, err := h.deps.Host.HTTPDo(callbackID, pluginapi.HTTPRequest{
		Method:  http.MethodGet,
		URL:     endpoint,
		Headers: headers,
	})
	if err != nil {
		return errorResponse(http.StatusBadGateway, "upstream_refresh_failed", "请求 Codex 上游额度接口失败: "+err.Error())
	}
	if httpResp.StatusCode < 200 || httpResp.StatusCode >= 300 {
		snippet := strings.TrimSpace(string(httpResp.Body))
		if len(snippet) > 200 {
			snippet = snippet[:200]
		}
		return errorResponse(http.StatusBadGateway, "upstream_http_error", fmt.Sprintf("Codex 上游额度接口返回 HTTP %d: %s", httpResp.StatusCode, snippet))
	}

	nowMS := h.deps.Now().UnixMilli()
	win, ok := quota.ExtractCodexWeeklyWindowFromHeaders(httpResp.Headers, nowMS)
	if !ok {
		var errParse error
		win, errParse = quota.ParseCodexUsageJSON(httpResp.Body, nowMS)
		if errParse != nil {
			return errorResponse(http.StatusBadGateway, "parse_usage_failed", errParse.Error())
		}
	}

	canonicalID := hostclient.CanonicalAccountID(*target)
	baseCfg := h.deps.GetRuntimeCfg().Policy
	var outcome pacing.EvaluationOutcome
	err = h.deps.Store.Update(true, func(s *state.PacerState) error {
		rec := s.EnsureAccount(canonicalID)
		if s.IsAccountExcluded(canonicalID) {
			rec.LastWindow = win
			obs := nowMS
			used := win.UsedPercent
			rec.LastObservedAtMS = &obs
			rec.LastUsedPercent = &used
			rec.WindowKey = win.Key
			return nil
		}
		effective := s.EffectiveConfig(baseCfg)
		obs := nowMS
		outcome = pacing.EvaluateAccount(effective, rec, win, &obs, nowMS, h.deps.WeekdayFn)
		return nil
	})
	if err != nil {
		return errorResponse(http.StatusInternalServerError, "state_save_failed", err.Error())
	}

	return jsonResponse(http.StatusOK, map[string]any{
		"accountId":    canonicalID,
		"observedAtMs": nowMS,
		"weeklyWindow": win,
		"action":       actionName(outcome.Action),
		"reason":       outcome.Reason,
	})
}

type restoreAllRequest struct {
	DisablePacing *bool `json:"disablePacing"`
}

func (h *Handler) handleRestoreAll(body []byte, callbackID string) pluginapi.ManagementResponse {
	disablePacing := true
	if len(strings.TrimSpace(string(body))) > 0 {
		var req restoreAllRequest
		if err := json.Unmarshal(body, &req); err != nil {
			return errorResponse(http.StatusBadRequest, "invalid_json", "请求 JSON 无效: "+err.Error())
		}
		if req.DisablePacing != nil {
			disablePacing = *req.DisablePacing
		}
	}

	baseCfg := h.deps.GetRuntimeCfg().Policy
	var restoredIDs []string
	err := h.deps.Store.Update(true, func(s *state.PacerState) error {
		for id, rec := range s.Accounts {
			if rec != nil && rec.PausedByPlugin {
				rec.PausedByPlugin = false
				rec.PausedAtMS = nil
				rec.PauseReason = ""
				restoredIDs = append(restoredIDs, id)
			}
		}
		sort.Strings(restoredIDs)
		if disablePacing {
			next := s.EffectiveConfig(baseCfg)
			next.Enabled = false
			s.PolicyOverride = &next
		}
		return nil
	})
	if err != nil {
		return errorResponse(http.StatusInternalServerError, "state_save_failed", err.Error())
	}

	h.deps.Host.Log(callbackID, "info", "smooth_quota.restore_all", map[string]any{
		"restored_count": len(restoredIDs),
		"disable_pacing": disablePacing,
	})

	return jsonResponse(http.StatusOK, map[string]any{
		"restoredCount":      len(restoredIDs),
		"restoredAccountIds": restoredIDs,
		"pacingDisabled":     disablePacing,
	})
}

func actionName(a pacing.AccountAction) string {
	switch a {
	case pacing.ActionPause:
		return "pause"
	case pacing.ActionResume:
		return "resume"
	default:
		return "none"
	}
}

func jsonResponse(status int, payload any) pluginapi.ManagementResponse {
	raw, err := json.Marshal(payload)
	if err != nil {
		return errorResponse(http.StatusInternalServerError, "encode_error", err.Error())
	}
	return pluginapi.ManagementResponse{
		StatusCode: status,
		Headers: http.Header{
			"Content-Type":  []string{"application/json; charset=utf-8"},
			"Cache-Control": []string{"no-store"},
		},
		Body: raw,
	}
}

func errorResponse(status int, code, message string) pluginapi.ManagementResponse {
	raw, _ := json.Marshal(map[string]any{
		"error": map[string]any{
			"code":    code,
			"message": message,
		},
	})
	return pluginapi.ManagementResponse{
		StatusCode: status,
		Headers: http.Header{
			"Content-Type":  []string{"application/json; charset=utf-8"},
			"Cache-Control": []string{"no-store"},
		},
		Body: raw,
	}
}
