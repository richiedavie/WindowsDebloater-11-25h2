package services

import (
	"fmt"

	"windows11-debre/internal/models"
	"windows11-debre/internal/policyguard"
)

// TweakService manages registry-based privacy, AI subsystem, UI, and performance tweaks.
type TweakService struct {
	ctx *AppContext
}

// NewTweakService creates a TweakService bound to ctx.
func NewTweakService(ctx *AppContext) *TweakService {
	return &TweakService{ctx: ctx}
}

// ListTweaks returns all tweaks from config/tweaks.json enriched with live OS detection.
func (s *TweakService) ListTweaks() ([]models.TweakState, error) {
	out := make([]models.TweakState, 0, len(s.ctx.Tweaks))
	for _, t := range s.ctx.Tweaks {
		state := models.TweakState{
			TweakDefinition: t,
		}
		if t.DismFeature != "" {
			fState, err := s.ctx.Engine.GetFeatureState(t.DismFeature)
			if err != nil {
				state.StatusDetail = "Unable to query DISM feature"
			} else {
				state.DismState = fState
				state.Applied = (fState == "Disabled" || fState == "NotPresent")
				state.StatusDetail = fmt.Sprintf("DISM %s: %s", t.DismFeature, fState)
			}
		} else if len(t.Operations) > 0 {
			matched := 0
			for _, op := range t.Operations {
				exists, val, err := s.ctx.Engine.ReadRegistryValue(op.Hive, op.Path, op.Name, op.Type)
				if err == nil && exists && val == op.Value {
					matched++
				}
			}
			state.Applied = (matched == len(t.Operations))
			state.StatusDetail = fmt.Sprintf("%d/%d policy keys active", matched, len(t.Operations))
		}
		out = append(out, state)
	}
	return out, nil
}

// ApplyTweaks applies the requested tweak IDs after creating an automatic safety snapshot.
func (s *TweakService) ApplyTweaks(ids []string) (models.ActionResult, error) {
	if len(ids) == 0 {
		return models.ActionResult{Success: true, Message: "No tweaks selected"}, nil
	}

	var snapID string
	if s.ctx.snapshotMgr != nil {
		if snap, err := s.ctx.snapshotMgr.CreateSnapshot(fmt.Sprintf("Before applying %d tweak(s)", len(ids))); err == nil {
			snapID = snap.ID
		}
	}

	res := models.ActionResult{Success: true, SnapshotID: snapID}
	for i, id := range ids {
		t, ok := s.ctx.FindTweak(id)
		if !ok {
			res.Failed++
			res.Errors = append(res.Errors, fmt.Sprintf("unknown tweak %q", id))
			continue
		}
		s.ctx.NotifyProgress("tweaks", i+1, len(ids), "Applying "+t.Name)

		if t.DismFeature != "" {
			if err := s.ctx.Engine.DisableFeature(t.DismFeature); err != nil {
				res.Failed++
				res.Errors = append(res.Errors, err.Error())
				s.ctx.Log.Error("Tweaks", "Failed %s: %v", t.Name, err)
				continue
			}
			res.Succeeded++
			s.ctx.Log.Success("Tweaks", "Disabled DISM feature %s", t.DismFeature)
			continue
		}

		opFailed := false
		for _, op := range t.Operations {
			if err := s.ctx.Engine.WriteRegistryValue(op.Hive, op.Path, op.Name, op.Type, op.Value); err != nil {
				res.Failed++
				res.Errors = append(res.Errors, err.Error())
				s.ctx.Log.Error("Tweaks", "Failed %s (%s): %v", t.Name, op.Name, err)
				opFailed = true
				break
			}
		}
		if !opFailed {
			res.Succeeded++
			s.ctx.Log.Success("Tweaks", "Applied %s", t.Name)
		}
	}

	s.syncPolicyGuardIfEnabled()
	if res.Failed > 0 {
		res.Success = false
	}
	res.Message = fmt.Sprintf("Applied %d tweak(s) (%d failed)", res.Succeeded, res.Failed)
	s.ctx.NotifyStateChanged("tweaks")
	return res, nil
}

