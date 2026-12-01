package services_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"windows11-debre/internal/models"
)

func TestProtectedServicesKeepListBlocksCriticalServices(t *testing.T) {
	eng, ctx, _, svcMgr, _, _, _ := setupTestSuite(t)
	sysSvc := newTestSystemService(ctx, svcMgr)

	critical := []string{
		"RpcSs", "DcomLaunch", "WinDefend", "BFE", "mpssvc",
		"CryptSvc", "EventLog", "PlugPlay", "nsi", "Dhcp",
		"Dnscache", "UserManager", "Schedule", "ProfSvc",
	}

	for _, name := range critical {
		if !models.IsProtectedService(name) {
			t.Fatalf("expected IsProtectedService(%q) == true", name)
		}
		res, err := svcMgr.SetServiceStartType(name, 4)
		if err == nil || res.Success {
			t.Fatalf("expected SetServiceStartType(%q, 4) to be blocked", name)
		}
	}

	// Verify ExecutePlan logs [SKIPPED] and leaves RpcSs untouched
	beforeStart, _, _ := eng.GetServiceStart("RpcSs")
	res, err := sysSvc.ExecutePlan(models.ExecutionPlan{
		ServiceNames: []string{"RpcSs", "WinDefend"},
	})
	if err != nil {
		t.Fatalf("ExecutePlan returned unexpected error: %v", err)
	}
	if res.Succeeded != 0 || res.Failed != 2 {
		t.Fatalf("expected 0 succeeded and 2 skipped/failed, got %+v", res)
	}
	afterStart, _, _ := eng.GetServiceStart("RpcSs")
	if afterStart != beforeStart {
		t.Fatalf("RpcSs start changed from %d to %d despite protection", beforeStart, afterStart)
	}

	foundSkipped := false
	for _, entry := range ctx.Log.Entries() {
		if strings.Contains(entry.Message, "[SKIPPED]") && strings.Contains(entry.Message, "RpcSs") {
			foundSkipped = true
			break
		}
	}
	if !foundSkipped {
		t.Fatal("expected [SKIPPED] log entry for protected service RpcSs")
	}
}

func TestScanSystemAndLiveServiceStatus(t *testing.T) {
	_, ctx, _, svcMgr, _, _, _ := setupTestSuite(t)
	sysSvc := newTestSystemService(ctx, svcMgr)

	scan, err := sysSvc.ScanSystem()
	if err != nil {
		t.Fatalf("ScanSystem failed: %v", err)
	}
	if len(scan.Services) != 20 {
		t.Fatalf("expected 20 services in ScanSystem, got %d", len(scan.Services))
	}

	var wsai, maps *models.ServiceState
	for i := range scan.Services {
		if scan.Services[i].Name == "WSAIFabricSvc" {
			wsai = &scan.Services[i]
		}
		if scan.Services[i].Name == "MapsBroker" {
			maps = &scan.Services[i]
		}
	}
	if wsai == nil || wsai.StartupType != "Automatic" || wsai.RunningState != "Running" {
		t.Fatalf("expected WSAIFabricSvc Running • Automatic, got %+v", wsai)
	}
	if maps == nil || maps.StartupType != "Automatic (Delayed)" {
		t.Fatalf("expected MapsBroker Automatic (Delayed), got %+v", maps)
	}
}

func TestExecutePlanWithServiceOverridesAndBackups(t *testing.T) {
	eng, ctx, _, svcMgr, _, _, snapSvc := setupTestSuite(t)
	sysSvc := newTestSystemService(ctx, svcMgr)

	// Override WSAIFabricSvc -> Disabled (4) and MapsBroker -> Manual (3)
	res, err := sysSvc.ExecutePlan(models.ExecutionPlan{
		ServiceNames: []string{"WSAIFabricSvc", "MapsBroker"},
		ServiceOverrides: map[string]string{
			"WSAIFabricSvc": "Disabled",
			"MapsBroker":    "Manual",
		},
	})
	if err != nil || !res.Success {
		t.Fatalf("ExecutePlan failed: %v (%+v)", err, res)
	}

	wsaiStart, _, _ := eng.GetServiceStart("WSAIFabricSvc")
	if wsaiStart != 4 {
		t.Fatalf("expected WSAIFabricSvc Start=4 (Disabled override), got %d", wsaiStart)
	}
	mapsStart, _, _ := eng.GetServiceStart("MapsBroker")
	if mapsStart != 3 {
		t.Fatalf("expected MapsBroker Start=3 (Manual override), got %d", mapsStart)
	}

	// Verify backups/<Timestamp>/services.json exists and contains pre-change records
	if res.BackupDir == "" {
		t.Fatal("expected BackupDir to be populated on ActionResult")
	}
	backupBytes, err := os.ReadFile(filepath.Join(res.BackupDir, "services.json"))
	if err != nil {
		t.Fatalf("failed reading services.json backup: %v", err)
	}
	var records []models.ServiceBackupRecord
	if err := json.Unmarshal(backupBytes, &records); err != nil || len(records) != 2 {
		t.Fatalf("unexpected services.json records: err=%v len=%d", err, len(records))
	}

	// Verify session-report.txt contains [CHANGED] lines
	reportBytes, err := os.ReadFile(res.ReportPath)
	if err != nil {
		t.Fatalf("failed reading session-report.txt: %v", err)
	}
	reportStr := string(reportBytes)
	if !strings.Contains(reportStr, "[CHANGED] Service: WSAIFabricSvc | Automatic (2) -> Disabled (4)") {
		t.Fatalf("session-report.txt missing expected WSAIFabricSvc change line:\n%s", reportStr)
	}
	if !strings.Contains(reportStr, "[CHANGED] Service: MapsBroker | Automatic (Delayed) (2) -> Manual (3)") {
		t.Fatalf("session-report.txt missing expected MapsBroker change line:\n%s", reportStr)
	}

	// Verify full rollback via SnapshotService restores original Start=2 for both
	if rb, err := snapSvc.RollbackSnapshot(res.SnapshotID); err != nil || !rb.Success {
		t.Fatalf("RollbackSnapshot failed: %v", err)
	}
	wsaiRestored, _, _ := eng.GetServiceStart("WSAIFabricSvc")
	mapsRestored, _, _ := eng.GetServiceStart("MapsBroker")
	if wsaiRestored != 2 || mapsRestored != 2 {
		t.Fatalf("expected rollback to restore Start=2, got WSAIFabricSvc=%d MapsBroker=%d", wsaiRestored, mapsRestored)
	}
}
