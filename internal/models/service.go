package models

import (
	"fmt"
	"strings"
)

// ProtectedServices is the hardcoded keep-list of critical Windows 11 OS services
// that must never be modified or disabled by Windows11-debre.
var ProtectedServices = map[string]bool{
	"rpcss":       true, // RpcSs
	"dcomlaunch":  true, // DcomLaunch
	"windefend":   true, // WinDefend
	"bfe":         true, // BFE
	"mpssvc":      true, // mpssvc
	"cryptsvc":    true, // CryptSvc
	"eventlog":    true, // EventLog
	"plugplay":    true, // PlugPlay
	"nsi":         true, // nsi
	"dhcp":        true, // Dhcp
	"dnscache":    true, // Dnscache
	"usermanager": true, // UserManager
	"schedule":    true, // Schedule
	"profsvc":     true, // ProfSvc
}

// IsProtectedService reports whether name is in the critical OS keep-list (case-insensitive).
func IsProtectedService(name string) bool {
	return ProtectedServices[strings.ToLower(strings.TrimSpace(name))]
}

// FormatStartType converts a Windows service Start DWORD + DelayedAutostart flag
// into a human-readable startup type string.
func FormatStartType(start int, delayed bool) string {
	switch start {
	case 2:
		if delayed {
			return "Automatic (Delayed)"
		}
		return "Automatic"
	case 3:
		return "Manual"
	case 4:
		return "Disabled"
	default:
		return "NotFound"
	}
}

// FormatStartLabelWithCode formats a startup type with its numeric registry Start code,
// e.g. "Automatic (2)", "Automatic (Delayed) (2)", "Manual (3)", "Disabled (4)".
func FormatStartLabelWithCode(start int, delayed bool) string {
	label := FormatStartType(start, delayed)
	if start < 2 || start > 4 {
		return label
	}
	return fmt.Sprintf("%s (%d)", label, start)
}

// ActionToStartType converts a target action string ("Manual", "Disabled", "Automatic")
// to its corresponding Windows registry Start DWORD value.
func ActionToStartType(action string) (int, error) {
	switch strings.ToLower(strings.TrimSpace(action)) {
	case "automatic", "auto":
		return 2, nil
	case "manual":
		return 3, nil
	case "disabled", "disable":
		return 4, nil
	default:
		return 0, fmt.Errorf("invalid service target action %q (allowed: Manual, Disabled)", action)
	}
}