// RevertTweaks reverts the specified tweak IDs back to Windows defaults.
func (s *TweakService) RevertTweaks(ids []string) (models.ActionResult, error) {
	if len(ids) == 0 {
		return models.ActionResult{Success: true, Message: "No tweaks selected"}, nil
	}

	res := models.ActionResult{Success: true}
	for _, id := range ids {
		t, ok := s.ctx.FindTweak(id)
		if !ok {
			res.Failed++
			res.Errors = append(res.Errors, fmt.Sprintf("unknown tweak %q", id))
			continue
		}
		if t.DismFeature != "" {
			if err := s.ctx.Engine.EnableFeature(t.DismFeature); err != nil {
				res.Failed++
				res.Errors = append(res.Errors, err.Error())
				continue
			}
			res.Succeeded++
			s.ctx.Log.Info("Tweaks", "Re-enabled DISM feature %s", t.DismFeature)
			continue
		}

		opFailed := false
		for _, op := range t.Operations {
			var err error
			if op.RevertOp == "restore" {
				err = s.ctx.Engine.WriteRegistryValue(op.Hive, op.Path, op.Name, op.Type, op.Default)
			} else {
				err = s.ctx.Engine.DeleteRegistryValue(op.Hive, op.Path, op.Name)
			}
			if err != nil {
				res.Failed++
				res.Errors = append(res.Errors, err.Error())
				opFailed = true
				break
			}
		}
		if !opFailed {
			res.Succeeded++
			s.ctx.Log.Info("Tweaks", "Reverted %s", t.Name)
		}
	}

	s.syncPolicyGuardIfEnabled()
	if res.Failed > 0 {
		res.Success = false
	}
	res.Message = fmt.Sprintf("Reverted %d tweak(s) (%d failed)", res.Succeeded, res.Failed)
	s.ctx.NotifyStateChanged("tweaks")
	return res, nil
}

// GetRecallFeatureStatus queries DISM for the live Windows Recall optional feature state.
func (s *TweakService) GetRecallFeatureStatus() (string, error) {
	return s.ctx.Engine.GetFeatureState("Recall")
}

// DisableRecallFeature runs DISM /Disable-Feature /FeatureName:Recall /NoRestart.
func (s *TweakService) DisableRecallFeature() (models.ActionResult, error) {
	if s.ctx.snapshotMgr != nil {
		_, _ = s.ctx.snapshotMgr.CreateSnapshot("Before DISM Recall removal")
	}
	if err := s.ctx.Engine.DisableFeature("Recall"); err != nil {
		s.ctx.Log.Error("DISM", "Failed to disable Recall: %v", err)
		return models.ActionResult{Success: false, Message: err.Error(), Failed: 1}, err
	}
	s.ctx.Log.Success("DISM", "Disabled Windows Recall optional feature (/NoRestart)")
	s.ctx.NotifyStateChanged("tweaks")
	return models.ActionResult{Success: true, Succeeded: 1, Message: "Windows Recall optional feature disabled"}, nil
}

// EnableRecallFeature runs DISM /Enable-Feature /FeatureName:Recall /NoRestart.
func (s *TweakService) EnableRecallFeature() (models.ActionResult, error) {
	if err := s.ctx.Engine.EnableFeature("Recall"); err != nil {
		s.ctx.Log.Error("DISM", "Failed to enable Recall: %v", err)
		return models.ActionResult{Success: false, Message: err.Error(), Failed: 1}, err
	}
	s.ctx.Log.Info("DISM", "Re-enabled Windows Recall optional feature")
	s.ctx.NotifyStateChanged("tweaks")
	return models.ActionResult{Success: true, Succeeded: 1, Message: "Windows Recall optional feature enabled"}, nil
}

// syncPolicyGuardIfEnabled updates policy-guard.json with all currently active HKLM\SOFTWARE\Policies keys.
func (s *TweakService) syncPolicyGuardIfEnabled() {
	dataDir := s.ctx.Engine.GetDataDir()
	st, err := policyguard.Load(dataDir)
	if err != nil || !st.Enabled {
		return
	}
	var activeOps []models.RegistryOp
	for _, op := range policyguard.FilterPolicyOps(s.ctx.CollectAllManagedRegistryOps()) {
		exists, val, err := s.ctx.Engine.ReadRegistryValue(op.Hive, op.Path, op.Name, op.Type)
		if err == nil && exists {
			op.Value = val
			activeOps = append(activeOps, op)
		}
	}
	st.Operations = activeOps
	_ = policyguard.Save(dataDir, st)
}
