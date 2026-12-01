package services

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"windows11-debre/internal/models"
)

// ServiceManagerService manages Windows 11 background services, enforcing
// the hardcoded ProtectedServices keep-list, per-service Manual/Disabled overrides,
// live status queries, and timestamped backups + session-report.txt logging.
type ServiceManagerService struct {
	ctx *AppContext
}

// NewServiceManagerService creates a ServiceManagerService bound to ctx.
func NewServiceManagerService(ctx *AppContext) *ServiceManagerService {
	return &ServiceManagerService{ctx: ctx}
}

// GetServicesStatus queries each configured service's live startup type
// (Automatic, Automatic (Delayed), Manual, Disabled, NotFound) and running state (Running/Stopped).
func (s *ServiceManagerService) GetServicesStatus() ([]models.ServiceState, error) {
	out := make([]models.ServiceState, 0, len(s.ctx.Services))
	for _, svc := range s.ctx.Services {
		start, delayed, running, _ := s.ctx.Engine.GetServiceStatus(svc.Name)
		startupType := models.FormatStartType(start, delayed)
		runningState := "Stopped"
		if running {
			runningState = "Running"
		}
		optimized := false
		if start > 0 {
			optimized = (start >= svc.RecommendedStart)
		}
		out = append(out, models.ServiceState{
			ServiceDefinition: svc,
			CurrentStart:      start,
			StartupType:       startupType,
			Running:           running,
			RunningState:      runningState,
			DelayedAutoStart:  delayed,
			Optimized:         optimized,
		})
	}
	return out, nil
}

// ListServices delegates to GetServicesStatus for backwards compatibility.
func (s *ServiceManagerService) ListServices() ([]models.ServiceState, error) {
	return s.GetServicesStatus()
}

// SetServiceStartType sets a single service's Start type (2=Auto, 3=Manual, 4=Disabled).
// Blocks any service in ProtectedServices with a [SKIPPED] log entry.
func (s *ServiceManagerService) SetServiceStartType(name string, startType int) (models.ActionResult, error) {
	if models.IsProtectedService(name) {
		msg := fmt.Sprintf("[SKIPPED] Service: %s is protected (critical OS service)", name)
		s.ctx.Log.Warn("Services", "%s", msg)
		return models.ActionResult{Success: false, Message: msg, Failed: 1, Errors: []string{msg}}, fmt.Errorf("%s", msg)
	}

	svc, ok := s.ctx.FindService(name)
	if !ok {
		err := fmt.Errorf("unknown service %q", name)
		return models.ActionResult{Success: false, Message: err.Error(), Failed: 1}, err
	}
	if startType < 2 || startType > 4 {
		err := fmt.Errorf("invalid Start type %d (allowed: 2=Auto, 3=Manual, 4=Disabled)", startType)
		return models.ActionResult{Success: false, Message: err.Error(), Failed: 1}, err
	}

	prevStart, prevDelayed, _, _ := s.ctx.Engine.GetServiceStatus(svc.Name)
	beforeLabel := models.FormatStartLabelWithCode(prevStart, prevDelayed)
	afterLabel := models.FormatStartLabelWithCode(startType, false)

	if err := s.ctx.Engine.SetServiceStart(svc.Name, startType); err != nil {
		s.ctx.Log.Error("Services", "Failed setting %s to Start=%d: %v", svc.Name, startType, err)
		return models.ActionResult{Success: false, Message: err.Error(), Failed: 1}, err
	}

	targetAction := models.FormatStartType(startType, false)
	record := models.ServiceBackupRecord{
		Name:                svc.Name,
		DisplayName:         svc.DisplayName,
		PreviousStart:       prevStart,
		PreviousStartupType: beforeLabel,
		TargetStart:         startType,
		TargetAction:        targetAction,
		Timestamp:           time.Now().Format(time.RFC3339),
	}
	changeLine := fmt.Sprintf("[CHANGED] Service: %s | %s -> %s", svc.Name, beforeLabel, afterLabel)
	backupDir, reportPath := s.writeServiceBackupAndReport([]models.ServiceBackupRecord{record}, []string{changeLine})

	s.ctx.Log.Success("Services", "%s", changeLine)
	s.ctx.NotifyStateChanged("services")
	return models.ActionResult{
		Success:    true,
		Succeeded:  1,
		BackupDir:  backupDir,
		ReportPath: reportPath,
		Message:    changeLine,
	}, nil
}

