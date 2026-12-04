package pacing

import (
	"fmt"
	"math"
	"time"

	"github.com/SuperMalow/smooth-quota-cpa/internal/config"
)

const (
	DayMS   int64   = 86_400_000
	WeekMS  int64   = 7 * DayMS
	Epsilon float64 = 1e-6

	// OpenAI Codex 7-day weekly window tolerance: 6 days ~ 8 days (covers 604800s).
	MinWeeklyWindowSeconds int64 = 6 * 86_400
	MaxWeeklyWindowSeconds int64 = 8 * 86_400
)

type WeeklyWindow struct {
	Key           string  `json:"key"`
	Label         string  `json:"label"`
	WindowSeconds int64   `json:"windowSeconds"`
	UsedPercent   float64 `json:"usedPercent"`
	ResetAtMS     int64   `json:"resetAtMs"`
	LimitReached  bool    `json:"limitReached"`
}

type SlotBounds struct {
	CycleStartMS int64 `json:"cycleStartMs"`
	ResetAtMS    int64 `json:"resetAtMs"`
	SlotIndex    int   `json:"slotIndex"`
	SlotStartMS  int64 `json:"slotStartMs"`
	SlotEndMS    int64 `json:"slotEndMs"`
}

// MidpointMS returns the midpoint timestamp of this 24h slot used to map to a local weekday.
func (s SlotBounds) MidpointMS() int64 {
	return s.SlotStartMS + DayMS/2
}

type SlotBudget struct {
	WeekdayIndex         int     `json:"weekdayIndex"`
	WeekdayWeight        float64 `json:"weekdayWeight"`
	BaseAllowancePercent float64 `json:"baseAllowancePercent"`
	GrantStepPercent     float64 `json:"grantStepPercent"`
	StopThresholdPercent float64 `json:"stopThresholdPercent"`
}

type AccountAction int

const (
	ActionNone AccountAction = iota
	ActionPause
	ActionResume
)

type AccountRecord struct {
	CycleResetAtMS      *int64        `json:"cycleResetAtMs,omitempty"`
	SlotIndex           *int          `json:"slotIndex,omitempty"`
	SlotStartMS         *int64        `json:"slotStartMs,omitempty"`
	SlotEndMS           *int64        `json:"slotEndMs,omitempty"`
	BaselineUsedPercent *float64      `json:"baselineUsedPercent,omitempty"`
	ManualGrants        uint32        `json:"manualGrants"`
	PausedByPlugin      bool          `json:"pausedByPlugin"`
	PausedAtMS          *int64        `json:"pausedAtMs,omitempty"`
	PauseReason         string        `json:"pauseReason,omitempty"`
	NextResumeAtMS      *int64        `json:"nextResumeAtMs,omitempty"`
	LastObservedAtMS    *int64        `json:"lastObservedAtMs,omitempty"`
	LastUsedPercent     *float64      `json:"lastUsedPercent,omitempty"`
	WindowKey           string        `json:"windowKey,omitempty"`
	LastWindow          *WeeklyWindow `json:"lastWindow,omitempty"`
}

func (r *AccountRecord) Clone() *AccountRecord {
	if r == nil {
		return nil
	}
	cp := *r
	cp.CycleResetAtMS = cloneInt64Ptr(r.CycleResetAtMS)
	cp.SlotIndex = cloneIntPtr(r.SlotIndex)
	cp.SlotStartMS = cloneInt64Ptr(r.SlotStartMS)
	cp.SlotEndMS = cloneInt64Ptr(r.SlotEndMS)
	cp.BaselineUsedPercent = cloneFloat64Ptr(r.BaselineUsedPercent)
	cp.PausedAtMS = cloneInt64Ptr(r.PausedAtMS)
	cp.NextResumeAtMS = cloneInt64Ptr(r.NextResumeAtMS)
	cp.LastObservedAtMS = cloneInt64Ptr(r.LastObservedAtMS)
	cp.LastUsedPercent = cloneFloat64Ptr(r.LastUsedPercent)
	if r.LastWindow != nil {
		w := *r.LastWindow
		cp.LastWindow = &w
	}
	return &cp
}

type EvaluationOutcome struct {
	Action AccountAction
	Reason string
	Budget *SlotBudget
	Slot   *SlotBounds
}

