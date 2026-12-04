package pacing

import (
	"math"
	"testing"

	"github.com/SuperMalow/smooth-quota-cpa/internal/config"
)

func sampleWindow(usedPercent float64, resetAtMS int64) *WeeklyWindow {
	return &WeeklyWindow{
		Key:           "weekly",
		Label:         "Weekly",
		WindowSeconds: 604_800,
		UsedPercent:   usedPercent,
		ResetAtMS:     resetAtMS,
		LimitReached:  false,
	}
}

// Fixed mapping: slot 0 = Mon (0), slot 1 = Tue (1), ..., slot 6 = Sun (6).
func monToSunFrom(cycleStartMS int64) func(int64) int {
	return func(tsMS int64) int {
		diff := tsMS - cycleStartMS
		if diff < 0 {
			diff = 0
		}
		return int((diff / DayMS) % 7)
	}
}

func TestCycleSlotsAlignBackwardsFromResetAtMS(t *testing.T) {
	resetAtMS := int64(1_760_000_000_000)
	cycleStart := resetAtMS - WeekMS

	slot0, ok := ComputeCyclePosition(resetAtMS, cycleStart+1_000)
	if !ok {
		t.Fatalf("expected active slot 0")
	}
	if slot0.SlotIndex != 0 || slot0.SlotStartMS != cycleStart || slot0.SlotEndMS != cycleStart+DayMS {
		t.Fatalf("unexpected slot 0: %+v", slot0)
	}

	slot6, ok := ComputeCyclePosition(resetAtMS, resetAtMS-60_000)
	if !ok {
		t.Fatalf("expected active slot 6")
	}
	if slot6.SlotIndex != 6 || slot6.SlotEndMS != resetAtMS {
		t.Fatalf("unexpected slot 6: %+v", slot6)
	}

	if _, ok := ComputeCyclePosition(resetAtMS, resetAtMS); ok {
		t.Fatalf("expected expired at exact resetAtMS")
	}
}

func TestSevenDayModeDistributesPausesAndResumesNextSlot(t *testing.T) {
	resetAtMS := int64(2_000_000_000_000)
	cycleStart := resetAtMS - WeekMS
	cfg := config.DefaultPacerConfig()
	cfg.Mode = config.ModeSevenDay
	cfg.WeeklyCapPercent = 98.0
	cfg.DailyHardCapPercent = 25.0

	rec := &AccountRecord{}

	// Slot 0 start (0% used) -> threshold = 98 / 7 = 14.0%
	t0 := cycleStart + 3_600_000
	out0 := EvaluateAccount(cfg, rec, sampleWindow(0.0, resetAtMS), &t0, t0, monToSunFrom(cycleStart))
	if out0.Action != ActionNone || out0.Budget == nil || out0.Budget.StopThresholdPercent != 14.0 {
		t.Fatalf("unexpected slot 0 start outcome: %+v", out0)
	}

	// Same slot consumed to 14.5% -> triggers Pause
	t1 := cycleStart + 6*3_600_000
	w1 := sampleWindow(14.5, resetAtMS)
	out1 := EvaluateAccount(cfg, rec, w1, &t1, t1, monToSunFrom(cycleStart))
	if out1.Action != ActionPause || !rec.PausedByPlugin {
		t.Fatalf("expected pause at 14.5%%, got %+v (paused=%v)", out1, rec.PausedByPlugin)
	}

	// Next 24h slot with cached 14.5% snapshot -> auto Resume immediately
	t2 := cycleStart + DayMS + 60_000
	out2 := EvaluateAccount(cfg, rec, w1, &t1, t2, monToSunFrom(cycleStart))
	if out2.Action != ActionResume || rec.PausedByPlugin {
		t.Fatalf("expected auto resume in slot 1, got %+v (paused=%v)", out2, rec.PausedByPlugin)
	}
	// Remaining = 98 - 14.5 = 83.5 across 6 days = 13.92 -> threshold = 28.42
	if math.Abs(out2.Budget.StopThresholdPercent-28.42) > 0.02 {
		t.Fatalf("expected threshold ~28.42, got %.2f", out2.Budget.StopThresholdPercent)
	}
}

