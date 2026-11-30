package services

import (
	"fmt"

	"windows11-debre/internal/models"
)

// OfflineWimService orchestrates offline Windows 11 install.wim / ESD servicing.
type OfflineWimService struct {
	ctx *AppContext
}

// NewOfflineWimService creates an OfflineWimService bound to ctx.
func NewOfflineWimService(ctx *AppContext) *OfflineWimService {
	return &OfflineWimService{ctx: ctx}
}

// GetWimSession returns the current WIM servicing session state.
func (s *OfflineWimService) GetWimSession() (models.WimSession, error) {
	s.ctx.mu.Lock()
	defer s.ctx.mu.Unlock()
	return s.ctx.wimSession, nil
}

// InspectWim queries DISM /Get-WimInfo for all editions inside a WIM/ESD image.
func (s *OfflineWimService) InspectWim(wimPath string) ([]models.WimImageInfo, error) {
	images, err := s.ctx.Engine.InspectWim(wimPath)
	if err != nil {
		s.ctx.Log.Error("OfflineWIM", "Inspect failed: %v", err)
		return nil, err
	}
	s.ctx.mu.Lock()
	s.ctx.wimSession.WimPath = wimPath
	s.ctx.wimSession.Images = images
	s.ctx.wimSession.LastOperation = fmt.Sprintf("Inspected %d image index(es)", len(images))
	s.ctx.mu.Unlock()

	s.ctx.Log.Info("OfflineWIM", "Inspected %s (%d indexes)", wimPath, len(images))
	s.ctx.NotifyStateChanged("wim")
	return images, nil
}

// MountWim mounts the selected WIM index into mountDir.
func (s *OfflineWimService) MountWim(wimPath string, index int, mountDir string) (models.ActionResult, error) {
	if err := s.ctx.Engine.MountWim(wimPath, index, mountDir); err != nil {
		s.ctx.Log.Error("OfflineWIM", "Mount failed: %v", err)
		return models.ActionResult{Success: false, Message: err.Error(), Failed: 1}, err
	}
	s.ctx.mu.Lock()
	s.ctx.wimSession.WimPath = wimPath
	s.ctx.wimSession.MountDir = mountDir
	s.ctx.wimSession.MountedIndex = index
	s.ctx.wimSession.IsMounted = true
	s.ctx.wimSession.LastOperation = fmt.Sprintf("Mounted index %d at %s", index, mountDir)
	s.ctx.mu.Unlock()

	s.ctx.Log.Success("OfflineWIM", "Mounted %s (Index %d) -> %s", wimPath, index, mountDir)
	s.ctx.NotifyStateChanged("wim")
	return models.ActionResult{Success: true, Succeeded: 1, Message: fmt.Sprintf("Mounted index %d", index)}, nil
}