// ApplyServices applies the recommendedAction for each named service.
func (s *ServiceManagerService) ApplyServices(names []string) (models.ActionResult, error) {
	return s.ApplyServicesWithOverrides(names, nil)
}

// ApplyServicesWithOverrides applies each named service using overrides[name] ("Manual" or "Disabled")
// if provided, or falls back to the service's RecommendedAction / RecommendedStart.
func (s *ServiceManagerService) ApplyServicesWithOverrides(names []string, overrides map[string]string) (models.ActionResult, error) {
	// Merge explicit names with any keys present only in overrides
	seen := make(map[string]bool)
	ordered := make([]string, 0, len(names)+len(overrides))
	for _, n := range names {
		if !seen[n] {
			seen[n] = true
			ordered = append(ordered, n)
		}
	}
	for n := range overrides {
		if !seen[n] {
			seen[n] = true
			ordered = append(ordered, n)
		}
	}

	if len(ordered) == 0 {
		return models.ActionResult{Success: true, Message: "No services selected"}, nil
	}

	var snapID string
	if s.ctx.snapshotMgr != nil {
		if snap, err := s.ctx.snapshotMgr.CreateSnapshot(fmt.Sprintf("Before optimizing %d service(s)", len(ordered))); err == nil {
			snapID = snap.ID
		}
	}

	res := models.ActionResult{Success: true, SnapshotID: snapID}
	var backupRecords []models.ServiceBackupRecord
	var reportLines []string

	for _, name := range ordered {
		if models.IsProtectedService(name) {
			skipLine := fmt.Sprintf("[SKIPPED] Service: %s is protected (critical OS service)", name)
			s.ctx.Log.Warn("Services", "%s", skipLine)
			reportLines = append(reportLines, skipLine)
			res.Errors = append(res.Errors, skipLine)
			res.Failed++
			continue
		}

		svc, ok := s.ctx.FindService(name)
		if !ok {
			errLine := fmt.Sprintf("[SKIPPED] Service: %s not found in curated catalog", name)
			s.ctx.Log.Warn("Services", "%s", errLine)
			reportLines = append(reportLines, errLine)
			res.Errors = append(res.Errors, errLine)
			res.Failed++
			continue
		}

		targetStart := svc.RecommendedStart
		targetAction := svc.RecommendedAction
		if targetAction == "" {
			targetAction = models.FormatStartType(targetStart, false)
		}
		if override, hasOverride := overrides[svc.Name]; hasOverride && strings.TrimSpace(override) != "" {
			parsedStart, err := models.ActionToStartType(override)
			if err != nil {
				res.Failed++
				res.Errors = append(res.Errors, err.Error())
				continue
			}
			targetStart = parsedStart
			targetAction = models.FormatStartType(parsedStart, false)
		}

		prevStart, prevDelayed, _, _ := s.ctx.Engine.GetServiceStatus(svc.Name)
		beforeLabel := models.FormatStartLabelWithCode(prevStart, prevDelayed)
		afterLabel := models.FormatStartLabelWithCode(targetStart, false)

		if err := s.ctx.Engine.SetServiceStart(svc.Name, targetStart); err != nil {
			res.Failed++
			res.Errors = append(res.Errors, err.Error())
			errLine := fmt.Sprintf("[ERROR] Service: %s | %v", svc.Name, err)
			reportLines = append(reportLines, errLine)
			s.ctx.Log.Error("Services", "%s", errLine)
			continue
		}

		backupRecords = append(backupRecords, models.ServiceBackupRecord{
			Name:                svc.Name,
			DisplayName:         svc.DisplayName,
			PreviousStart:       prevStart,
			PreviousStartupType: beforeLabel,
			TargetStart:         targetStart,
			TargetAction:        targetAction,
			Timestamp:           time.Now().Format(time.RFC3339),
		})

		changeLine := fmt.Sprintf("[CHANGED] Service: %s | %s -> %s", svc.Name, beforeLabel, afterLabel)
		reportLines = append(reportLines, changeLine)
		s.ctx.Log.Success("Services", "%s", changeLine)
		res.Succeeded++
	}

	if len(backupRecords) > 0 || len(reportLines) > 0 {
		res.BackupDir, res.ReportPath = s.writeServiceBackupAndReport(backupRecords, reportLines)
	}

	if res.Failed > 0 && res.Succeeded == 0 {
		res.Success = false
	}
	res.Message = fmt.Sprintf("Optimized %d service(s) (%d skipped/failed)", res.Succeeded, res.Failed)
	s.ctx.NotifyStateChanged("services")
	return res, nil
}