func TestSixDayAndFiveDayWeightWorkdaysHigherThanWeekends(t *testing.T) {
	resetAtMS := int64(2_000_000_000_000)
	cycleStart := resetAtMS - WeekMS
	slotMon, ok := ComputeCyclePosition(resetAtMS, cycleStart+1_000)
	if !ok {
		t.Fatalf("expected active slotMon")
	}
	slotSat, ok := ComputeCyclePosition(resetAtMS, cycleStart+5*DayMS+1_000)
	if !ok {
		t.Fatalf("expected active slotSat")
	}

	cfg6 := config.DefaultPacerConfig()
	cfg6.Mode = config.ModeSixDay
	cfg6.WeeklyCapPercent = 95.0
	cfg6.DailyHardCapPercent = 30.0
	monBudget := ComputeSlotBudget(cfg6, slotMon, 0.0, 0, monToSunFrom(cycleStart))
	satBudget := ComputeSlotBudget(cfg6, slotSat, 85.0, 0, monToSunFrom(cycleStart))
	if math.Abs(monBudget.BaseAllowancePercent-17.27) > 0.05 {
		t.Fatalf("expected mon ~17.27, got %.2f", monBudget.BaseAllowancePercent)
	}
	if satBudget.WeekdayWeight != 0.5 || satBudget.BaseAllowancePercent != 10.0 {
		t.Fatalf("unexpected sat budget: %+v", satBudget)
	}

	cfg5 := config.DefaultPacerConfig()
	cfg5.Mode = config.ModeFiveDay
	cfg5.WeeklyCapPercent = 95.0
	cfg5.DailyHardCapPercent = 25.0
	mon5 := ComputeSlotBudget(cfg5, slotMon, 0.0, 0, monToSunFrom(cycleStart))
	if math.Abs(mon5.BaseAllowancePercent-19.0) > 0.05 {
		t.Fatalf("expected 5d mon ~19.0, got %.2f", mon5.BaseAllowancePercent)
	}
}

func TestCustomModeRestDayAndManualGrants(t *testing.T) {
	resetAtMS := int64(2_000_000_000_000)
	cycleStart := resetAtMS - WeekMS
	cfg := config.DefaultPacerConfig()
	cfg.Mode = config.ModeCustom
	cfg.WeeklyCapPercent = 95.0
	cfg.DailyHardCapPercent = 25.0
	cfg.CustomTargetDays = 7
	cfg.CustomWeights = [7]float64{1, 1, 1, 1, 1, 0, 0}

	slotSat, ok := ComputeCyclePosition(resetAtMS, cycleStart+5*DayMS+1_000)
	if !ok {
		t.Fatalf("expected active slotSat")
	}

	restBudget := ComputeSlotBudget(cfg, slotSat, 50.0, 0, monToSunFrom(cycleStart))
	if restBudget.BaseAllowancePercent != 0.0 || restBudget.StopThresholdPercent != 50.0 {
		t.Fatalf("expected rest day 0 allowance, got %+v", restBudget)
	}

	boosted1 := ComputeSlotBudget(cfg, slotSat, 50.0, 1, monToSunFrom(cycleStart))
	if boosted1.GrantStepPercent <= 10.0 || boosted1.StopThresholdPercent <= 60.0 {
		t.Fatalf("expected fallback grant step on rest day, got %+v", boosted1)
	}

	boosted2 := ComputeSlotBudget(cfg, slotSat, 50.0, 2, monToSunFrom(cycleStart))
	if boosted2.StopThresholdPercent <= boosted1.StopThresholdPercent {
		t.Fatalf("expected second grant to stack: %+v vs %+v", boosted1, boosted2)
	}
}

func TestExpiredCycleResumesWithoutRepausingOnStaleSnapshot(t *testing.T) {
	oldResetAtMS := int64(2_000_000_000_000)
	cycleStart := oldResetAtMS - WeekMS
	cfg := config.DefaultPacerConfig()
	slotIdx := 6
	rec := &AccountRecord{
		PausedByPlugin: true,
		CycleResetAtMS: &oldResetAtMS,
		SlotIndex:      &slotIdx,
		ManualGrants:   2,
	}

	now := oldResetAtMS + 120_000
	obs := oldResetAtMS - 600_000
	stale := sampleWindow(96.0, oldResetAtMS)
	out := EvaluateAccount(cfg, rec, stale, &obs, now, monToSunFrom(cycleStart))
	if out.Action != ActionResume || rec.PausedByPlugin || rec.ManualGrants != 0 {
		t.Fatalf("expected expired cycle resume + reset grants, got %+v, rec=%+v", out, rec)
	}
}
