package services

import (
	"sync"

	"windows11-debre/config"
	"windows11-debre/internal/logger"
	"windows11-debre/internal/models"
	"windows11-debre/internal/platform"
)

// AppContext holds shared dependencies injected into all Wails v3 services.
type AppContext struct {
	Engine       platform.Engine
	Log          *logger.Logger
	Tweaks       []models.TweakDefinition
	Services     []models.ServiceDefinition
	Apps         []models.AppDefinition
	EmitEvent    func(name string, payload any)
	mu           sync.Mutex
	snapshotMgr  *SnapshotService
	wimSession   models.WimSession
}

// NewAppContext initializes the shared application context and loads embedded catalogs.
func NewAppContext(engine platform.Engine, log *logger.Logger) (*AppContext, error) {
	tweaks, err := config.LoadTweaks()
	if err != nil {
		return nil, err
	}
	svcs, err := config.LoadServices()
	if err != nil {
		return nil, err
	}
	apps, err := config.LoadApps()
	if err != nil {
		return nil, err
	}

	ctx := &AppContext{
		Engine:   engine,
		Log:      log,
		Tweaks:   tweaks,
		Services: svcs,
		Apps:     apps,
	}
	return ctx, nil
}

// NotifyStateChanged emits a Wails event telling the UI to refresh data.
func (c *AppContext) NotifyStateChanged(area string) {
	if c.EmitEvent != nil {
		c.EmitEvent("debre:state-changed", area)
	}
}

// NotifyProgress emits a progress update for long-running operations.
func (c *AppContext) NotifyProgress(task string, current, total int, message string) {
	if c.EmitEvent != nil {
		c.EmitEvent("debre:progress", models.ProgressEvent{
			Task:    task,
			Current: current,
			Total:   total,
			Message: message,
		})
	}
}

func (c *AppContext) FindTweak(id string) (models.TweakDefinition, bool) {
	for _, t := range c.Tweaks {
		if t.ID == id {
			return t, true
		}
	}
	return models.TweakDefinition{}, false
}

func (c *AppContext) FindService(name string) (models.ServiceDefinition, bool) {
	for _, s := range c.Services {
		if s.Name == name {
			return s, true
		}
	}
	return models.ServiceDefinition{}, false
}

func (c *AppContext) FindApp(id string) (models.AppDefinition, bool) {
	for _, a := range c.Apps {
		if a.ID == id {
			return a, true
		}
	}
	return models.AppDefinition{}, false
}

// CollectAllManagedRegistryOps gathers all registry operations across tweaks and update policies
// so snapshots can capture complete pre-change state.
func (c *AppContext) CollectAllManagedRegistryOps() []models.RegistryOp {
	seen := make(map[string]bool)
	var ops []models.RegistryOp
	add := func(op models.RegistryOp) {
		k := op.Hive + `\` + op.Path + `\` + op.Name
		if !seen[k] {
			seen[k] = true
			ops = append(ops, op)
		}
	}
	for _, t := range c.Tweaks {
		for _, op := range t.Operations {
			add(op)
		}
	}
	for _, op := range updatePolicyRegistryOps() {
		add(op)
	}
	return ops
}

func updatePolicyRegistryOps() []models.RegistryOp {
	return []models.RegistryOp{
		{Hive: "HKLM", Path: `SOFTWARE\Policies\Microsoft\Windows\WindowsUpdate`, Name: "TargetReleaseVersion", Type: "DWORD"},
		{Hive: "HKLM", Path: `SOFTWARE\Policies\Microsoft\Windows\WindowsUpdate`, Name: "TargetReleaseVersionInfo", Type: "SZ"},
		{Hive: "HKLM", Path: `SOFTWARE\Policies\Microsoft\Windows\WindowsUpdate`, Name: "ProductVersion", Type: "SZ"},
		{Hive: "HKLM", Path: `SOFTWARE\Policies\Microsoft\Windows\WindowsUpdate`, Name: "ExcludeWUDriversInQualityUpdate", Type: "DWORD"},
		{Hive: "HKLM", Path: `SOFTWARE\Policies\Microsoft\Windows\WindowsUpdate\AU`, Name: "NoAutoRebootWithLoggedOnUsers", Type: "DWORD"},
		{Hive: "HKLM", Path: `SOFTWARE\Policies\Microsoft\Windows\WindowsUpdate\AU`, Name: "AUOptions", Type: "DWORD"},
		{Hive: "HKLM", Path: `SOFTWARE\Policies\Microsoft\Windows\DeliveryOptimization`, Name: "DODownloadMode", Type: "DWORD"},
	}
}
