package services

import (
	"fmt"

	"windows11-debre/internal/models"
)

// ServiceManagerService manages Windows background services while strictly enforcing
// Safe Service Defaults (Manual=3 for non-critical services; Disabled=4 reserved
// strictly for telemetry and the Update Blocker module).
type ServiceManagerService struct {
	ctx *AppContext
}

// NewServiceManagerService creates a ServiceManagerService bound to ctx.
func NewServiceManagerService(ctx *AppContext) *ServiceManagerService {
	return &ServiceManagerService{ctx: ctx}
}

// ListServices returns all curated services from config/services.json with live state.
func (s *ServiceManagerService) ListServices() ([]models.ServiceState, error) {
	out := make([]models.ServiceState, 0, len(s.ctx.Services))
	for _, svc := range s.ctx.Services {
		start, running, _ := s.ctx.Engine.GetServiceStart(svc.Name)
		optimized := false
		if start > 0 {
			optimized = (start >= svc.RecommendedStart)
		}
		out = append(out, models.ServiceState{
			ServiceDefinition: svc,
			CurrentStart:      start,
			Running:           running,
			Optimized:         optimized,
		})
	}
	return out, nil
}

// SetServiceStartType sets a service's Start type (2=Auto, 3=Manual, 4=Disabled).
// Enforces Safe Service Defaults: rejects Start=4 unless svc.AllowDisable is true.
func (s *ServiceManagerService) SetServiceStartType(name string, startType int) (models.ActionResult, error) {
	svc, ok := s.ctx.FindService(name)
	if !ok {
		err := fmt.Errorf("unknown service %q", name)
		return models.ActionResult{Success: false, Message: err.Error(), Failed: 1}, err
	}
	if startType < 2 || startType > 4 {
		err := fmt.Errorf("invalid Start type %d (allowed: 2=Auto, 3=Manual, 4=Disabled)", startType)
		return models.ActionResult{Success: false, Message: err.Error(), Failed: 1}, err
	}
	if startType == 4 && !svc.AllowDisable {
		err := fmt.Errorf("safe service policy: %s cannot be hard-disabled (Start=4); use Manual (Start=3) instead", svc.Name)
		s.ctx.Log.Warn("Services", "%s", err.Error())
		return models.ActionResult{Success: false, Message: err.Error(), Failed: 1}, err
	}

	if err := s.ctx.Engine.SetServiceStart(svc.Name, startType); err != nil {
		s.ctx.Log.Error("Services", "Failed setting %s to Start=%d: %v", svc.Name, startType, err)
		return models.ActionResult{Success: false, Message: err.Error(), Failed: 1}, err
	}

	s.ctx.Log.Success("Services", "Set %s (%s) Start=%d", svc.Name, svc.DisplayName, startType)
	s.ctx.NotifyStateChanged("services")
	return models.ActionResult{
		Success:   true,
		Succeeded: 1,
		Message:   fmt.Sprintf("Set %s Start=%d", svc.Name, startType),
	}, nil
}

// ApplyServices sets each named service to its RecommendedStart (3=Manual for
// WSAIFabricSvc and non-critical services; 4=Disabled only for telemetry).
func (s *ServiceManagerService) ApplyServices(names []string) (models.ActionResult, error) {
	if len(names) == 0 {
		return models.ActionResult{Success: true, Message: "No services selected"}, nil
	}

	var snapID string
	if s.ctx.snapshotMgr != nil {
		if snap, err := s.ctx.snapshotMgr.CreateSnapshot(fmt.Sprintf("Before optimizing %d service(s)", len(names))); err == nil {
			snapID = snap.ID
		}
	}

	res := models.ActionResult{Success: true, SnapshotID: snapID}
	for _, name := range names {
		svc, ok := s.ctx.FindService(name)
		if !ok {
			res.Failed++
			res.Errors = append(res.Errors, fmt.Sprintf("unknown service %q", name))
			continue
		}
		targetStart := svc.RecommendedStart
		if targetStart == 4 && !svc.AllowDisable {
			targetStart = 3
		}
		if err := s.ctx.Engine.SetServiceStart(svc.Name, targetStart); err != nil {
			res.Failed++
			res.Errors = append(res.Errors, err.Error())
			s.ctx.Log.Error("Services", "Failed optimizing %s: %v", svc.Name, err)
			continue
		}
		res.Succeeded++
		s.ctx.Log.Success("Services", "Optimized %s -> Start=%d", svc.Name, targetStart)
	}

	if res.Failed > 0 {
		res.Success = false
	}
	res.Message = fmt.Sprintf("Optimized %d service(s) (%d failed)", res.Succeeded, res.Failed)
	s.ctx.NotifyStateChanged("services")
	return res, nil
}

// RestoreServices resets each named service to its Windows DefaultStart.
func (s *ServiceManagerService) RestoreServices(names []string) (models.ActionResult, error) {
	res := models.ActionResult{Success: true}
	for _, name := range names {
		svc, ok := s.ctx.FindService(name)
		if !ok {
			res.Failed++
			res.Errors = append(res.Errors, fmt.Sprintf("unknown service %q", name))
			continue
		}
		if err := s.ctx.Engine.SetServiceStart(svc.Name, svc.DefaultStart); err != nil {
			res.Failed++
			res.Errors = append(res.Errors, err.Error())
			continue
		}
		res.Succeeded++
		s.ctx.Log.Info("Services", "Restored %s -> Start=%d", svc.Name, svc.DefaultStart)
	}

	if res.Failed > 0 {
		res.Success = false
	}
	res.Message = fmt.Sprintf("Restored %d service(s) (%d failed)", res.Succeeded, res.Failed)
	s.ctx.NotifyStateChanged("services")
	return res, nil
}
