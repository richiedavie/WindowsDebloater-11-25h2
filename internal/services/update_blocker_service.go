package services

import (
	"fmt"
	"os"

	"windows11-debre/internal/models"
	"windows11-debre/internal/platform"
	"windows11-debre/internal/policyguard"
)

const (
	wuPolicyPath   = `SOFTWARE\Policies\Microsoft\Windows\WindowsUpdate`
	wuAUPolicyPath = `SOFTWARE\Policies\Microsoft\Windows\WindowsUpdate\AU`
	doPolicyPath   = `SOFTWARE\Policies\Microsoft\Windows\DeliveryOptimization`
)

// UpdateBlockerService manages Windows Update feature locks, Delivery Optimization,
// optional aggressive update service disabling, and Windows11-debre-PolicyGuard.
type UpdateBlockerService struct {
	ctx *AppContext
}

// NewUpdateBlockerService creates an UpdateBlockerService bound to ctx.
func NewUpdateBlockerService(ctx *AppContext) *UpdateBlockerService {
	return &UpdateBlockerService{ctx: ctx}
}

// GetUpdateConfig reads current Windows Update policy keys, service states, and PolicyGuard status.
func (s *UpdateBlockerService) GetUpdateConfig() (models.UpdatePolicyConfig, error) {
	cfg := models.UpdatePolicyConfig{
		TargetReleaseVersion: "24H2",
	}

	if ok, val, _ := s.ctx.Engine.ReadRegistryValue("HKLM", wuPolicyPath, "TargetReleaseVersion", "DWORD"); ok && val == "1" {
		cfg.LockTargetRelease = true
	}
	if ok, val, _ := s.ctx.Engine.ReadRegistryValue("HKLM", wuPolicyPath, "TargetReleaseVersionInfo", "SZ"); ok && val != "" {
		cfg.TargetReleaseVersion = val
	}
	if ok, val, _ := s.ctx.Engine.ReadRegistryValue("HKLM", wuAUPolicyPath, "NoAutoRebootWithLoggedOnUsers", "DWORD"); ok && val == "1" {
		cfg.SecurityOnlyNoReboot = true
	}
	if ok, val, _ := s.ctx.Engine.ReadRegistryValue("HKLM", wuPolicyPath, "ExcludeWUDriversInQualityUpdate", "DWORD"); ok && val == "1" {
		cfg.ExcludeDriverUpdates = true
	}
	if ok, val, _ := s.ctx.Engine.ReadRegistryValue("HKLM", doPolicyPath, "DODownloadMode", "DWORD"); ok && val == "0" {
		cfg.DisableDeliveryOpt = true
	}

	wuaStart, _, _ := s.ctx.Engine.GetServiceStart("wuauserv")
	usoStart, _, _ := s.ctx.Engine.GetServiceStart("UsoSvc")
	cfg.DisableUpdateServices = (wuaStart == 4 && usoStart == 4)

	reg, _ := s.ctx.Engine.GetPolicyGuardTaskRegistered()
	st, _ := policyguard.Load(s.ctx.Engine.GetDataDir())
	cfg.PolicyGuardEnabled = reg && st.Enabled
	cfg.PolicyGuardLastRun = st.LastRun

	return cfg, nil
}