// ComputeCyclePosition derives the 7 consecutive 24-hour slots backwards from resetAtMS.
// Returns (slot, true) when active, or (zero, false) when nowMS >= resetAtMS (cycle expired).
func ComputeCyclePosition(resetAtMS, nowMS int64) (SlotBounds, bool) {
	if resetAtMS <= 0 || nowMS >= resetAtMS {
		return SlotBounds{}, false
	}
	cycleStartMS := resetAtMS - WeekMS
	elapsedMS := nowMS - cycleStartMS
	if elapsedMS < 0 {
		elapsedMS = 0
	}
	slotIndex := int(elapsedMS / DayMS)
	if slotIndex > 6 {
		slotIndex = 6
	}
	slotStartMS := cycleStartMS + int64(slotIndex)*DayMS
	slotEndMS := slotStartMS + DayMS
	return SlotBounds{
		CycleStartMS: cycleStartMS,
		ResetAtMS:    resetAtMS,
		SlotIndex:    slotIndex,
		SlotStartMS:  slotStartMS,
		SlotEndMS:    slotEndMS,
	}, true
}

// LocalWeekdayIndex converts a UTC millisecond timestamp to local weekday index (Mon=0 .. Sun=6).
func LocalWeekdayIndex(timestampMS int64) int {
	t := time.UnixMilli(timestampMS).In(time.Local)
	return weekdayToIndex(t.Weekday())
}

func weekdayToIndex(wd time.Weekday) int {
	switch wd {
	case time.Monday:
		return 0
	case time.Tuesday:
		return 1
	case time.Wednesday:
		return 2
	case time.Thursday:
		return 3
	case time.Friday:
		return 4
	case time.Saturday:
		return 5
	case time.Sunday:
		return 6
	default:
		return 0
	}
}

// ComputeSlotBudget calculates the dynamic weighted allowance, manual +1d grant step,
// and stop threshold for the given slot.
func ComputeSlotBudget(
	cfg config.PacerConfig,
	slot SlotBounds,
	baselineUsedPercent float64,
	manualGrants uint32,
	weekdayFn func(int64) int,
) SlotBudget {
	if weekdayFn == nil {
		weekdayFn = LocalWeekdayIndex
	}
	weights := cfg.EffectiveWeights()
	targetDays := cfg.EffectiveTargetDays()
	if targetDays < 1 {
		targetDays = 1
	}
	if targetDays > 7 {
		targetDays = 7
	}

	weekdayIndex := ((weekdayFn(slot.MidpointMS()) % 7) + 7) % 7
	wCur := math.Max(0.0, weights[weekdayIndex])

	baseline := clamp(baselineUsedPercent, 0.0, 100.0)
	remQuota := math.Max(0.0, cfg.WeeklyCapPercent-baseline)

	var baseAllowance float64
	switch {
	case wCur <= Epsilon:
		baseAllowance = 0.0
	case slot.SlotIndex >= targetDays:
		baseAllowance = math.Min(remQuota, cfg.DailyHardCapPercent)
	default:
		weightSum := 0.0
		for idx := slot.SlotIndex; idx < targetDays; idx++ {
			mid := slot.CycleStartMS + int64(idx)*DayMS + DayMS/2
			dayIdx := ((weekdayFn(mid) % 7) + 7) % 7
			weightSum += math.Max(0.0, weights[dayIdx])
		}
		if weightSum <= Epsilon {
			baseAllowance = 0.0
		} else {
			baseAllowance = math.Min(remQuota*(wCur/weightSum), cfg.DailyHardCapPercent)
		}
	}

	// Step size for manual "Force Enable (+1 day smooth quota)":
	// reuse baseAllowance on normal days; on rest days (weight=0) or tiny allowance,
	// fall back to remaining positive-weight days or weekly average.
	var grantStep float64
	if baseAllowance > 0.5 {
		grantStep = baseAllowance
	} else {
		remainingPositive := 0
		for idx := slot.SlotIndex; idx < 7; idx++ {
			mid := slot.CycleStartMS + int64(idx)*DayMS + DayMS/2
			dayIdx := ((weekdayFn(mid) % 7) + 7) % 7
			if weights[dayIdx] > Epsilon {
				remainingPositive++
			}
		}
		var fallback float64
		if remainingPositive > 0 && remQuota > Epsilon {
			fallback = remQuota / float64(remainingPositive)
		} else {
			fallback = cfg.WeeklyCapPercent / float64(targetDays)
		}
		grantStep = math.Max(1.0, math.Min(fallback, cfg.DailyHardCapPercent))
	}

	rawThreshold := baseline + baseAllowance + float64(manualGrants)*grantStep
	ceiling := cfg.WeeklyCapPercent
	if manualGrants > 0 {
		ceiling = 100.0
	}
	stopThreshold := math.Min(rawThreshold, ceiling)

	return SlotBudget{
		WeekdayIndex:         weekdayIndex,
		WeekdayWeight:        wCur,
		BaseAllowancePercent: Round2(baseAllowance),
		GrantStepPercent:     Round2(grantStep),
		StopThresholdPercent: Round2(stopThreshold),
	}
}

