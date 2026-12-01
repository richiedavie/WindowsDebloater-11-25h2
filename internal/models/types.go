package models

// RegistryOp describes a single Windows Registry key/value operation.
type RegistryOp struct {
	Hive      string `json:"hive"`      // "HKLM" or "HKCU"
	Path      string `json:"path"`      // Subkey path, e.g. SOFTWARE\Policies\Microsoft\Windows\WindowsAI
	Name      string `json:"name"`      // Value name
	Type      string `json:"type"`      // "DWORD" or "SZ"
	Value     string `json:"value"`     // Desired value as string (parsed to uint32 for DWORD)
	RevertOp  string `json:"revertOp"`  // "delete" or "restore"
	Default   string `json:"default"`   // Default value if RevertOp == "restore"
}

// TweakDefinition represents a static tweak entry from config/tweaks.json.
type TweakDefinition struct {
	ID                  string       `json:"id"`
	Name                string       `json:"name"`
	Category            string       `json:"category"` // "ai" | "privacy" | "ui" | "performance"
	Risk                string       `json:"risk"`     // "Safe" | "Moderate" | "Aggressive"
	Description         string       `json:"description"`
	OSBuildMin          int          `json:"osBuildMin"`
	OfflineSupported    bool         `json:"offlineSupported"`
	PolicyGuardEligible bool         `json:"policyGuardEligible"`
	DismFeature         string       `json:"dismFeature,omitempty"`
	Operations          []RegistryOp `json:"operations"`
}

// TweakState combines TweakDefinition with live detection status.
type TweakState struct {
	TweakDefinition
	Applied      bool   `json:"applied"`
	DismState    string `json:"dismState,omitempty"` // "Enabled" | "Disabled" | "NotPresent" | ""
	StatusDetail string `json:"statusDetail"`
}

// ServiceDefinition represents a curated Windows service in config/services.json.
type ServiceDefinition struct {
	Name              string `json:"name"`
	DisplayName       string `json:"displayName"`
	Category          string `json:"category"` // "AI & Copilot" | "Telemetry" | "Unused Features" | "Mobile Sync" | "Xbox & Gaming" | "Performance" | "Unused Hardware"
	Risk              string `json:"risk"`     // "Safe" | "Moderate" | "Aggressive"
	Description       string `json:"description"`
	WarningNote       string `json:"warningNote,omitempty"`
	RecommendedAction string `json:"recommendedAction"` // "Manual" | "Disabled"
	RecommendedStart  int    `json:"recommendedStart"`  // 3 = Manual, 4 = Disabled
	DefaultStart      int    `json:"defaultStart"`      // 2 = Auto, 3 = Manual, 4 = Disabled
	AllowDisable      bool   `json:"allowDisable"`
	UpdateBlockerOnly bool   `json:"updateBlockerOnly"`
	OfflineSupported  bool   `json:"offlineSupported"`
}

// ServiceItem is an alias for ServiceDefinition for clarity in config/service callers.
type ServiceItem = ServiceDefinition

// ServiceState combines ServiceDefinition with live SCM/Registry state.
type ServiceState struct {
	ServiceDefinition
	CurrentStart     int    `json:"currentStart"`     // 2 = Auto, 3 = Manual, 4 = Disabled, -1 = NotFound
	StartupType      string `json:"startupType"`      // "Automatic" | "Automatic (Delayed)" | "Manual" | "Disabled" | "NotFound"
	Running          bool   `json:"running"`
	RunningState     string `json:"runningState"`     // "Running" | "Stopped"
	DelayedAutoStart bool   `json:"delayedAutoStart"`
	Optimized        bool   `json:"optimized"`
}

// AppDefinition represents a removable AppX / UWP package from config/apps.json.
type AppDefinition struct {
	ID               string `json:"id"`
	Name             string `json:"name"`
	PackagePattern   string `json:"packagePattern"`
	Category         string `json:"category"` // "ai" | "media" | "gaming" | "productivity" | "bing" | "system"
	Risk             string `json:"risk"`     // "Safe" | "Moderate"
	Description      string `json:"description"`
	OfflineSupported bool   `json:"offlineSupported"`
}

// AppState combines AppDefinition with live installation status.
type AppState struct {
	AppDefinition
	Installed   bool   `json:"installed"`
	Provisioned bool   `json:"provisioned"`
	FullName    string `json:"fullName"`
}

// UpdatePolicyConfig models Windows Update & Feature Blocker + PolicyGuard state.
type UpdatePolicyConfig struct {
	LockTargetRelease     bool   `json:"lockTargetRelease"`
	TargetReleaseVersion  string `json:"targetReleaseVersion"` // e.g. "24H2" or "25H2"
	SecurityOnlyNoReboot  bool   `json:"securityOnlyNoReboot"`
	ExcludeDriverUpdates  bool   `json:"excludeDriverUpdates"`
	DisableDeliveryOpt    bool   `json:"disableDeliveryOpt"`
	DisableUpdateServices bool   `json:"disableUpdateServices"` // Aggressive: sets wuauserv + UsoSvc = 4
	PolicyGuardEnabled    bool   `json:"policyGuardEnabled"`
	PolicyGuardLastRun    string `json:"policyGuardLastRun"`
}

// PolicyGuardStatus describes the Windows11-debre-PolicyGuard Scheduled Task state.
type PolicyGuardStatus struct {
	Registered       bool   `json:"registered"`
	TaskName         string `json:"taskName"`
	EnforcedKeyCount int    `json:"enforcedKeyCount"`
	LastRun          string `json:"lastRun"`
	NextTriggerDesc  string `json:"nextTriggerDesc"`
}