// ApplyUpdateConfig writes the requested Windows Update policy keys and optionally
// disables wuauserv/UsoSvc (Start=4) when explicitly enabled.
func (s *UpdateBlockerService) ApplyUpdateConfig(cfg models.UpdatePolicyConfig) (models.ActionResult, error) {
	var snapID string
	if s.ctx.snapshotMgr != nil {
		if snap, err := s.ctx.snapshotMgr.CreateSnapshot("Before Update Blocker configuration"); err == nil {
			snapID = snap.ID
		}
	}

	res := models.ActionResult{Success: true, SnapshotID: snapID}

	if cfg.LockTargetRelease {
		ver := cfg.TargetReleaseVersion
		if ver == "" {
			ver = "24H2"
		}
		_ = s.ctx.Engine.WriteRegistryValue("HKLM", wuPolicyPath, "ProductVersion", "SZ", "Windows 11")
		_ = s.ctx.Engine.WriteRegistryValue("HKLM", wuPolicyPath, "TargetReleaseVersion", "DWORD", "1")
		_ = s.ctx.Engine.WriteRegistryValue("HKLM", wuPolicyPath, "TargetReleaseVersionInfo", "SZ", ver)
		res.Succeeded += 3
		s.ctx.Log.Success("Updates", "Locked TargetReleaseVersion to Windows 11 %s", ver)
	} else {
		_ = s.ctx.Engine.DeleteRegistryValue("HKLM", wuPolicyPath, "ProductVersion")
		_ = s.ctx.Engine.DeleteRegistryValue("HKLM", wuPolicyPath, "TargetReleaseVersion")
		_ = s.ctx.Engine.DeleteRegistryValue("HKLM", wuPolicyPath, "TargetReleaseVersionInfo")
	}

	if cfg.SecurityOnlyNoReboot {
		_ = s.ctx.Engine.WriteRegistryValue("HKLM", wuAUPolicyPath, "NoAutoRebootWithLoggedOnUsers", "DWORD", "1")
		_ = s.ctx.Engine.WriteRegistryValue("HKLM", wuAUPolicyPath, "AUOptions", "DWORD", "2")
		res.Succeeded += 2
	} else {
		_ = s.ctx.Engine.DeleteRegistryValue("HKLM", wuAUPolicyPath, "NoAutoRebootWithLoggedOnUsers")
		_ = s.ctx.Engine.DeleteRegistryValue("HKLM", wuAUPolicyPath, "AUOptions")
	}

	if cfg.ExcludeDriverUpdates {
		_ = s.ctx.Engine.WriteRegistryValue("HKLM", wuPolicyPath, "ExcludeWUDriversInQualityUpdate", "DWORD", "1")
		res.Succeeded++
	} else {
		_ = s.ctx.Engine.DeleteRegistryValue("HKLM", wuPolicyPath, "ExcludeWUDriversInQualityUpdate")
	}

	if cfg.DisableDeliveryOpt {
		_ = s.ctx.Engine.WriteRegistryValue("HKLM", doPolicyPath, "DODownloadMode", "DWORD", "0")
		res.Succeeded++
	} else {
		_ = s.ctx.Engine.DeleteRegistryValue("HKLM", doPolicyPath, "DODownloadMode")
	}

	if cfg.DisableUpdateServices {
		_ = s.ctx.Engine.SetServiceStart("wuauserv", 4)
		_ = s.ctx.Engine.SetServiceStart("UsoSvc", 4)
		s.ctx.Log.Warn("Updates", "Disabled wuauserv and UsoSvc (Start=4)")
	} else {
		_ = s.ctx.Engine.SetServiceStart("wuauserv", 3)
		_ = s.ctx.Engine.SetServiceStart("UsoSvc", 2)
	}

	if _, err := s.SetPolicyGuard(cfg.PolicyGuardEnabled); err != nil {
		res.Failed++
		res.Errors = append(res.Errors, err.Error())
	}

	res.Message = "Updated Windows Update & PolicyGuard configuration"
	s.ctx.Log.Success("Updates", "%s", res.Message)
	s.ctx.NotifyStateChanged("updates")
	return res, nil
}

// GetPolicyGuardStatus returns detailed status of the Windows11-debre-PolicyGuard Scheduled Task.
func (s *UpdateBlockerService) GetPolicyGuardStatus() (models.PolicyGuardStatus, error) {
	reg, _ := s.ctx.Engine.GetPolicyGuardTaskRegistered()
	st, _ := policyguard.Load(s.ctx.Engine.GetDataDir())
	return models.PolicyGuardStatus{
		Registered:       reg && st.Enabled,
		TaskName:         platform.PolicyGuardTaskName,
		EnforcedKeyCount: len(st.Operations),
		LastRun:          st.LastRun,
		NextTriggerDesc:  "System Startup (+30s) & Windows Update Post-Install (EventID 19)",
	}, nil
}

