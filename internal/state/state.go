package state

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"

	"github.com/SuperMalow/smooth-quota-cpa/internal/config"
	"github.com/SuperMalow/smooth-quota-cpa/internal/pacing"
)

const DefaultStateFileName = "smooth-quota-cpa-state.json"

type ReconcileSummary struct {
	CheckedAccounts      int `json:"checkedAccounts"`
	PausedCount          int `json:"pausedCount"`
	ResumedCount         int `json:"resumedCount"`
	SkippedExcludedCount int `json:"skippedExcludedCount"`
	ErrorCount           int `json:"errorCount"`
}

type PacerState struct {
	PolicyOverride       *config.PacerConfig              `json:"policyOverride,omitempty"`
	ExcludedAccountIDs   []string                         `json:"excludedAccountIds"`
	LastReconcileAtMS    *int64                           `json:"lastReconcileAtMs,omitempty"`
	LastReconcileSummary *ReconcileSummary                `json:"lastReconcileSummary,omitempty"`
	Accounts             map[string]*pacing.AccountRecord `json:"accounts"`
}

func NewPacerState() *PacerState {
	return &PacerState{
		ExcludedAccountIDs: []string{},
		Accounts:           make(map[string]*pacing.AccountRecord),
	}
}

func (s *PacerState) normalize() {
	if s.ExcludedAccountIDs == nil {
		s.ExcludedAccountIDs = []string{}
	}
	if s.Accounts == nil {
		s.Accounts = make(map[string]*pacing.AccountRecord)
	}
}

func (s *PacerState) EffectiveConfig(base config.PacerConfig) config.PacerConfig {
	if s != nil && s.PolicyOverride != nil {
		return *s.PolicyOverride
	}
	return base
}

func (s *PacerState) IsAccountExcluded(accountID string) bool {
	if s == nil {
		return false
	}
	for _, id := range s.ExcludedAccountIDs {
		if id == accountID {
			return true
		}
	}
	return false
}

func (s *PacerState) SetAccountExcluded(accountID string, excluded bool) {
	accountID = strings.TrimSpace(accountID)
	if accountID == "" {
		return
	}
	if excluded {
		if !s.IsAccountExcluded(accountID) {
			s.ExcludedAccountIDs = append(s.ExcludedAccountIDs, accountID)
			sort.Strings(s.ExcludedAccountIDs)
		}
		return
	}
	filtered := s.ExcludedAccountIDs[:0]
	for _, id := range s.ExcludedAccountIDs {
		if id != accountID {
			filtered = append(filtered, id)
		}
	}
	s.ExcludedAccountIDs = filtered
}

func (s *PacerState) EnsureAccount(accountID string) *pacing.AccountRecord {
	s.normalize()
	rec, ok := s.Accounts[accountID]
	if !ok || rec == nil {
		rec = &pacing.AccountRecord{}
		s.Accounts[accountID] = rec
	}
	return rec
}

func (s *PacerState) Clone() *PacerState {
	if s == nil {
		return NewPacerState()
	}
	cp := &PacerState{
		ExcludedAccountIDs: append([]string{}, s.ExcludedAccountIDs...),
		Accounts:           make(map[string]*pacing.AccountRecord, len(s.Accounts)),
	}
	if s.PolicyOverride != nil {
		p := *s.PolicyOverride
		cp.PolicyOverride = &p
	}
	if s.LastReconcileAtMS != nil {
		ts := *s.LastReconcileAtMS
		cp.LastReconcileAtMS = &ts
	}
	if s.LastReconcileSummary != nil {
		sum := *s.LastReconcileSummary
		cp.LastReconcileSummary = &sum
	}
	for k, v := range s.Accounts {
		if v != nil {
			cp.Accounts[k] = v.Clone()
		}
	}
	return cp
}

// Store manages the in-memory PacerState and atomic JSON disk persistence.
type Store struct {
	mu       sync.RWMutex
	path     string
	explicit bool
	loaded   bool
	dirty    bool
	state    *PacerState
}

func NewStore(explicitPath string) *Store {
	trimmed := strings.TrimSpace(explicitPath)
	return &Store{
		path:     trimmed,
		explicit: trimmed != "",
		state:    NewPacerState(),
	}
}

// ConfigurePath sets or updates the backing file path. When a path is bound for the
// first time (or changed), existing state on disk is loaded and merged safely.
func (st *Store) ConfigurePath(explicitPath string) error {
	trimmed := strings.TrimSpace(explicitPath)
	st.mu.Lock()
	defer st.mu.Unlock()

	if trimmed == "" {
		st.explicit = false
		return nil
	}
	st.explicit = true
	if st.path == trimmed && st.loaded {
		return nil
	}
	st.path = trimmed
	return st.loadLocked()
}

// BindDefaultPath binds an inferred default state path if no explicit path was configured.
func (st *Store) BindDefaultPath(authFilePaths []string) error {
	st.mu.Lock()
	defer st.mu.Unlock()

	if st.explicit {
		if !st.loaded && st.path != "" {
			return st.loadLocked()
		}
		return nil
	}
	if st.path != "" && st.loaded {
		return nil
	}
	st.path = ResolveDefaultStatePath(authFilePaths)
	return st.loadLocked()
}

