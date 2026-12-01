package platform

import "windows11-debre/internal/models"

const PolicyGuardTaskName = "Windows11-debre-PolicyGuard"

// Engine abstracts Windows 11 OS operations so Windows builds execute real
// Win32 Registry, SCM, DISM, SchTasks, and AppX APIs while non-Windows builds
// run a stateful simulator for cross-platform UI development and unit testing.
type Engine interface {
	IsSimulated() bool
	IsAdmin() bool
	GetDataDir() string
	GetSystemInfo() (models.SystemInfo, error)

	// Registry operations
	ReadRegistryValue(hive, path, name, valueType string) (exists bool, value string, err error)
	WriteRegistryValue(hive, path, name, valueType, value string) error
	DeleteRegistryValue(hive, path, name string) error

	// Windows Service operations (Start: 2=Auto, 3=Manual, 4=Disabled)
	GetServiceStart(name string) (startType int, running bool, err error)
	GetServiceStatus(name string) (startType int, delayed bool, running bool, err error)
	SetServiceStart(name string, startType int) error

	// DISM Optional Feature operations (e.g. "Recall")
	GetFeatureState(featureName string) (string, error)
	DisableFeature(featureName string) error
	EnableFeature(featureName string) error

	// AppX / UWP package operations
	ListInstalledApps(catalog []models.AppDefinition) ([]models.AppState, error)
	RemoveApp(pattern string) error

	// PolicyGuard Scheduled Task operations
	GetPolicyGuardTaskRegistered() (bool, error)
	RegisterPolicyGuardTask(exePath string) error
	UnregisterPolicyGuardTask() error

	// Offline WIM servicing operations
	InspectWim(wimPath string) ([]models.WimImageInfo, error)
	MountWim(wimPath string, index int, mountDir string) error
	ApplyOfflineRegistryOps(mountDir string, ops []models.RegistryOp) error
	ApplyOfflineServiceStarts(mountDir string, services map[string]int) error
	DisableOfflineFeature(mountDir string, featureName string) error
	RemoveOfflineAppx(mountDir string, patterns []string) error
	UnmountWim(mountDir string, commit bool) error

	// System Restore Point
	CreateRestorePoint(description string) error
}
