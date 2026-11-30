package services_test

import (
	"testing"

	"windows11-debre/config"
	"windows11-debre/internal/logger"
	"windows11-debre/internal/models"
	"windows11-debre/internal/platform"
	"windows11-debre/internal/policyguard"
	"windows11-debre/internal/services"
)

func setupTestSuite(t *testing.T) (
	*platform.NonWindowsEngine,
	*services.AppContext,
	*services.TweakService,
	*services.ServiceManagerService,
	*services.UpdateBlockerService,
	*services.OfflineWimService,
	*services.SnapshotService,
) {
	t.Helper()
	eng := platform.NewSimulatorEngine(t.TempDir())
	log := logger.New()
	ctx, err := services.NewAppContext(eng, log)
	if err != nil {
		t.Fatalf("NewAppContext failed: %v", err)
	}
	snapSvc := services.NewSnapshotService(ctx)
	tweakSvc := services.NewTweakService(ctx)
	svcMgr := services.NewServiceManagerService(ctx)
	updSvc := services.NewUpdateBlockerService(ctx)
	wimSvc := services.NewOfflineWimService(ctx)
	return eng, ctx, tweakSvc, svcMgr, updSvc, wimSvc, snapSvc
}

func TestConfigCatalogsAndAISubsystems(t *testing.T) {
	tweaks, err := config.LoadTweaks()
	if err != nil || len(tweaks) == 0 {
		t.Fatalf("LoadTweaks failed: %v", err)
	}
	svcs, err := config.LoadServices()
	if err != nil || len(svcs) == 0 {
		t.Fatalf("LoadServices failed: %v", err)
	}
	apps, err := config.LoadApps()
	if err != nil || len(apps) == 0 {
		t.Fatalf("LoadApps failed: %v", err)
	}

	// Verify WSAIFabricSvc in config/services.json with Safe Manual (3) default
	foundWSAI := false
	for _, s := range svcs {
		if s.Name == "WSAIFabricSvc" {
			foundWSAI = true
			if s.RecommendedStart != 3 || s.AllowDisable {
				t.Fatalf("WSAIFabricSvc must default to Manual (3) and disallow hard-disable, got Start=%d AllowDisable=%v", s.RecommendedStart, s.AllowDisable)
			}
		}
		// Verify Safe Service Defaults invariant across entire catalog
		if s.Category != "telemetry" && !s.UpdateBlockerOnly {
			if s.RecommendedStart != 3 || s.AllowDisable {
				t.Fatalf("Service %s violates Safe Service Defaults: RecommendedStart=%d AllowDisable=%v", s.Name, s.RecommendedStart, s.AllowDisable)
			}
		}
	}
	if !foundWSAI {
		t.Fatal("WSAIFabricSvc missing from config/services.json")
	}

	// Verify Windows Recall & Click to Do policy locks + DISM Recall feature in config/tweaks.json
	foundRecallPolicy := false
	foundRecallDism := false
	for _, tw := range tweaks {
		if tw.ID == "ai-recall-policy" {
			foundRecallPolicy = true
			hasDisableAI := false
			hasAllowRecall := false
			for _, op := range tw.Operations {
				if op.Hive == "HKLM" && op.Name == "DisableAIDataAnalysis" && op.Value == "1" {
					hasDisableAI = true
				}
				if op.Hive == "HKLM" && op.Name == "AllowRecallEnablement" && op.Value == "0" {
					hasAllowRecall = true
				}
			}
			if !hasDisableAI || !hasAllowRecall {
				t.Fatal("ai-recall-policy missing DisableAIDataAnalysis=1 or AllowRecallEnablement=0")
			}
		}
		if tw.ID == "ai-recall-dism" && tw.DismFeature == "Recall" && tw.OfflineSupported {
			foundRecallDism = true
		}
	}
	if !foundRecallPolicy || !foundRecallDism {
		t.Fatalf("missing Recall tweaks: policy=%v dism=%v", foundRecallPolicy, foundRecallDism)
	}
}

