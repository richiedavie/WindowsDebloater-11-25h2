//go:build windows

package platform

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"syscall"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"

	"windows11-debre/internal/models"
)

// WindowsEngine executes real Windows 11 Registry, SCM, DISM, SchTasks, and AppX operations.
type WindowsEngine struct {
	dataDir string
}

// NewEngine creates the live Windows 11 platform engine.
func NewEngine() Engine {
	progData := os.Getenv("ProgramData")
	if progData == "" {
		progData = `C:\ProgramData`
	}
	dir := filepath.Join(progData, "Windows11-debre")
	_ = os.MkdirAll(dir, 0755)
	return &WindowsEngine{dataDir: dir}
}

func (e *WindowsEngine) IsSimulated() bool { return false }

func (e *WindowsEngine) IsAdmin() bool {
	return windows.GetCurrentProcessToken().IsElevated()
}

func (e *WindowsEngine) GetDataDir() string {
	return e.dataDir
}

func runHidden(name string, args ...string) (string, error) {
	cmd := exec.Command(name, args...)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &out
	err := cmd.Run()
	return out.String(), err
}

func (e *WindowsEngine) GetSystemInfo() (models.SystemInfo, error) {
	host, _ := os.Hostname()
	productName := "Windows 11"
	displayVersion := ""
	buildNum := 22000

	k, err := registry.OpenKey(registry.LOCAL_MACHINE, `SOFTWARE\Microsoft\Windows NT\CurrentVersion`, registry.QUERY_VALUE)
	if err == nil {
		defer k.Close()
		if v, _, err := k.GetStringValue("ProductName"); err == nil && v != "" {
			productName = v
		}
		if v, _, err := k.GetStringValue("DisplayVersion"); err == nil && v != "" {
			displayVersion = v
		}
		if v, _, err := k.GetStringValue("CurrentBuildNumber"); err == nil {
			if n, convErr := strconv.Atoi(v); convErr == nil {
				buildNum = n
				if buildNum >= 22000 && strings.Contains(productName, "Windows 10") {
					productName = strings.Replace(productName, "Windows 10", "Windows 11", 1)
				}
			}
		}
	}

	pgReg, _ := e.GetPolicyGuardTaskRegistered()
	recallState, _ := e.GetFeatureState("Recall")

	return models.SystemInfo{
		OSName:             productName,
		OSVersion:          displayVersion,
		BuildNumber:        buildNum,
		Architecture:       runtime.GOARCH,
		Hostname:           host,
		IsAdmin:            e.IsAdmin(),
		IsSimulated:        false,
		DataDir:            e.dataDir,
		PolicyGuardActive:  pgReg,
		RecallFeatureState: recallState,
	}, nil
}

func parseHive(hive string) (registry.Key, error) {
	switch strings.ToUpper(hive) {
	case "HKLM":
		return registry.LOCAL_MACHINE, nil
	case "HKCU":
		return registry.CURRENT_USER, nil
	default:
		return 0, fmt.Errorf("unsupported registry hive %q", hive)
	}
}

func (e *WindowsEngine) ReadRegistryValue(hive, path, name, valueType string) (bool, string, error) {
	root, err := parseHive(hive)
	if err != nil {
		return false, "", err
	}
	k, err := registry.OpenKey(root, path, registry.QUERY_VALUE)
	if err != nil {
		if errors.Is(err, registry.ErrNotExist) {
			return false, "", nil
		}
		return false, "", err
	}
	defer k.Close()

	if strings.EqualFold(valueType, "SZ") {
		val, _, err := k.GetStringValue(name)
		if err != nil {
			if errors.Is(err, registry.ErrNotExist) {
				return false, "", nil
			}
			return false, "", err
		}
		return true, val, nil
	}

	val, _, err := k.GetIntegerValue(name)
	if err != nil {
		if errors.Is(err, registry.ErrNotExist) {
			return false, "", nil
		}
		return false, "", err
	}
	return true, strconv.FormatUint(val, 10), nil
}

