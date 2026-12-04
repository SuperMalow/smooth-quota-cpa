package state

import (
	"path/filepath"
	"testing"

	"github.com/SuperMalow/smooth-quota-cpa/internal/config"
	"github.com/SuperMalow/smooth-quota-cpa/internal/pacing"
)

func TestStoreAtomicPersistenceAndReload(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "state.json")

	st := NewStore(path)
	if err := st.ConfigurePath(path); err != nil {
		t.Fatalf("configure path: %v", err)
	}

	override := config.DefaultPacerConfig()
	override.Mode = config.ModeFiveDay
	override.WeeklyCapPercent = 90.0

	err := st.Update(true, func(s *PacerState) error {
		s.PolicyOverride = &override
		s.SetAccountExcluded("codex-exempt.json", true)
		rec := s.EnsureAccount("codex-a.json")
		rec.PausedByPlugin = true
		rec.ManualGrants = 1
		rec.LastWindow = &pacing.WeeklyWindow{
			Key:           "weekly",
			Label:         "Weekly",
			WindowSeconds: 604_800,
			UsedPercent:   33.2,
			ResetAtMS:     1_760_600_000_000,
		}
		return nil
	})
	if err != nil {
		t.Fatalf("update failed: %v", err)
	}

	reloaded := NewStore(path)
	if err := reloaded.ConfigurePath(path); err != nil {
		t.Fatalf("reload failed: %v", err)
	}
	snap := reloaded.Snapshot()
	if snap.PolicyOverride == nil || snap.PolicyOverride.Mode != config.ModeFiveDay {
		t.Fatalf("expected persisted policy override, got %+v", snap.PolicyOverride)
	}
	if !snap.IsAccountExcluded("codex-exempt.json") {
		t.Fatalf("expected codex-exempt.json to be excluded")
	}
	rec := snap.Accounts["codex-a.json"]
	if rec == nil || !rec.PausedByPlugin || rec.ManualGrants != 1 || rec.LastWindow == nil || rec.LastWindow.UsedPercent != 33.2 {
		t.Fatalf("unexpected reloaded account record: %+v", rec)
	}
}

func TestResolveDefaultStatePathStaysOutsideAuthDir(t *testing.T) {
	p := ResolveDefaultStatePath([]string{"/var/lib/cpa/auths/codex-1.json"})
	expected := filepath.Join("/var/lib/cpa", DefaultStateFileName)
	if p != expected {
		t.Fatalf("expected %q, got %q", expected, p)
	}
}