func TestSafeServiceDefaultsEnforcement(t *testing.T) {
	_, _, _, svcMgr, _, _, _ := setupTestSuite(t)

	// Attempting to hard-disable WSAIFabricSvc or SysMain (Start=4) must be rejected
	if res, err := svcMgr.SetServiceStartType("WSAIFabricSvc", 4); err == nil || res.Success {
		t.Fatal("expected SetServiceStartType(WSAIFabricSvc, 4) to be rejected by Safe Service Defaults")
	}
	if res, err := svcMgr.SetServiceStartType("SysMain", 4); err == nil || res.Success {
		t.Fatal("expected SetServiceStartType(SysMain, 4) to be rejected by Safe Service Defaults")
	}

	// Setting WSAIFabricSvc to Manual (3) must succeed
	if res, err := svcMgr.SetServiceStartType("WSAIFabricSvc", 3); err != nil || !res.Success {
		t.Fatalf("expected WSAIFabricSvc=3 to succeed, got err=%v", err)
	}

	// Telemetry services (DiagTrack, dmwappushservice) ARE allowed to be Disabled (Start=4)
	if res, err := svcMgr.SetServiceStartType("DiagTrack", 4); err != nil || !res.Success {
		t.Fatalf("expected DiagTrack=4 to succeed, got err=%v", err)
	}
}

func TestPolicyGuardLifecycleAndRollback(t *testing.T) {
	eng, _, tweakSvc, _, updSvc, _, snapSvc := setupTestSuite(t)

	// 1. Take initial snapshot before PolicyGuard is enabled
	initialSnap, err := snapSvc.CreateSnapshot("Clean Baseline")
	if err != nil {
		t.Fatalf("CreateSnapshot failed: %v", err)
	}
	if initialSnap.PolicyGuardEnabled {
		t.Fatal("expected initial snapshot PolicyGuardEnabled=false")
	}

	// 2. Apply Recall & Copilot policies
	if res, err := tweakSvc.ApplyTweaks([]string{"ai-recall-policy", "ai-copilot"}); err != nil || !res.Success {
		t.Fatalf("ApplyTweaks failed: %v", err)
	}

	// 3. Enable PolicyGuard Scheduled Task
	if res, err := updSvc.SetPolicyGuard(true); err != nil || !res.Success {
		t.Fatalf("SetPolicyGuard(true) failed: %v", err)
	}
	status, _ := updSvc.GetPolicyGuardStatus()
	if !status.Registered || status.EnforcedKeyCount == 0 {
		t.Fatalf("expected PolicyGuard registered with >0 keys, got %+v", status)
	}

	// 4. Simulate a Windows Update wiping out DisableAIDataAnalysis, then run headless PolicyGuard
	_ = eng.DeleteRegistryValue("HKLM", `SOFTWARE\Policies\Microsoft\Windows\WindowsAI`, "DisableAIDataAnalysis")
	if err := policyguard.RunHeadlessEnforcement(eng); err != nil {
		t.Fatalf("RunHeadlessEnforcement failed: %v", err)
	}
	exists, val, _ := eng.ReadRegistryValue("HKLM", `SOFTWARE\Policies\Microsoft\Windows\WindowsAI`, "DisableAIDataAnalysis", "DWORD")
	if !exists || val != "1" {
		t.Fatalf("expected PolicyGuard to restore DisableAIDataAnalysis=1, got exists=%v val=%q", exists, val)
	}

	// 5. Rollback to initial snapshot and verify PolicyGuard is cleanly unregistered
	if res, err := snapSvc.RollbackSnapshot(initialSnap.ID); err != nil || !res.Success {
		t.Fatalf("RollbackSnapshot failed: %v", err)
	}
	regAfter, _ := eng.GetPolicyGuardTaskRegistered()
	if regAfter {
		t.Fatal("expected PolicyGuard Scheduled Task to be cleanly unregistered after rollback")
	}
}

func TestOfflineWimLifecycle(t *testing.T) {
	_, _, _, _, _, wimSvc, _ := setupTestSuite(t)

	images, err := wimSvc.InspectWim(`D:\sources\install.wim`)
	if err != nil || len(images) == 0 {
		t.Fatalf("InspectWim failed: %v", err)
	}

	if res, err := wimSvc.MountWim(`D:\sources\install.wim`, 6, `C:\WimMount`); err != nil || !res.Success {
		t.Fatalf("MountWim failed: %v", err)
	}

	res, err := wimSvc.ApplyOfflinePreset(models.WimActionRequest{
		ApplyRecallAndAIPolicies: true,
		ApplyPrivacyPolicies:     true,
		DisableRecallFeature:     true,
		ApplySafeServices:        true,
		RemoveAppIDs:             []string{"copilot-app", "clipchamp"},
	})
	if err != nil || !res.Success {
		t.Fatalf("ApplyOfflinePreset failed: %v (%+v)", err, res)
	}

	if res, err := wimSvc.UnmountWim(true); err != nil || !res.Success {
		t.Fatalf("UnmountWim failed: %v", err)
	}
}