func (e *WindowsEngine) WriteRegistryValue(hive, path, name, valueType, value string) error {
	root, err := parseHive(hive)
	if err != nil {
		return err
	}
	k, _, err := registry.CreateKey(root, path, registry.SET_VALUE|registry.QUERY_VALUE)
	if err != nil {
		return err
	}
	defer k.Close()

	if strings.EqualFold(valueType, "SZ") {
		return k.SetStringValue(name, value)
	}
	parsed, err := strconv.ParseUint(value, 10, 32)
	if err != nil {
		return fmt.Errorf("invalid DWORD value %q: %w", value, err)
	}
	return k.SetDWordValue(name, uint32(parsed))
}

func (e *WindowsEngine) DeleteRegistryValue(hive, path, name string) error {
	root, err := parseHive(hive)
	if err != nil {
		return err
	}
	k, err := registry.OpenKey(root, path, registry.SET_VALUE)
	if err != nil {
		if errors.Is(err, registry.ErrNotExist) {
			return nil
		}
		return err
	}
	defer k.Close()
	err = k.DeleteValue(name)
	if errors.Is(err, registry.ErrNotExist) {
		return nil
	}
	return err
}

func (e *WindowsEngine) GetServiceStart(name string) (int, bool, error) {
	start, _, running, err := e.GetServiceStatus(name)
	return start, running, err
}

