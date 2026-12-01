//go:build !windows

package platform

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"

	"windows11-debre/config"
	"windows11-debre/internal/models"
)

type simRegistryEntry struct {
	Type  string `json:"type"`
	Value string `json:"value"`
}

type simServiceEntry struct {
	Start   int  `json:"start"`
	Delayed bool `json:"delayed"`
	Running bool `json:"running"`
}

type simAppEntry struct {
	Installed   bool   `json:"installed"`
	Provisioned bool   `json:"provisioned"`
	FullName    string `json:"fullName"`
}

type simState struct {
	Registry       map[string]simRegistryEntry `json:"registry"`
	Services       map[string]simServiceEntry  `json:"services"`
	Features       map[string]string           `json:"features"`
	Apps           map[string]simAppEntry      `json:"apps"`
	PolicyGuardReg bool                        `json:"policyGuardReg"`
	WimMounted     bool                        `json:"wimMounted"`
	WimPath        string                      `json:"wimPath"`
	WimMountDir    string                      `json:"wimMountDir"`
	WimIndex       int                         `json:"wimIndex"`
	WimRegistry    map[string]simRegistryEntry `json:"wimRegistry"`
	WimServices    map[string]int              `json:"wimServices"`
	WimFeatures    map[string]string           `json:"wimFeatures"`
	WimRemovedApps []string                    `json:"wimRemovedApps"`
}

// NonWindowsEngine provides a faithful stateful simulator on Linux/macOS so
// the Wails desktop UI and unit tests run interactively without Windows.
type NonWindowsEngine struct {
	mu      sync.Mutex
	dataDir string
	state   simState
}

// NewEngine creates the platform engine for non-Windows hosts.
func NewEngine() Engine {
	return NewSimulatorEngine("")
}

// NewSimulatorEngine creates a simulator persisted in customDir (or default user data dir).
func NewSimulatorEngine(customDir string) *NonWindowsEngine {
	dir := customDir
	if dir == "" {
		home, _ := os.UserHomeDir()
		if home == "" {
			home = os.TempDir()
		}
		dir = filepath.Join(home, ".local", "share", "windows11-debre")
	}
	_ = os.MkdirAll(dir, 0755)
	eng := &NonWindowsEngine{dataDir: dir}
	eng.loadOrInit()
	return eng
}

func (e *NonWindowsEngine) statePath() string {
	return filepath.Join(e.dataDir, "sim-state.json")
}

func (e *NonWindowsEngine) loadOrInit() {
	data, err := os.ReadFile(e.statePath())
	if err == nil {
		if json.Unmarshal(data, &e.state) == nil && e.state.Registry != nil {
			return
		}
	}

	e.state = simState{
		Registry: map[string]simRegistryEntry{
			`HKCU\SOFTWARE\MICROSOFT\WINDOWS\CURRENTVERSION\CONTENTDELIVERYMANAGER\SUBSCRIBEDCONTENT-338388ENABLED`: {Type: "DWORD", Value: "1"},
			`HKCU\SOFTWARE\MICROSOFT\WINDOWS\CURRENTVERSION\CONTENTDELIVERYMANAGER\SUBSCRIBEDCONTENT-338389ENABLED`: {Type: "DWORD", Value: "1"},
			`HKCU\SOFTWARE\MICROSOFT\WINDOWS\CURRENTVERSION\CONTENTDELIVERYMANAGER\SYSTEMPANESUGGESTIONSENABLED`:    {Type: "DWORD", Value: "1"},
			`HKCU\SOFTWARE\MICROSOFT\WINDOWS\CURRENTVERSION\CONTENTDELIVERYMANAGER\SILENTINSTALLEDAPPSENABLED`:      {Type: "DWORD", Value: "1"},
			`HKCU\SOFTWARE\MICROSOFT\WINDOWS\CURRENTVERSION\EXPLORER\ADVANCED\HIDEFILEEXT`:                          {Type: "DWORD", Value: "1"},
		},
		Services: make(map[string]simServiceEntry),
		Features: map[string]string{
			"Recall": "Enabled",
		},
		Apps:        make(map[string]simAppEntry),
		WimRegistry: make(map[string]simRegistryEntry),
		WimServices: make(map[string]int),
		WimFeatures: map[string]string{"Recall": "Enabled"},
	}

	if svcs, err := config.LoadServices(); err == nil {
		for _, s := range svcs {
			delayed := (s.Name == "MapsBroker" && s.DefaultStart == 2)
			e.state.Services[s.Name] = simServiceEntry{
				Start:   s.DefaultStart,
				Delayed: delayed,
				Running: s.DefaultStart == 2,
			}
		}
	}
	// Core Update Blocker services also tracked for UpdateBlockerService & Snapshots
	if _, ok := e.state.Services["wuauserv"]; !ok {
		e.state.Services["wuauserv"] = simServiceEntry{Start: 3, Running: false}
	}
	if _, ok := e.state.Services["UsoSvc"]; !ok {
		e.state.Services["UsoSvc"] = simServiceEntry{Start: 2, Delayed: true, Running: true}
	}
	// Also seed critical protected services so tests can verify ProtectedServices blocks them
	for _, crit := range []string{"RpcSs", "WinDefend", "EventLog"} {
		if _, ok := e.state.Services[crit]; !ok {
			e.state.Services[crit] = simServiceEntry{Start: 2, Running: true}
		}
	}
	if apps, err := config.LoadApps(); err == nil {
		for _, a := range apps {
			e.state.Apps[a.ID] = simAppEntry{
				Installed:   true,
				Provisioned: true,
				FullName:    a.PackagePattern + "_2026.1.0.0_x64__8wekyb3d8bbwe",
			}
		}
	}
	e.saveLocked()
}

