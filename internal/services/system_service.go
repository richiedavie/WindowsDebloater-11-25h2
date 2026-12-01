package services

import (
	"fmt"

	"windows11-debre/internal/models"
)

// SystemService exposes host telemetry, full system scanning, activity logs, and ExecutionPlan presets.
type SystemService struct {
	ctx        *AppContext
	tweakSvc   *TweakService
	serviceMgr *ServiceManagerService
	appxSvc    *AppXService
}

// NewSystemService creates a SystemService bound to ctx and sibling services.
func NewSystemService(ctx *AppContext, tweakSvc *TweakService, serviceMgr *ServiceManagerService, appxSvc *AppXService) *SystemService {
	return &SystemService{
		ctx:        ctx,
		tweakSvc:   tweakSvc,
		serviceMgr: serviceMgr,
		appxSvc:    appxSvc,
	}
}

// GetSystemInfo returns OS build, privilege level, simulation flag, and Recall/PolicyGuard status.
func (s *SystemService) GetSystemInfo() (models.SystemInfo, error) {
	return s.ctx.Engine.GetSystemInfo()
}

// GetServicesStatus returns all curated services with live startup types and running states.
func (s *SystemService) GetServicesStatus() ([]models.ServiceState, error) {
	return s.serviceMgr.GetServicesStatus()
}

// ScanSystem queries live OS info, services, tweaks, and AppX packages in one pass.
func (s *SystemService) ScanSystem() (models.SystemScanResult, error) {
	info, err := s.ctx.Engine.GetSystemInfo()
	if err != nil {
		return models.SystemScanResult{}, err
	}
	svcs, err := s.serviceMgr.GetServicesStatus()
	if err != nil {
		return models.SystemScanResult{}, err
	}
	tweaks, err := s.tweakSvc.ListTweaks()
	if err != nil {
		return models.SystemScanResult{}, err
	}
	apps, err := s.appxSvc.ListApps()
	if err != nil {
		return models.SystemScanResult{}, err
	}
	return models.SystemScanResult{
		SystemInfo: info,
		Services:   svcs,
		Tweaks:     tweaks,
		Apps:       apps,
	}, nil
}

// GetLogs returns all buffered live activity log entries.
func (s *SystemService) GetLogs() []models.LogEntry {
	return s.ctx.Log.Entries()
}

// ClearLogs clears the live activity console buffer.
func (s *SystemService) ClearLogs() {
	s.ctx.Log.Clear()
}

// CreateRestorePoint triggers a Windows System Restore Point.
func (s *SystemService) CreateRestorePoint(description string) (models.ActionResult, error) {
	if description == "" {
		description = "Windows11-debre Manual Restore Point"
	}
	if err := s.ctx.Engine.CreateRestorePoint(description); err != nil {
		s.ctx.Log.Error("System", "Restore point failed: %v", err)
		return models.ActionResult{Success: false, Message: err.Error(), Failed: 1}, err
	}
	s.ctx.Log.Success("System", "Created Windows Restore Point: %s", description)
	return models.ActionResult{Success: true, Succeeded: 1, Message: "Created System Restore Point"}, nil
}

// ExecutePlan runs a structured ExecutionPlan supporting preset defaults ("Safe", "Balanced", "Aggressive")
// and per-service Manual/Disabled overrides.
func (s *SystemService) ExecutePlan(plan models.ExecutionPlan) (models.ActionResult, error) {
	var snapID string
	if s.ctx.snapshotMgr != nil {
		label := "ExecutionPlan"
		if plan.Preset != "" {
			label = "Preset: " + plan.Preset
		}
		if snap, err := s.ctx.snapshotMgr.CreateSnapshot(label); err == nil {
			snapID = snap.ID
		}
	}

	tweakIDs := append([]string{}, plan.TweakIDs...)
	serviceNames := append([]string{}, plan.ServiceNames...)
	appIDs := append([]string{}, plan.AppIDs...)

	switch plan.Preset {
	case "":
	case "safe", "Safe":
		for _, t := range s.ctx.Tweaks {
			if t.Risk == "Safe" && t.DismFeature == "" {
				tweakIDs = append(tweakIDs, t.ID)
			}
		}
		for _, svc := range s.ctx.Services {
			if svc.Risk == "Safe" && !svc.UpdateBlockerOnly {
				serviceNames = append(serviceNames, svc.Name)
			}
		}
	case "balanced", "Balanced":
		for _, t := range s.ctx.Tweaks {
			if t.Risk == "Safe" || t.Risk == "Moderate" {
				tweakIDs = append(tweakIDs, t.ID)
			}
		}
		for _, svc := range s.ctx.Services {
			if (svc.Risk == "Safe" || svc.Risk == "Moderate") && !svc.UpdateBlockerOnly {
				serviceNames = append(serviceNames, svc.Name)
			}
		}
	case "ai-privacy":
		for _, t := range s.ctx.Tweaks {
			if t.Category == "ai" || t.Category == "privacy" {
				tweakIDs = append(tweakIDs, t.ID)
			}
		}
		for _, svc := range s.ctx.Services {
			if svc.Category == "AI & Copilot" || svc.Category == "Telemetry" {
				serviceNames = append(serviceNames, svc.Name)
			}
		}
	case "aggressive", "Aggressive", "full-reversible":
		for _, t := range s.ctx.Tweaks {
			tweakIDs = append(tweakIDs, t.ID)
		}
		for _, svc := range s.ctx.Services {
			if !svc.UpdateBlockerOnly {
				serviceNames = append(serviceNames, svc.Name)
			}
		}
		for _, a := range s.ctx.Apps {
			if a.Risk == "Safe" {
				appIDs = append(appIDs, a.ID)
			}
		}
	default:
		return models.ActionResult{Success: false, Message: fmt.Sprintf("Unknown preset %q", plan.Preset)}, fmt.Errorf("unknown preset %q", plan.Preset)
	}

	res := models.ActionResult{Success: true, SnapshotID: snapID}

	if len(tweakIDs) > 0 {
		r, _ := s.tweakSvc.ApplyTweaks(tweakIDs)
		res.Succeeded += r.Succeeded
		res.Failed += r.Failed
		res.Errors = append(res.Errors, r.Errors...)
	}
	if len(serviceNames) > 0 || len(plan.ServiceOverrides) > 0 {
		r, _ := s.serviceMgr.ApplyServicesWithOverrides(serviceNames, plan.ServiceOverrides)
		res.Succeeded += r.Succeeded
		res.Failed += r.Failed
		res.Errors = append(res.Errors, r.Errors...)
		res.BackupDir = r.BackupDir
		res.ReportPath = r.ReportPath
	}
	if len(appIDs) > 0 {
		r, _ := s.appxSvc.RemoveApps(appIDs)
		res.Succeeded += r.Succeeded
		res.Failed += r.Failed
		res.Errors = append(res.Errors, r.Errors...)
	}

	res.Success = (res.Failed == 0)
	res.Message = fmt.Sprintf("Execution plan completed (%d succeeded, %d failed)", res.Succeeded, res.Failed)
	s.ctx.Log.Success("Plan", "%s", res.Message)
	s.ctx.NotifyStateChanged("all")
	return res, nil
}

// ApplyPreset executes one of the curated reversible presets:
// "safe" | "ai-privacy" | "full-reversible" | "Safe" | "Balanced" | "Aggressive"
func (s *SystemService) ApplyPreset(presetID string) (models.ActionResult, error) {
	return s.ExecutePlan(models.ExecutionPlan{Preset: presetID})
}