func (e *WindowsEngine) GetServiceStatus(name string) (int, bool, bool, error) {
	subkey := `SYSTEM\CurrentControlSet\Services\` + name
	exists, valStr, err := e.ReadRegistryValue("HKLM", subkey, "Start", "DWORD")
	if err != nil || !exists {
		return -1, false, false, err
	}
	startType, err := strconv.Atoi(valStr)
	if err != nil {
		return -1, false, false, err
	}
	delayed := false
	if startType == 2 {
		if dOk, dVal, _ := e.ReadRegistryValue("HKLM", subkey, "DelayedAutostart", "DWORD"); dOk && dVal == "1" {
			delayed = true
		}
	}
	out, _ := runHidden("sc.exe", "query", name)
	running := strings.Contains(out, "RUNNING")
	return startType, delayed, running, nil
}

func (e *WindowsEngine) SetServiceStart(name string, startType int) error {
	if startType < 2 || startType > 4 {
		return fmt.Errorf("invalid service start type %d", startType)
	}
	subkey := `SYSTEM\CurrentControlSet\Services\` + name
	if err := e.WriteRegistryValue("HKLM", subkey, "Start", "DWORD", strconv.Itoa(startType)); err != nil {
		return err
	}
	if startType == 4 || startType == 3 {
		_ = e.WriteRegistryValue("HKLM", subkey, "DelayedAutostart", "DWORD", "0")
		_, _ = runHidden("sc.exe", "stop", name)
	}
	return nil
}

func (e *WindowsEngine) GetFeatureState(featureName string) (string, error) {
	out, err := runHidden("dism.exe", "/Online", "/Get-FeatureInfo", "/FeatureName:"+featureName)
	if err != nil && !strings.Contains(out, "State :") {
		return "NotPresent", nil
	}
	for _, line := range strings.Split(out, "\n") {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "State :") {
			val := strings.TrimSpace(strings.TrimPrefix(trimmed, "State :"))
			if strings.Contains(strings.ToLower(val), "enabled") {
				return "Enabled", nil
			}
			if strings.Contains(strings.ToLower(val), "disabled") {
				return "Disabled", nil
			}
		}
	}
	return "NotPresent", nil
}

func (e *WindowsEngine) DisableFeature(featureName string) error {
	out, err := runHidden("dism.exe", "/Online", "/Disable-Feature", "/FeatureName:"+featureName, "/NoRestart")
	if err != nil {
		return fmt.Errorf("DISM disable %s failed: %w (%s)", featureName, err, strings.TrimSpace(out))
	}
	return nil
}

func (e *WindowsEngine) EnableFeature(featureName string) error {
	out, err := runHidden("dism.exe", "/Online", "/Enable-Feature", "/FeatureName:"+featureName, "/NoRestart")
	if err != nil {
		return fmt.Errorf("DISM enable %s failed: %w (%s)", featureName, err, strings.TrimSpace(out))
	}
	return nil
}

type psAppxRow struct {
	Name            string `json:"Name"`
	PackageFullName string `json:"PackageFullName"`
}

func (e *WindowsEngine) ListInstalledApps(catalog []models.AppDefinition) ([]models.AppState, error) {
	out, _ := runHidden("powershell.exe", "-NoProfile", "-NonInteractive", "-ExecutionPolicy", "Bypass", "-Command",
		"Get-AppxPackage -AllUsers | Select-Object Name,PackageFullName | ConvertTo-Json -Compress")

	var installed []psAppxRow
	trimmed := strings.TrimSpace(out)
	if strings.HasPrefix(trimmed, "[") {
		_ = json.Unmarshal([]byte(trimmed), &installed)
	} else if strings.HasPrefix(trimmed, "{") {
		var single psAppxRow
		if json.Unmarshal([]byte(trimmed), &single) == nil {
			installed = append(installed, single)
		}
	}

	result := make([]models.AppState, 0, len(catalog))
	for _, item := range catalog {
		st := models.AppState{AppDefinition: item}
		for _, pkg := range installed {
			if strings.Contains(strings.ToLower(pkg.Name), strings.ToLower(item.PackagePattern)) {
				st.Installed = true
				st.Provisioned = true
				st.FullName = pkg.PackageFullName
				break
			}
		}
		result = append(result, st)
	}
	return result, nil
}

func (e *WindowsEngine) RemoveApp(pattern string) error {
	safePattern := strings.ReplaceAll(pattern, "'", "")
	cmd := fmt.Sprintf(
		"Get-AppxPackage -AllUsers '*%s*' | Remove-AppxPackage -AllUsers -ErrorAction SilentlyContinue; "+
			"Get-AppxProvisionedPackage -Online | Where-Object { $_.DisplayName -like '*%s*' } | Remove-AppxProvisionedPackage -Online -ErrorAction SilentlyContinue",
		safePattern, safePattern,
	)
	out, err := runHidden("powershell.exe", "-NoProfile", "-NonInteractive", "-ExecutionPolicy", "Bypass", "-Command", cmd)
	if err != nil {
		return fmt.Errorf("remove AppX %s: %w (%s)", pattern, err, strings.TrimSpace(out))
	}
	return nil
}

func (e *WindowsEngine) GetPolicyGuardTaskRegistered() (bool, error) {
	_, err := runHidden("schtasks.exe", "/Query", "/TN", PolicyGuardTaskName)
	return err == nil, nil
}

func (e *WindowsEngine) RegisterPolicyGuardTask(exePath string) error {
	xmlContent := fmt.Sprintf(`<?xml version="1.0" encoding="UTF-16"?>
<Task version="1.4" xmlns="http://schemas.microsoft.com/windows/2004/02/mit/task">
  <RegistrationInfo>
    <Description>Windows11-debre Post-Update PolicyGuard: Re-enforces HKLM\SOFTWARE\Policies keys at startup and after Windows Updates.</Description>
  </RegistrationInfo>
  <Triggers>
    <BootTrigger>
      <Enabled>true</Enabled>
      <Delay>PT30S</Delay>
    </BootTrigger>
    <EventTrigger>
      <Enabled>true</Enabled>
      <Subscription>&lt;QueryList&gt;&lt;Query Id="0" Path="Microsoft-Windows-WindowsUpdateClient/Operational"&gt;&lt;Select Path="Microsoft-Windows-WindowsUpdateClient/Operational"&gt;*[System[Provider[@Name='Microsoft-Windows-WindowsUpdateClient'] and (EventID=19)]]&lt;/Select&gt;&lt;/Query&gt;&lt;/QueryList&gt;</Subscription>
    </EventTrigger>
  </Triggers>
  <Principals>
    <Principal id="Author">
      <UserId>S-1-5-18</UserId>
      <RunLevel>HighestAvailable</RunLevel>
    </Principal>
  </Principals>
  <Settings>
    <MultipleInstancesPolicy>IgnoreNew</MultipleInstancesPolicy>
    <DisallowStartIfOnBatteries>false</DisallowStartIfOnBatteries>
    <StopIfGoingOnBatteries>false</StopIfGoingOnBatteries>
    <ExecutionTimeLimit>PT2M</ExecutionTimeLimit>
    <Hidden>true</Hidden>
    <Enabled>true</Enabled>
  </Settings>
  <Actions Context="Author">
    <Exec>
      <Command>%s</Command>
      <Arguments>--apply-policy-guard</Arguments>
    </Exec>
  </Actions>
</Task>`, exePath)

	tmpFile := filepath.Join(e.dataDir, "policy-guard-task.xml")
	if err := os.WriteFile(tmpFile, []byte(xmlContent), 0600); err != nil {
		return err
	}
	defer os.Remove(tmpFile)

	out, err := runHidden("schtasks.exe", "/Create", "/TN", PolicyGuardTaskName, "/XML", tmpFile, "/F")
	if err != nil {
		return fmt.Errorf("register PolicyGuard task: %w (%s)", err, strings.TrimSpace(out))
	}
	return nil
}

func (e *WindowsEngine) UnregisterPolicyGuardTask() error {
	out, err := runHidden("schtasks.exe", "/Delete", "/TN", PolicyGuardTaskName, "/F")
	if err != nil {
		if strings.Contains(strings.ToLower(out), "cannot find") || strings.Contains(strings.ToLower(out), "does not exist") {
			return nil
		}
		return fmt.Errorf("unregister PolicyGuard task: %w (%s)", err, strings.TrimSpace(out))
	}
	return nil
}

func (e *WindowsEngine) InspectWim(wimPath string) ([]models.WimImageInfo, error) {
	out, err := runHidden("dism.exe", "/Get-WimInfo", "/WimFile:"+wimPath)
	if err != nil {
		return nil, fmt.Errorf("DISM Get-WimInfo failed: %w (%s)", err, strings.TrimSpace(out))
	}
	var images []models.WimImageInfo
	var current *models.WimImageInfo
	idxRe := regexp.MustCompile(`(?i)^Index\s*:\s*(\d+)`)
	for _, rawLine := range strings.Split(out, "\n") {
		line := strings.TrimSpace(rawLine)
		if m := idxRe.FindStringSubmatch(line); len(m) == 2 {
			if current != nil {
				images = append(images, *current)
			}
			idx, _ := strconv.Atoi(m[1])
			current = &models.WimImageInfo{Index: idx, Architecture: "x64"}
			continue
		}
		if current == nil {
			continue
		}
		if strings.HasPrefix(line, "Name :") {
			current.Name = strings.TrimSpace(strings.TrimPrefix(line, "Name :"))
		} else if strings.HasPrefix(line, "Description :") {
			current.Description = strings.TrimSpace(strings.TrimPrefix(line, "Description :"))
		} else if strings.HasPrefix(line, "Size :") {
			sizeStr := strings.ReplaceAll(strings.TrimSpace(strings.TrimPrefix(line, "Size :")), ",", "")
			sizeStr = strings.TrimSuffix(sizeStr, " bytes")
			if sz, err := strconv.ParseInt(strings.TrimSpace(sizeStr), 10, 64); err == nil {
				current.SizeBytes = sz
			}
		}
	}
	if current != nil {
		images = append(images, *current)
	}
	return images, nil
}

func (e *WindowsEngine) MountWim(wimPath string, index int, mountDir string) error {
	if err := os.MkdirAll(mountDir, 0755); err != nil {
		return err
	}
	out, err := runHidden("dism.exe", "/Mount-Wim", "/WimFile:"+wimPath, "/Index:"+strconv.Itoa(index), "/MountDir:"+mountDir)
	if err != nil {
		return fmt.Errorf("DISM Mount-Wim failed: %w (%s)", err, strings.TrimSpace(out))
	}
	return nil
}

func (e *WindowsEngine) ApplyOfflineRegistryOps(mountDir string, ops []models.RegistryOp) error {
	swHivePath := filepath.Join(mountDir, "Windows", "System32", "config", "SOFTWARE")
	const mountKey = `HKLM\W11DEBRE_OFFLINE_SW`
	if out, err := runHidden("reg.exe", "load", mountKey, swHivePath); err != nil {
		return fmt.Errorf("reg load SOFTWARE failed: %w (%s)", err, strings.TrimSpace(out))
	}
	defer runHidden("reg.exe", "unload", mountKey)

	for _, op := range ops {
		if !strings.EqualFold(op.Hive, "HKLM") {
			continue
		}
		subPath := strings.TrimPrefix(op.Path, `SOFTWARE\`)
		subPath = strings.TrimPrefix(subPath, `software\`)
		fullOfflinePath := `W11DEBRE_OFFLINE_SW\` + subPath
		regType := "REG_DWORD"
		if strings.EqualFold(op.Type, "SZ") {
			regType = "REG_SZ"
		}
		if out, err := runHidden("reg.exe", "add", `HKLM\`+fullOfflinePath, "/v", op.Name, "/t", regType, "/d", op.Value, "/f"); err != nil {
			return fmt.Errorf("offline reg add %s\\%s: %w (%s)", fullOfflinePath, op.Name, err, strings.TrimSpace(out))
		}
	}
	return nil
}

func (e *WindowsEngine) ApplyOfflineServiceStarts(mountDir string, services map[string]int) error {
	sysHivePath := filepath.Join(mountDir, "Windows", "System32", "config", "SYSTEM")
	const mountKey = `HKLM\W11DEBRE_OFFLINE_SYS`
	if out, err := runHidden("reg.exe", "load", mountKey, sysHivePath); err != nil {
		return fmt.Errorf("reg load SYSTEM failed: %w (%s)", err, strings.TrimSpace(out))
	}
	defer runHidden("reg.exe", "unload", mountKey)

	for name, startType := range services {
		svcKey := fmt.Sprintf(`%s\ControlSet001\Services\%s`, mountKey, name)
		if out, err := runHidden("reg.exe", "add", svcKey, "/v", "Start", "/t", "REG_DWORD", "/d", strconv.Itoa(startType), "/f"); err != nil {
			return fmt.Errorf("offline service %s: %w (%s)", name, err, strings.TrimSpace(out))
		}
	}
	return nil
}

func (e *WindowsEngine) DisableOfflineFeature(mountDir string, featureName string) error {
	out, err := runHidden("dism.exe", "/Image:"+mountDir, "/Disable-Feature", "/FeatureName:"+featureName, "/NoRestart")
	if err != nil {
		return fmt.Errorf("DISM offline disable %s failed: %w (%s)", featureName, err, strings.TrimSpace(out))
	}
	return nil
}

func (e *WindowsEngine) RemoveOfflineAppx(mountDir string, patterns []string) error {
	out, err := runHidden("dism.exe", "/Image:"+mountDir, "/Get-ProvisionedAppxPackages")
	if err != nil {
		return fmt.Errorf("DISM Get-ProvisionedAppxPackages failed: %w (%s)", err, strings.TrimSpace(out))
	}
	var pkgNames []string
	for _, line := range strings.Split(out, "\n") {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "PackageName :") {
			pkgNames = append(pkgNames, strings.TrimSpace(strings.TrimPrefix(trimmed, "PackageName :")))
		}
	}
	for _, pkg := range pkgNames {
		for _, pat := range patterns {
			if strings.Contains(strings.ToLower(pkg), strings.ToLower(pat)) {
				_, _ = runHidden("dism.exe", "/Image:"+mountDir, "/Remove-ProvisionedAppxPackage", "/PackageName:"+pkg)
			}
		}
	}
	return nil
}

func (e *WindowsEngine) UnmountWim(mountDir string, commit bool) error {
	flag := "/Discard"
	if commit {
		flag = "/Commit"
	}
	out, err := runHidden("dism.exe", "/Unmount-Wim", "/MountDir:"+mountDir, flag)
	if err != nil {
		return fmt.Errorf("DISM Unmount-Wim (%s) failed: %w (%s)", flag, err, strings.TrimSpace(out))
	}
	return nil
}

func (e *WindowsEngine) CreateRestorePoint(description string) error {
	safeDesc := strings.ReplaceAll(description, "'", "")
	cmd := fmt.Sprintf("Checkpoint-Computer -Description '%s' -RestorePointType 'MODIFY_SETTINGS'", safeDesc)
	out, err := runHidden("powershell.exe", "-NoProfile", "-NonInteractive", "-ExecutionPolicy", "Bypass", "-Command", cmd)
	if err != nil {
		return fmt.Errorf("CreateRestorePoint failed: %w (%s)", err, strings.TrimSpace(out))
	}
	return nil
}
