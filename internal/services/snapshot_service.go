package services

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"windows11-debre/internal/models"
	"windows11-debre/internal/policyguard"
)

// SnapshotService creates, lists, and rolls back full system state snapshots.
type SnapshotService struct {
	ctx *AppContext
	mu  sync.Mutex
}

// NewSnapshotService creates a SnapshotService bound to ctx.
func NewSnapshotService(ctx *AppContext) *SnapshotService {
	s := &SnapshotService{ctx: ctx}
	ctx.snapshotMgr = s
	return s
}

func (s *SnapshotService) snapshotsDir() string {
	dir := filepath.Join(s.ctx.Engine.GetDataDir(), "snapshots")
	_ = os.MkdirAll(dir, 0755)
	return dir
}

// ListSnapshots returns all saved snapshots sorted newest first.
func (s *SnapshotService) ListSnapshots() ([]models.Snapshot, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	entries, err := os.ReadDir(s.snapshotsDir())
	if err != nil {
		return nil, err
	}

	var out []models.Snapshot
	for _, ent := range entries {
		if ent.IsDir() || !strings.HasSuffix(ent.Name(), ".json") {
			continue
		}
		data, err := os.ReadFile(filepath.Join(s.snapshotsDir(), ent.Name()))
		if err != nil {
			continue
		}
		var snap models.Snapshot
		if json.Unmarshal(data, &snap) == nil {
			out = append(out, snap)
		}
	}

	sort.Slice(out, func(i, j int) bool {
		return out[i].CreatedAt > out[j].CreatedAt
	})
	return out, nil
}

// CreateSnapshot captures current registry keys, service Start types, Recall DISM state,
// and Windows11-debre-PolicyGuard registration state.
func (s *SnapshotService) CreateSnapshot(label string) (models.Snapshot, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if strings.TrimSpace(label) == "" {
		label = "Manual Safety Snapshot"
	}

	now := time.Now()
	snap := models.Snapshot{
		ID:        fmt.Sprintf("snap-%s", now.Format("20060102-150405.000")),
		Label:     label,
		CreatedAt: now.Format("2006-01-02 15:04:05"),
	}

	for _, op := range s.ctx.CollectAllManagedRegistryOps() {
		exists, val, err := s.ctx.Engine.ReadRegistryValue(op.Hive, op.Path, op.Name, op.Type)
		if err != nil {
			continue
		}
		snap.RegistryBackups = append(snap.RegistryBackups, models.SnapshotRegistryBackup{
			Hive:    op.Hive,
			Path:    op.Path,
			Name:    op.Name,
			Type:    op.Type,
			Existed: exists,
			Value:   val,
		})
	}

	seenSvc := make(map[string]bool)
	for _, svc := range s.ctx.Services {
		seenSvc[svc.Name] = true
		start, _, err := s.ctx.Engine.GetServiceStart(svc.Name)
		if err != nil || start < 0 {
			continue
		}
		snap.ServiceBackups = append(snap.ServiceBackups, models.SnapshotServiceBackup{
			Name:  svc.Name,
			Start: start,
		})
	}
	for _, extra := range []string{"wuauserv", "UsoSvc"} {
		if seenSvc[extra] {
			continue
		}
		if start, _, err := s.ctx.Engine.GetServiceStart(extra); err == nil && start >= 0 {
			snap.ServiceBackups = append(snap.ServiceBackups, models.SnapshotServiceBackup{
				Name:  extra,
				Start: start,
			})
		}
	}

	recallState, err := s.ctx.Engine.GetFeatureState("Recall")
	if err == nil {
		snap.RecallFeatureState = recallState
	}

	pgReg, _ := s.ctx.Engine.GetPolicyGuardTaskRegistered()
	snap.PolicyGuardEnabled = pgReg

	data, err := json.MarshalIndent(snap, "", "  ")
	if err != nil {
		return models.Snapshot{}, err
	}
	if err := os.WriteFile(filepath.Join(s.snapshotsDir(), snap.ID+".json"), data, 0644); err != nil {
		return models.Snapshot{}, err
	}

	s.ctx.Log.Info("Snapshot", "Created snapshot %s (%s)", snap.ID, snap.Label)
	s.ctx.NotifyStateChanged("snapshots")
	return snap, nil
}

