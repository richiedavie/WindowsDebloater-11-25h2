package services

import (
	"fmt"

	"windows11-debre/internal/models"
)

// AppXService lists and removes pre-installed UWP/AppX bloatware packages.
type AppXService struct {
	ctx *AppContext
}

// NewAppXService creates an AppXService bound to ctx.
func NewAppXService(ctx *AppContext) *AppXService {
	return &AppXService{ctx: ctx}
}

// ListApps returns all curated AppX bloatware entries with live installation state.
func (s *AppXService) ListApps() ([]models.AppState, error) {
	return s.ctx.Engine.ListInstalledApps(s.ctx.Apps)
}

// RemoveApps uninstalls and deprovisions the requested AppX IDs.
func (s *AppXService) RemoveApps(ids []string) (models.ActionResult, error) {
	if len(ids) == 0 {
		return models.ActionResult{Success: true, Message: "No apps selected"}, nil
	}

	res := models.ActionResult{Success: true}
	for i, id := range ids {
		app, ok := s.ctx.FindApp(id)
		if !ok {
			res.Failed++
			res.Errors = append(res.Errors, fmt.Sprintf("unknown app %q", id))
			continue
		}
		s.ctx.NotifyProgress("appx", i+1, len(ids), "Removing "+app.Name)
		if err := s.ctx.Engine.RemoveApp(app.PackagePattern); err != nil {
			res.Failed++
			res.Errors = append(res.Errors, err.Error())
			s.ctx.Log.Error("AppX", "Failed removing %s: %v", app.Name, err)
			continue
		}
		res.Succeeded++
		s.ctx.Log.Success("AppX", "Removed %s (%s)", app.Name, app.PackagePattern)
	}

	if res.Failed > 0 {
		res.Success = false
	}
	res.Message = fmt.Sprintf("Removed %d app(s) (%d failed)", res.Succeeded, res.Failed)
	s.ctx.NotifyStateChanged("apps")
	return res, nil
}
