package services

import (
	"fmt"

	"windows11-debre/internal/models"
)

// SystemService exposes host telemetry, activity logs, and one-click presets.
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

// ApplyPreset executes one of the curated reversible presets:
// "safe" | "ai-privacy" | "full-reversible"
func (s *SystemService) ApplyPreset(presetID string) (models.ActionResult, error) {
	if s.ctx.snapshotMgr != nil {
		_, _ = s.ctx.snapshotMgr.CreateSnapshot("Preset: " + presetID)
	}

	var tweakIDs []string
	var serviceNames []string
	var appIDs []string

	switch presetID {
	case "safe":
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
	case "ai-privacy":
		for _, t := range s.ctx.Tweaks {
			if t.Category == "ai" || t.Category == "privacy" {
				tweakIDs = append(tweakIDs, t.ID)
			}
		}
		for _, svc := range s.ctx.Services {
			if svc.Category == "ai" || svc.Category == "telemetry" {
				serviceNames = append(serviceNames, svc.Name)
			}
		}
	case "full-reversible":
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
		return models.ActionResult{Success: false, Message: fmt.Sprintf("Unknown preset %q", presetID)}, fmt.Errorf("unknown preset %q", presetID)
	}

	totalSucceeded := 0
	totalFailed := 0

	if len(tweakIDs) > 0 {
		r, _ := s.tweakSvc.ApplyTweaks(tweakIDs)
		totalSucceeded += r.Succeeded
		totalFailed += r.Failed
	}
	if len(serviceNames) > 0 {
		r, _ := s.serviceMgr.ApplyServices(serviceNames)
		totalSucceeded += r.Succeeded
		totalFailed += r.Failed
	}
	if len(appIDs) > 0 {
		r, _ := s.appxSvc.RemoveApps(appIDs)
		totalSucceeded += r.Succeeded
		totalFailed += r.Failed
	}

	res := models.ActionResult{
		Success:   totalFailed == 0,
		Succeeded: totalSucceeded,
		Failed:    totalFailed,
		Message:   fmt.Sprintf("Preset %q completed (%d succeeded, %d failed)", presetID, totalSucceeded, totalFailed),
	}
	s.ctx.Log.Success("Preset", "%s", res.Message)
	s.ctx.NotifyStateChanged("all")
	return res, nil
}
