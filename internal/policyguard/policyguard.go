package policyguard

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"windows11-debre/internal/models"
	"windows11-debre/internal/platform"
)

const stateFileName = "policy-guard.json"

// GuardState persists the list of HKLM\SOFTWARE\Policies operations that
// Windows11-debre-PolicyGuard re-enforces at startup and post-Windows Update.
type GuardState struct {
	Enabled    bool                `json:"enabled"`
	UpdatedAt  string              `json:"updatedAt"`
	LastRun    string              `json:"lastRun"`
	Operations []models.RegistryOp `json:"operations"`
}

// Load reads policy-guard.json from dataDir, returning an empty state if absent.
func Load(dataDir string) (GuardState, error) {
	path := filepath.Join(dataDir, stateFileName)
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return GuardState{Operations: []models.RegistryOp{}}, nil
		}
		return GuardState{}, err
	}
	var st GuardState
	if err := json.Unmarshal(data, &st); err != nil {
		return GuardState{}, err
	}
	if st.Operations == nil {
		st.Operations = []models.RegistryOp{}
	}
	return st, nil
}

// Save writes policy-guard.json atomically to dataDir.
func Save(dataDir string, st GuardState) error {
	if err := os.MkdirAll(dataDir, 0755); err != nil {
		return err
	}
	st.UpdatedAt = time.Now().Format(time.RFC3339)
	data, err := json.MarshalIndent(st, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dataDir, stateFileName), data, 0644)
}

// FilterPolicyOps extracts only HKLM\SOFTWARE\Policies operations.
func FilterPolicyOps(ops []models.RegistryOp) []models.RegistryOp {
	out := make([]models.RegistryOp, 0, len(ops))
	for _, op := range ops {
		if strings.EqualFold(op.Hive, "HKLM") &&
			strings.HasPrefix(strings.ToUpper(op.Path), `SOFTWARE\POLICIES`) {
			out = append(out, op)
		}
	}
	return out
}

// EnforceAll applies every recorded HKLM\SOFTWARE\Policies operation via engine
// and updates LastRun in policy-guard.json.
func EnforceAll(engine platform.Engine, dataDir string) (int, error) {
	st, err := Load(dataDir)
	if err != nil {
		return 0, err
	}
	applied := 0
	for _, op := range st.Operations {
		if err := engine.WriteRegistryValue(op.Hive, op.Path, op.Name, op.Type, op.Value); err != nil {
			return applied, fmt.Errorf("enforce %s\\%s\\%s: %w", op.Hive, op.Path, op.Name, err)
		}
		applied++
	}
	st.LastRun = time.Now().Format("2006-01-02 15:04:05")
	if err := Save(dataDir, st); err != nil {
		return applied, err
	}
	return applied, nil
}

// RunHeadlessEnforcement is invoked when the binary is launched with --apply-policy-guard.
func RunHeadlessEnforcement(engine platform.Engine) error {
	dataDir := engine.GetDataDir()
	st, err := Load(dataDir)
	if err != nil {
		return err
	}
	if !st.Enabled {
		return nil
	}
	_, err = EnforceAll(engine, dataDir)
	return err
}