// RollbackSnapshot restores registry values, service Start types, Recall state,
// and cleanly unregisters Windows11-debre-PolicyGuard if it was not enabled in the snapshot.
func (s *SnapshotService) RollbackSnapshot(id string) (models.ActionResult, error) {
	s.mu.Lock()
	path := filepath.Join(s.snapshotsDir(), filepath.Base(id)+".json")
	data, err := os.ReadFile(path)
	s.mu.Unlock()
	if err != nil {
		return models.ActionResult{Success: false, Message: "Snapshot not found"}, err
	}

	var snap models.Snapshot
	if err := json.Unmarshal(data, &snap); err != nil {
		return models.ActionResult{Success: false, Message: "Corrupt snapshot file"}, err
	}

	res := models.ActionResult{Success: true}

	for _, rb := range snap.RegistryBackups {
		if rb.Existed {
			if err := s.ctx.Engine.WriteRegistryValue(rb.Hive, rb.Path, rb.Name, rb.Type, rb.Value); err != nil {
				res.Failed++
				res.Errors = append(res.Errors, err.Error())
				continue
			}
		} else {
			if err := s.ctx.Engine.DeleteRegistryValue(rb.Hive, rb.Path, rb.Name); err != nil {
				res.Failed++
				res.Errors = append(res.Errors, err.Error())
				continue
			}
		}
		res.Succeeded++
	}

	for _, sb := range snap.ServiceBackups {
		if err := s.ctx.Engine.SetServiceStart(sb.Name, sb.Start); err != nil {
			res.Failed++
			res.Errors = append(res.Errors, err.Error())
			continue
		}
		res.Succeeded++
	}

	if snap.RecallFeatureState != "" && snap.RecallFeatureState != "NotPresent" {
		curRecall, _ := s.ctx.Engine.GetFeatureState("Recall")
		if curRecall != snap.RecallFeatureState {
			if snap.RecallFeatureState == "Enabled" {
				if err := s.ctx.Engine.EnableFeature("Recall"); err != nil {
					res.Failed++
					res.Errors = append(res.Errors, err.Error())
				} else {
					res.Succeeded++
				}
			} else if snap.RecallFeatureState == "Disabled" {
				if err := s.ctx.Engine.DisableFeature("Recall"); err != nil {
					res.Failed++
					res.Errors = append(res.Errors, err.Error())
				} else {
					res.Succeeded++
				}
			}
		}
	}

	// Cleanly unregister PolicyGuard Scheduled Task if it was NOT enabled at snapshot time
	if !snap.PolicyGuardEnabled {
		if err := s.ctx.Engine.UnregisterPolicyGuardTask(); err != nil {
			res.Failed++
			res.Errors = append(res.Errors, err.Error())
		} else {
			st, _ := policyguard.Load(s.ctx.Engine.GetDataDir())
			st.Enabled = false
			_ = policyguard.Save(s.ctx.Engine.GetDataDir(), st)
			s.ctx.Log.Info("PolicyGuard", "Cleanly unregistered %s during rollback", "Windows11-debre-PolicyGuard")
		}
	}

	if res.Failed > 0 {
		res.Success = false
	}
	res.Message = fmt.Sprintf("Rolled back to %s (%d items restored, %d errors)", snap.Label, res.Succeeded, res.Failed)
	s.ctx.Log.Success("Snapshot", "%s", res.Message)
	s.ctx.NotifyStateChanged("all")
	return res, nil
}

// DeleteSnapshot removes a saved snapshot file.
func (s *SnapshotService) DeleteSnapshot(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	path := filepath.Join(s.snapshotsDir(), filepath.Base(id)+".json")
	if err := os.Remove(path); err != nil {
		return err
	}
	s.ctx.Log.Info("Snapshot", "Deleted snapshot %s", id)
	s.ctx.NotifyStateChanged("snapshots")
	return nil
}