// Path returns the currently bound state file path.
func (st *Store) Path() string {
	st.mu.RLock()
	defer st.mu.RUnlock()
	return st.path
}

// Snapshot returns a deep copy of the current PacerState.
func (st *Store) Snapshot() *PacerState {
	st.mu.RLock()
	defer st.mu.RUnlock()
	return st.state.Clone()
}

// Read executes fn under a read lock (zero allocation, safe for scheduler hot path).
func (st *Store) Read(fn func(s *PacerState)) {
	st.mu.RLock()
	defer st.mu.RUnlock()
	fn(st.state)
}

// Update executes fn under a write lock and persists atomically to disk when persist is true.
func (st *Store) Update(persist bool, fn func(s *PacerState) error) error {
	st.mu.Lock()
	defer st.mu.Unlock()

	st.state.normalize()
	if err := fn(st.state); err != nil {
		return err
	}
	st.dirty = true
	if !persist {
		return nil
	}
	return st.saveLocked()
}

// Flush writes pending in-memory changes to disk if dirty.
func (st *Store) Flush() error {
	st.mu.Lock()
	defer st.mu.Unlock()
	if !st.dirty || st.path == "" {
		return nil
	}
	return st.saveLocked()
}

func (st *Store) loadLocked() error {
	if st.path == "" {
		st.loaded = true
		return nil
	}
	raw, err := os.ReadFile(st.path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			st.loaded = true
			return nil
		}
		return fmt.Errorf("读取状态文件 %s 失败: %w", st.path, err)
	}
	if len(strings.TrimSpace(string(raw))) == 0 {
		st.loaded = true
		return nil
	}
	var disk PacerState
	if err := json.Unmarshal(raw, &disk); err != nil {
		return fmt.Errorf("反序列化状态文件 %s 失败: %w", st.path, err)
	}
	disk.normalize()

	// Merge any in-memory observations recorded before path binding so nothing is lost.
	if st.state != nil && len(st.state.Accounts) > 0 {
		for id, memRec := range st.state.Accounts {
			if memRec == nil {
				continue
			}
			diskRec, exists := disk.Accounts[id]
			if !exists || diskRec == nil {
				disk.Accounts[id] = memRec.Clone()
				continue
			}
			if memRec.LastObservedAtMS != nil && (diskRec.LastObservedAtMS == nil || *memRec.LastObservedAtMS > *diskRec.LastObservedAtMS) {
				disk.Accounts[id] = memRec.Clone()
			}
		}
	}

	st.state = &disk
	st.loaded = true
	return nil
}

func (st *Store) saveLocked() error {
	if st.path == "" {
		st.path = ResolveDefaultStatePath(nil)
	}
	dir := filepath.Dir(st.path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return fmt.Errorf("创建状态目录 %s 失败: %w", dir, err)
	}
	data, err := json.MarshalIndent(st.state, "", "  ")
	if err != nil {
		return fmt.Errorf("序列化插件状态失败: %w", err)
	}
	tmp, err := os.CreateTemp(dir, ".smooth-quota-cpa-*.tmp")
	if err != nil {
		return fmt.Errorf("创建临时状态文件失败: %w", err)
	}
	tmpName := tmp.Name()
	cleanup := func() {
		_ = tmp.Close()
		_ = os.Remove(tmpName)
	}
	if _, err := tmp.Write(data); err != nil {
		cleanup()
		return fmt.Errorf("写入临时状态文件失败: %w", err)
	}
	if err := tmp.Sync(); err != nil {
		cleanup()
		return fmt.Errorf("同步临时状态文件失败: %w", err)
	}
	if err := tmp.Close(); err != nil {
		_ = os.Remove(tmpName)
		return fmt.Errorf("关闭临时状态文件失败: %w", err)
	}
	if err := os.Chmod(tmpName, 0o600); err != nil {
		_ = os.Remove(tmpName)
		return fmt.Errorf("设置状态文件权限失败: %w", err)
	}
	if err := os.Rename(tmpName, st.path); err != nil {
		_ = os.Remove(tmpName)
		return fmt.Errorf("原子替换状态文件失败: %w", err)
	}
	st.dirty = false
	return nil
}

// ResolveDefaultStatePath chooses a safe default path outside the CPA auths directory
// so CPA never mistakes the plugin state JSON for an auth credential file.
func ResolveDefaultStatePath(authFilePaths []string) string {
	for _, p := range authFilePaths {
		trimmed := strings.TrimSpace(p)
		if trimmed == "" {
			continue
		}
		authDir := filepath.Dir(filepath.Clean(trimmed))
		parentDir := filepath.Dir(authDir)
		if parentDir != "" && parentDir != "." && parentDir != authDir {
			return filepath.Join(parentDir, DefaultStateFileName)
		}
	}
	if home, err := os.UserHomeDir(); err == nil && strings.TrimSpace(home) != "" {
		return filepath.Join(home, ".cli-proxy-api", DefaultStateFileName)
	}
	return filepath.Join(os.TempDir(), DefaultStateFileName)
}