// SystemInfo summarizes host OS, privilege, and protection state.
type SystemInfo struct {
	OSName             string `json:"osName"`
	OSVersion          string `json:"osVersion"`
	BuildNumber        int    `json:"buildNumber"`
	Architecture       string `json:"architecture"`
	Hostname           string `json:"hostname"`
	IsAdmin            bool   `json:"isAdmin"`
	IsSimulated        bool   `json:"isSimulated"`
	DataDir            string `json:"dataDir"`
	PolicyGuardActive  bool   `json:"policyGuardActive"`
	RecallFeatureState string `json:"recallFeatureState"` // "Enabled" | "Disabled" | "NotPresent"
}

// SnapshotRegistryBackup stores the pre-change state of a single registry value.
type SnapshotRegistryBackup struct {
	Hive    string `json:"hive"`
	Path    string `json:"path"`
	Name    string `json:"name"`
	Type    string `json:"type"`
	Existed bool   `json:"existed"`
	Value   string `json:"value"`
}

// SnapshotServiceBackup stores the pre-change Start type of a service.
type SnapshotServiceBackup struct {
	Name  string `json:"name"`
	Start int    `json:"start"`
}

// Snapshot represents a complete reversible rollback point.
type Snapshot struct {
	ID                 string                   `json:"id"`
	Label              string                   `json:"label"`
	CreatedAt          string                   `json:"createdAt"`
	RegistryBackups    []SnapshotRegistryBackup `json:"registryBackups"`
	ServiceBackups     []SnapshotServiceBackup  `json:"serviceBackups"`
	RecallFeatureState string                   `json:"recallFeatureState"`
	PolicyGuardEnabled bool                     `json:"policyGuardEnabled"`
}

// WimImageInfo represents a single index inside a Windows WIM/ESD file.
type WimImageInfo struct {
	Index        int    `json:"index"`
	Name         string `json:"name"`
	Description  string `json:"description"`
	Architecture string `json:"architecture"`
	SizeBytes    int64  `json:"sizeBytes"`
}

// WimSession represents the current offline WIM servicing state.
type WimSession struct {
	WimPath       string         `json:"wimPath"`
	MountDir      string         `json:"mountDir"`
	MountedIndex  int            `json:"mountedIndex"`
	IsMounted     bool           `json:"isMounted"`
	Images        []WimImageInfo `json:"images"`
	LastOperation string         `json:"lastOperation"`
}

// WimActionRequest specifies what offline modifications to apply to a mounted WIM.
type WimActionRequest struct {
	ApplyRecallAndAIPolicies bool     `json:"applyRecallAndAIPolicies"`
	ApplyPrivacyPolicies     bool     `json:"applyPrivacyPolicies"`
	DisableRecallFeature     bool     `json:"disableRecallFeature"`
	ApplySafeServices        bool     `json:"applySafeServices"`
	RemoveAppIDs             []string `json:"removeAppIDs"`
}

// ExecutionPlan specifies a batch of tweaks, apps, and services (with optional per-service overrides).
type ExecutionPlan struct {
	Preset           string            `json:"preset,omitempty"` // "Safe" | "Balanced" | "Aggressive"
	TweakIDs         []string          `json:"tweakIds,omitempty"`
	AppIDs           []string          `json:"appIds,omitempty"`
	ServiceNames     []string          `json:"serviceNames,omitempty"`
	ServiceOverrides map[string]string `json:"serviceOverrides,omitempty"` // map[serviceName] -> "Manual" | "Disabled"
}

// SystemScanResult summarizes live OS info, services, tweaks, and AppX packages.
type SystemScanResult struct {
	SystemInfo SystemInfo     `json:"systemInfo"`
	Services   []ServiceState `json:"services"`
	Tweaks     []TweakState   `json:"tweaks"`
	Apps       []AppState     `json:"apps"`
}

// ServiceBackupRecord stores pre-change startup state for backups/<Timestamp>/services.json.
type ServiceBackupRecord struct {
	Name                string `json:"name"`
	DisplayName         string `json:"displayName"`
	PreviousStart       int    `json:"previousStart"`
	PreviousStartupType string `json:"previousStartupType"`
	TargetStart         int    `json:"targetStart"`
	TargetAction        string `json:"targetAction"`
	Timestamp           string `json:"timestamp"`
}

// ActionResult is a standardized response returned by mutating service methods.
type ActionResult struct {
	Success    bool     `json:"success"`
	Message    string   `json:"message"`
	SnapshotID string   `json:"snapshotId,omitempty"`
	BackupDir  string   `json:"backupDir,omitempty"`
	ReportPath string   `json:"reportPath,omitempty"`
	Succeeded  int      `json:"succeeded"`
	Failed     int      `json:"failed"`
	Errors     []string `json:"errors,omitempty"`
}

// LogEntry represents a live console log line emitted to the frontend.
type LogEntry struct {
	Timestamp string `json:"timestamp"`
	Level     string `json:"level"` // "INFO" | "SUCCESS" | "WARN" | "ERROR"
	Source    string `json:"source"`
	Message   string `json:"message"`
}

// ProgressEvent reports long-running operation progress (DISM, WIM, AppX).
type ProgressEvent struct {
	Task    string `json:"task"`
	Current int    `json:"current"`
	Total   int    `json:"total"`
	Message string `json:"message"`
}