// RestoreServices resets each named service to its Windows DefaultStart.
func (s *ServiceManagerService) RestoreServices(names []string) (models.ActionResult, error) {
	res := models.ActionResult{Success: true}
	var reportLines []string

	for _, name := range names {
		if models.IsProtectedService(name) {
			skipLine := fmt.Sprintf("[SKIPPED] Service: %s is protected (critical OS service)", name)
			s.ctx.Log.Warn("Services", "%s", skipLine)
			reportLines = append(reportLines, skipLine)
			continue
		}
		svc, ok := s.ctx.FindService(name)
		if !ok {
			res.Failed++
			res.Errors = append(res.Errors, fmt.Sprintf("unknown service %q", name))
			continue
		}

		prevStart, prevDelayed, _, _ := s.ctx.Engine.GetServiceStatus(svc.Name)
		beforeLabel := models.FormatStartLabelWithCode(prevStart, prevDelayed)
		afterLabel := models.FormatStartLabelWithCode(svc.DefaultStart, false)

		if err := s.ctx.Engine.SetServiceStart(svc.Name, svc.DefaultStart); err != nil {
			res.Failed++
			res.Errors = append(res.Errors, err.Error())
			continue
		}
		res.Succeeded++
		line := fmt.Sprintf("[CHANGED] Service: %s | %s -> %s (Restored Default)", svc.Name, beforeLabel, afterLabel)
		reportLines = append(reportLines, line)
		s.ctx.Log.Info("Services", "%s", line)
	}

	if len(reportLines) > 0 {
		_, res.ReportPath = s.writeServiceBackupAndReport(nil, reportLines)
	}

	if res.Failed > 0 {
		res.Success = false
	}
	res.Message = fmt.Sprintf("Restored %d service(s) (%d failed)", res.Succeeded, res.Failed)
	s.ctx.NotifyStateChanged("services")
	return res, nil
}

func (s *ServiceManagerService) writeServiceBackupAndReport(records []models.ServiceBackupRecord, lines []string) (string, string) {
	ts := time.Now().Format("20060102-150405.000")
	dataDir := s.ctx.Engine.GetDataDir()
	backupDir := filepath.Join(dataDir, "backups", ts)
	_ = os.MkdirAll(backupDir, 0755)

	if len(records) > 0 {
		if data, err := json.MarshalIndent(records, "", "  "); err == nil {
			_ = os.WriteFile(filepath.Join(backupDir, "services.json"), data, 0644)
		}
	}

	reportBody := fmt.Sprintf("Windows11-debre Session Report (%s)\n%s\n",
		time.Now().Format(time.RFC3339),
		strings.Join(lines, "\n"),
	)
	backupReportPath := filepath.Join(backupDir, "session-report.txt")
	_ = os.WriteFile(backupReportPath, []byte(reportBody), 0644)

	rootReportPath := filepath.Join(dataDir, "session-report.txt")
	if f, err := os.OpenFile(rootReportPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644); err == nil {
		_, _ = f.WriteString(reportBody + "\n")
		_ = f.Close()
	}

	return backupDir, rootReportPath
}