// EvaluateAccount transitions a single managed account's soft-blocking state in place.
//
// Invariants:
// - Entering a new 24h slot or crossing resetAtMS clears the previous baseline & manualGrants
//   and immediately resumes any plugin-paused account.
// - After crossing resetAtMS, a stale snapshot from the previous week NEVER re-pauses the account.
// - When cfg.Enabled is false, no new accounts are paused; already-paused accounts still auto-resume
//   when entering a new slot/cycle (or via explicit RestoreAll / ForceEnable).
func EvaluateAccount(
	cfg config.PacerConfig,
	record *AccountRecord,
	window *WeeklyWindow,
	observedAtMS *int64,
	nowMS int64,
	weekdayFn func(int64) int,
) EvaluationOutcome {
	if weekdayFn == nil {
		weekdayFn = LocalWeekdayIndex
	}
	if record == nil {
		return EvaluationOutcome{Action: ActionNone}
	}

	if window == nil {
		if record.PausedByPlugin && record.NextResumeAtMS != nil && nowMS >= *record.NextResumeAtMS {
			record.PausedByPlugin = false
			record.PausedAtMS = nil
			record.PauseReason = ""
			return EvaluationOutcome{
				Action: ActionResume,
				Reason: "已到达下次恢复时刻，当前无新周限快照，先恢复运行",
			}
		}
		return EvaluationOutcome{Action: ActionNone}
	}

	winCopy := *window
	winCopy.UsedPercent = clamp(winCopy.UsedPercent, 0.0, 100.0)
	record.LastWindow = &winCopy
	if observedAtMS != nil {
		ts := *observedAtMS
		record.LastObservedAtMS = &ts
	}
	usedCopy := winCopy.UsedPercent
	record.LastUsedPercent = &usedCopy
	record.WindowKey = winCopy.Key

	slot, active := ComputeCyclePosition(winCopy.ResetAtMS, nowMS)
	if !active {
		resetCopy := winCopy.ResetAtMS
		record.CycleResetAtMS = &resetCopy
		record.SlotIndex = nil
		record.SlotStartMS = nil
		record.SlotEndMS = nil
		record.BaselineUsedPercent = nil
		record.ManualGrants = 0
		record.NextResumeAtMS = nil

		if record.PausedByPlugin {
			record.PausedByPlugin = false
			record.PausedAtMS = nil
			record.PauseReason = ""
			return EvaluationOutcome{
				Action: ActionResume,
				Reason: "7 天周限周期已重置，恢复账号等待新周期快照",
			}
		}
		return EvaluationOutcome{Action: ActionNone}
	}

	slotChanged := record.CycleResetAtMS == nil || *record.CycleResetAtMS != slot.ResetAtMS ||
		record.SlotIndex == nil || *record.SlotIndex != slot.SlotIndex

	if slotChanged {
		resetCopy := slot.ResetAtMS
		idxCopy := slot.SlotIndex
		startCopy := slot.SlotStartMS
		endCopy := slot.SlotEndMS
		baseCopy := winCopy.UsedPercent
		record.CycleResetAtMS = &resetCopy
		record.SlotIndex = &idxCopy
		record.SlotStartMS = &startCopy
		record.SlotEndMS = &endCopy
		record.ManualGrants = 0
		record.BaselineUsedPercent = &baseCopy
		record.NextResumeAtMS = &endCopy
	} else if record.BaselineUsedPercent == nil {
		baseCopy := winCopy.UsedPercent
		endCopy := slot.SlotEndMS
		record.BaselineUsedPercent = &baseCopy
		record.NextResumeAtMS = &endCopy
	} else if winCopy.UsedPercent+Epsilon < *record.BaselineUsedPercent {
		baseCopy := winCopy.UsedPercent
		record.BaselineUsedPercent = &baseCopy
	}

	baseline := winCopy.UsedPercent
	if record.BaselineUsedPercent != nil {
		baseline = *record.BaselineUsedPercent
	}

	budget := ComputeSlotBudget(cfg, slot, baseline, record.ManualGrants, weekdayFn)
	reachedSlotLimit := winCopy.LimitReached || winCopy.UsedPercent+Epsilon >= budget.StopThresholdPercent

	if record.PausedByPlugin {
		if !reachedSlotLimit {
			record.PausedByPlugin = false
			record.PausedAtMS = nil
			record.PauseReason = ""
			return EvaluationOutcome{
				Action: ActionResume,
				Reason: fmt.Sprintf(
					"进入第 %d/7 槽（当前 %.1f%% < 阈值 %.1f%%），恢复启用",
					slot.SlotIndex+1,
					winCopy.UsedPercent,
					budget.StopThresholdPercent,
				),
				Budget: &budget,
				Slot:   &slot,
			}
		}
		nextResume := slot.SlotEndMS
		if winCopy.LimitReached || winCopy.UsedPercent+Epsilon >= cfg.WeeklyCapPercent {
			nextResume = slot.ResetAtMS
		}
		record.NextResumeAtMS = &nextResume
		return EvaluationOutcome{
			Action: ActionNone,
			Budget: &budget,
			Slot:   &slot,
		}
	}

	if cfg.Enabled && reachedSlotLimit {
		var reason string
		switch {
		case winCopy.LimitReached:
			reason = "上游已标记周限触顶，暂停至周期重置"
		case budget.WeekdayWeight <= Epsilon && record.ManualGrants == 0:
			reason = fmt.Sprintf("今日权重为 0（休眠日），暂停至下一 24h 槽（当前 %.1f%%）", winCopy.UsedPercent)
		case winCopy.UsedPercent+Epsilon >= cfg.WeeklyCapPercent && record.ManualGrants == 0:
			reason = fmt.Sprintf("已达周目标上限 %.1f%%（当前 %.1f%%），暂停至周周期重置", cfg.WeeklyCapPercent, winCopy.UsedPercent)
		default:
			reason = fmt.Sprintf(
				"已达第 %d/7 槽平滑阈值 %.1f%%（当前 %.1f%%，基线 %.1f%%），暂停至下一 24h 槽",
				slot.SlotIndex+1,
				budget.StopThresholdPercent,
				winCopy.UsedPercent,
				baseline,
			)
		}
		nextResume := slot.SlotEndMS
		if winCopy.LimitReached || (winCopy.UsedPercent+Epsilon >= cfg.WeeklyCapPercent && record.ManualGrants == 0) {
			nextResume = slot.ResetAtMS
		}
		nowCopy := nowMS
		record.PausedByPlugin = true
		record.PausedAtMS = &nowCopy
		record.PauseReason = reason
		record.NextResumeAtMS = &nextResume
		return EvaluationOutcome{
			Action: ActionPause,
			Reason: reason,
			Budget: &budget,
			Slot:   &slot,
		}
	}

	return EvaluationOutcome{
		Action: ActionNone,
		Budget: &budget,
		Slot:   &slot,
	}
}

func Round2(v float64) float64 {
	return math.Round(v*100.0) / 100.0
}

func clamp(v, lo, hi float64) float64 {
	if math.IsNaN(v) {
		return lo
	}
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func cloneInt64Ptr(p *int64) *int64 {
	if p == nil {
		return nil
	}
	v := *p
	return &v
}

func cloneIntPtr(p *int) *int {
	if p == nil {
		return nil
	}
	v := *p
	return &v
}

func cloneFloat64Ptr(p *float64) *float64 {
	if p == nil {
		return nil
	}
	v := *p
	return &v
}