// SetPolicyGuard registers or unregisters the Windows11-debre-PolicyGuard Scheduled Task
// and updates policy-guard.json with all currently active HKLM\SOFTWARE\Policies keys.
func (s *UpdateBlockerService) SetPolicyGuard(enabled bool) (models.ActionResult, error) {
	dataDir := s.ctx.Engine.GetDataDir()
	st, _ := policyguard.Load(dataDir)

	if enabled {
		exePath, err := os.Executable()
		if err != nil {
			exePath = "windows11-debre.exe"
		}
		if err := s.ctx.Engine.RegisterPolicyGuardTask(exePath); err != nil {
			s.ctx.Log.Error("PolicyGuard", "Failed registering task: %v", err)
			return models.ActionResult{Success: false, Message: err.Error(), Failed: 1}, err
		}

		var activeOps []models.RegistryOp
		for _, op := range policyguard.FilterPolicyOps(s.ctx.CollectAllManagedRegistryOps()) {
			exists, val, err := s.ctx.Engine.ReadRegistryValue(op.Hive, op.Path, op.Name, op.Type)
			if err == nil && exists {
				op.Value = val
				activeOps = append(activeOps, op)
			}
		}
		st.Enabled = true
		st.Operations = activeOps
		if err := policyguard.Save(dataDir, st); err != nil {
			return models.ActionResult{Success: false, Message: err.Error(), Failed: 1}, err
		}
		s.ctx.Log.Success("PolicyGuard", "Registered %s protecting %d HKLM policy keys", platform.PolicyGuardTaskName, len(activeOps))
		s.ctx.NotifyStateChanged("updates")
		return models.ActionResult{
			Success:   true,
			Succeeded: len(activeOps),
			Message:   fmt.Sprintf("PolicyGuard enabled (%d HKLM policy keys guarded)", len(activeOps)),
		}, nil
	}

	if err := s.ctx.Engine.UnregisterPolicyGuardTask(); err != nil {
		s.ctx.Log.Error("PolicyGuard", "Failed unregistering task: %v", err)
		return models.ActionResult{Success: false, Message: err.Error(), Failed: 1}, err
	}
	st.Enabled = false
	_ = policyguard.Save(dataDir, st)
	s.ctx.Log.Info("PolicyGuard", "Unregistered %s", platform.PolicyGuardTaskName)
	s.ctx.NotifyStateChanged("updates")
	return models.ActionResult{Success: true, Succeeded: 1, Message: "PolicyGuard disabled and task unregistered"}, nil
}

// TriggerPolicyGuardNow immediately runs the PolicyGuard HKLM\SOFTWARE\Policies enforcement pass.
func (s *UpdateBlockerService) TriggerPolicyGuardNow() (models.ActionResult, error) {
	count, err := policyguard.EnforceAll(s.ctx.Engine, s.ctx.Engine.GetDataDir())
	if err != nil {
		s.ctx.Log.Error("PolicyGuard", "Enforcement failed: %v", err)
		return models.ActionResult{Success: false, Message: err.Error(), Failed: 1}, err
	}
	s.ctx.Log.Success("PolicyGuard", "Re-enforced %d HKLM\\SOFTWARE\\Policies keys", count)
	s.ctx.NotifyStateChanged("updates")
	return models.ActionResult{
		Success:   true,
		Succeeded: count,
		Message:   fmt.Sprintf("Re-enforced %d HKLM policy keys", count),
	}, nil
}

// ResetUpdatePolicies removes all Windows Update policies, restores wuauserv/UsoSvc, and unregisters PolicyGuard.
func (s *UpdateBlockerService) ResetUpdatePolicies() (models.ActionResult, error) {
	for _, op := range updatePolicyRegistryOps() {
		_ = s.ctx.Engine.DeleteRegistryValue(op.Hive, op.Path, op.Name)
	}
	_ = s.ctx.Engine.SetServiceStart("wuauserv", 3)
	_ = s.ctx.Engine.SetServiceStart("UsoSvc", 2)
	_, _ = s.SetPolicyGuard(false)
	s.ctx.Log.Info("Updates", "Reset all Windows Update policies to defaults")
	s.ctx.NotifyStateChanged("updates")
	return models.ActionResult{Success: true, Succeeded: 1, Message: "Reset Windows Update policies to defaults"}, nil
}