func (e *NonWindowsEngine) saveLocked() {
	data, err := json.MarshalIndent(e.state, "", "  ")
	if err != nil {
		return
	}
	_ = os.WriteFile(e.statePath(), data, 0644)
}

func regKey(hive, path, name string) string {
	return strings.ToUpper(hive + `\` + path + `\` + name)
}

func (e *NonWindowsEngine) IsSimulated() bool { return true }
func (e *NonWindowsEngine) IsAdmin() bool     { return true }
func (e *NonWindowsEngine) GetDataDir() string {
	return e.dataDir
}

func (e *NonWindowsEngine) GetSystemInfo() (models.SystemInfo, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	host, _ := os.Hostname()
	if host == "" {
		host = "WIN11-SIMULATOR"
	}
	recall := e.state.Features["Recall"]
	if recall == "" {
		recall = "Enabled"
	}
	return models.SystemInfo{
		OSName:             "Windows 11 Pro 24H2 (Linux Simulator)",
		OSVersion:          "24H2",
		BuildNumber:        26100,
		Architecture:       runtime.GOARCH,
		Hostname:           host,
		IsAdmin:            true,
		IsSimulated:        true,
		DataDir:            e.dataDir,
		PolicyGuardActive:  e.state.PolicyGuardReg,
		RecallFeatureState: recall,
	}, nil
}

func (e *NonWindowsEngine) ReadRegistryValue(hive, path, name, _ string) (bool, string, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	entry, ok := e.state.Registry[regKey(hive, path, name)]
	if !ok {
		return false, "", nil
	}
	return true, entry.Value, nil
}

func (e *NonWindowsEngine) WriteRegistryValue(hive, path, name, valueType, value string) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.state.Registry[regKey(hive, path, name)] = simRegistryEntry{Type: valueType, Value: value}
	e.saveLocked()
	return nil
}

func (e *NonWindowsEngine) DeleteRegistryValue(hive, path, name string) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	delete(e.state.Registry, regKey(hive, path, name))
	e.saveLocked()
	return nil
}

func (e *NonWindowsEngine) GetServiceStart(name string) (int, bool, error) {
	start, _, running, err := e.GetServiceStatus(name)
	return start, running, err
}

func (e *NonWindowsEngine) GetServiceStatus(name string) (int, bool, bool, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	st, ok := e.state.Services[name]
	if !ok {
		return -1, false, false, nil
	}
	return st.Start, st.Delayed && st.Start == 2, st.Running, nil
}

func (e *NonWindowsEngine) SetServiceStart(name string, startType int) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	st, ok := e.state.Services[name]
	if !ok {
		st = simServiceEntry{}
	}
	st.Start = startType
	if startType == 4 {
		st.Running = false
		st.Delayed = false
	} else if startType == 2 {
		st.Running = true
	} else if startType == 3 {
		st.Running = false
		st.Delayed = false
	}
	e.state.Services[name] = st
	e.saveLocked()
	return nil
}

func (e *NonWindowsEngine) GetFeatureState(featureName string) (string, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	st, ok := e.state.Features[featureName]
	if !ok {
		return "NotPresent", nil
	}
	return st, nil
}

func (e *NonWindowsEngine) DisableFeature(featureName string) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.state.Features[featureName] = "Disabled"
	e.saveLocked()
	return nil
}

func (e *NonWindowsEngine) EnableFeature(featureName string) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.state.Features[featureName] = "Enabled"
	e.saveLocked()
	return nil
}

func (e *NonWindowsEngine) ListInstalledApps(catalog []models.AppDefinition) ([]models.AppState, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	out := make([]models.AppState, 0, len(catalog))
	for _, a := range catalog {
		st, ok := e.state.Apps[a.ID]
		if !ok {
			st = simAppEntry{
				Installed:   false,
				Provisioned: false,
				FullName:    "",
			}
		}
		out = append(out, models.AppState{
			AppDefinition: a,
			Installed:     st.Installed,
			Provisioned:   st.Provisioned,
			FullName:      st.FullName,
		})
	}
	return out, nil
}

func (e *NonWindowsEngine) RemoveApp(pattern string) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	for id, st := range e.state.Apps {
		if strings.Contains(strings.ToLower(st.FullName), strings.ToLower(pattern)) {
			st.Installed = false
			st.Provisioned = false
			e.state.Apps[id] = st
		}
	}
	e.saveLocked()
	return nil
}

func (e *NonWindowsEngine) GetPolicyGuardTaskRegistered() (bool, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.state.PolicyGuardReg, nil
}

func (e *NonWindowsEngine) RegisterPolicyGuardTask(_ string) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.state.PolicyGuardReg = true
	e.saveLocked()
	return nil
}

func (e *NonWindowsEngine) UnregisterPolicyGuardTask() error {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.state.PolicyGuardReg = false
	e.saveLocked()
	return nil
}

func (e *NonWindowsEngine) InspectWim(wimPath string) ([]models.WimImageInfo, error) {
	if strings.TrimSpace(wimPath) == "" {
		return nil, fmt.Errorf("WIM path is required")
	}
	return []models.WimImageInfo{
		{
			Index:        1,
			Name:         "Windows 11 Home",
			Description:  "Windows 11 Home (24H2 Build 26100)",
			Architecture: "x64",
			SizeBytes:    18253611008,
		},
		{
			Index:        6,
			Name:         "Windows 11 Pro",
			Description:  "Windows 11 Pro (24H2 Build 26100)",
			Architecture: "x64",
			SizeBytes:    18790481920,
		},
	}, nil
}

func (e *NonWindowsEngine) MountWim(wimPath string, index int, mountDir string) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	if strings.TrimSpace(wimPath) == "" || strings.TrimSpace(mountDir) == "" {
		return fmt.Errorf("wimPath and mountDir are required")
	}
	if index < 1 {
		return fmt.Errorf("invalid WIM image index %d", index)
	}
	e.state.WimMounted = true
	e.state.WimPath = wimPath
	e.state.WimMountDir = mountDir
	e.state.WimIndex = index
	if e.state.WimRegistry == nil {
		e.state.WimRegistry = make(map[string]simRegistryEntry)
	}
	if e.state.WimServices == nil {
		e.state.WimServices = make(map[string]int)
	}
	if e.state.WimFeatures == nil {
		e.state.WimFeatures = map[string]string{"Recall": "Enabled"}
	}
	e.saveLocked()
	return nil
}

func (e *NonWindowsEngine) ApplyOfflineRegistryOps(_ string, ops []models.RegistryOp) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	if !e.state.WimMounted {
		return fmt.Errorf("no WIM image is currently mounted")
	}
	for _, op := range ops {
		if strings.EqualFold(op.Hive, "HKLM") {
			e.state.WimRegistry[regKey(op.Hive, op.Path, op.Name)] = simRegistryEntry{
				Type:  op.Type,
				Value: op.Value,
			}
		}
	}
	e.saveLocked()
	return nil
}

func (e *NonWindowsEngine) ApplyOfflineServiceStarts(_ string, services map[string]int) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	if !e.state.WimMounted {
		return fmt.Errorf("no WIM image is currently mounted")
	}
	for name, start := range services {
		e.state.WimServices[name] = start
	}
	e.saveLocked()
	return nil
}

func (e *NonWindowsEngine) DisableOfflineFeature(_ string, featureName string) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	if !e.state.WimMounted {
		return fmt.Errorf("no WIM image is currently mounted")
	}
	e.state.WimFeatures[featureName] = "Disabled"
	e.saveLocked()
	return nil
}

func (e *NonWindowsEngine) RemoveOfflineAppx(_ string, patterns []string) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	if !e.state.WimMounted {
		return fmt.Errorf("no WIM image is currently mounted")
	}
	e.state.WimRemovedApps = append(e.state.WimRemovedApps, patterns...)
	e.saveLocked()
	return nil
}

func (e *NonWindowsEngine) UnmountWim(_ string, commit bool) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	if !e.state.WimMounted {
		return fmt.Errorf("no WIM image is currently mounted")
	}
	e.state.WimMounted = false
	if !commit {
		e.state.WimRegistry = make(map[string]simRegistryEntry)
		e.state.WimServices = make(map[string]int)
		e.state.WimFeatures = map[string]string{"Recall": "Enabled"}
		e.state.WimRemovedApps = nil
	}
	e.saveLocked()
	return nil
}

func (e *NonWindowsEngine) CreateRestorePoint(_ string) error {
	return nil
}