// ApplyOfflinePreset applies Recall/AI policies, Privacy policies, Safe Services (WSAIFabricSvc=3, DiagTrack=4),
// DISM Recall removal, and provisioned AppX removal directly to the mounted WIM.
func (s *OfflineWimService) ApplyOfflinePreset(req models.WimActionRequest) (models.ActionResult, error) {
	s.ctx.mu.Lock()
	sess := s.ctx.wimSession
	s.ctx.mu.Unlock()

	if !sess.IsMounted {
		err := fmt.Errorf("no WIM image is currently mounted")
		return models.ActionResult{Success: false, Message: err.Error(), Failed: 1}, err
	}

	res := models.ActionResult{Success: true}

	var offlineOps []models.RegistryOp
	for _, t := range s.ctx.Tweaks {
		if !t.OfflineSupported {
			continue
		}
		if t.Category == "ai" && req.ApplyRecallAndAIPolicies {
			offlineOps = append(offlineOps, t.Operations...)
		}
		if t.Category == "privacy" && req.ApplyPrivacyPolicies {
			offlineOps = append(offlineOps, t.Operations...)
		}
	}

	if len(offlineOps) > 0 {
		if err := s.ctx.Engine.ApplyOfflineRegistryOps(sess.MountDir, offlineOps); err != nil {
			res.Failed++
			res.Errors = append(res.Errors, err.Error())
			s.ctx.Log.Error("OfflineWIM", "Registry injection failed: %v", err)
		} else {
			res.Succeeded += len(offlineOps)
			s.ctx.Log.Success("OfflineWIM", "Injected %d HKLM offline policy keys", len(offlineOps))
		}
	}

	if req.DisableRecallFeature {
		if err := s.ctx.Engine.DisableOfflineFeature(sess.MountDir, "Recall"); err != nil {
			res.Failed++
			res.Errors = append(res.Errors, err.Error())
			s.ctx.Log.Error("OfflineWIM", "DISM offline Recall removal failed: %v", err)
		} else {
			res.Succeeded++
			s.ctx.Log.Success("OfflineWIM", "Removed Recall optional feature from offline WIM")
		}
	}

	if req.ApplySafeServices {
		svcMap := make(map[string]int)
		for _, svc := range s.ctx.Services {
			if svc.OfflineSupported && !svc.UpdateBlockerOnly {
				svcMap[svc.Name] = svc.RecommendedStart
			}
		}
		if err := s.ctx.Engine.ApplyOfflineServiceStarts(sess.MountDir, svcMap); err != nil {
			res.Failed++
			res.Errors = append(res.Errors, err.Error())
			s.ctx.Log.Error("OfflineWIM", "Offline service config failed: %v", err)
		} else {
			res.Succeeded += len(svcMap)
			s.ctx.Log.Success("OfflineWIM", "Configured %d offline service Start types (including WSAIFabricSvc=3)", len(svcMap))
		}
	}

	if len(req.RemoveAppIDs) > 0 {
		var patterns []string
		for _, id := range req.RemoveAppIDs {
			if app, ok := s.ctx.FindApp(id); ok && app.OfflineSupported {
				patterns = append(patterns, app.PackagePattern)
			}
		}
		if len(patterns) > 0 {
			if err := s.ctx.Engine.RemoveOfflineAppx(sess.MountDir, patterns); err != nil {
				res.Failed++
				res.Errors = append(res.Errors, err.Error())
			} else {
				res.Succeeded += len(patterns)
				s.ctx.Log.Success("OfflineWIM", "Removed %d provisioned AppX patterns from offline WIM", len(patterns))
			}
		}
	}

	if res.Failed > 0 {
		res.Success = false
	}
	res.Message = fmt.Sprintf("Offline WIM preset applied (%d operations succeeded, %d failed)", res.Succeeded, res.Failed)
	s.ctx.mu.Lock()
	s.ctx.wimSession.LastOperation = res.Message
	s.ctx.mu.Unlock()
	s.ctx.NotifyStateChanged("wim")
	return res, nil
}

// UnmountWim commits or discards changes and unmounts the WIM image.
func (s *OfflineWimService) UnmountWim(commit bool) (models.ActionResult, error) {
	s.ctx.mu.Lock()
	sess := s.ctx.wimSession
	s.ctx.mu.Unlock()

	if !sess.IsMounted {
		err := fmt.Errorf("no WIM image is currently mounted")
		return models.ActionResult{Success: false, Message: err.Error(), Failed: 1}, err
	}

	if err := s.ctx.Engine.UnmountWim(sess.MountDir, commit); err != nil {
		s.ctx.Log.Error("OfflineWIM", "Unmount failed: %v", err)
		return models.ActionResult{Success: false, Message: err.Error(), Failed: 1}, err
	}

	action := "Discarded"
	if commit {
		action = "Committed"
	}
	s.ctx.mu.Lock()
	s.ctx.wimSession.IsMounted = false
	s.ctx.wimSession.MountedIndex = 0
	s.ctx.wimSession.LastOperation = fmt.Sprintf("%s & unmounted WIM", action)
	s.ctx.mu.Unlock()

	s.ctx.Log.Success("OfflineWIM", "%s and unmounted %s", action, sess.MountDir)
	s.ctx.NotifyStateChanged("wim")
	return models.ActionResult{Success: true, Succeeded: 1, Message: fmt.Sprintf("%s and unmounted WIM", action)}, nil
}
