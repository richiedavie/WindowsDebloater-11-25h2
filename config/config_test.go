package config_test

import (
	"testing"

	"windows11-debre/config"
	"windows11-debre/internal/models"
)

func TestLoadServices25H2Catalog(t *testing.T) {
	svcs, err := config.LoadServices()
	if err != nil {
		t.Fatalf("LoadServices failed: %v", err)
	}
	if len(svcs) != 20 {
		t.Fatalf("expected exactly 20 curated 25H2 services, got %d", len(svcs))
	}

	validCategories := map[string]bool{
		"AI & Copilot":    true,
		"Telemetry":       true,
		"Unused Features": true,
		"Mobile Sync":     true,
		"Xbox & Gaming":   true,
		"Performance":     true,
		"Unused Hardware": true,
	}

	riskCounts := map[string]int{}
	seen := map[string]bool{}
	var spoolerNote, bthNote string

	for _, svc := range svcs {
		if seen[svc.Name] {
			t.Fatalf("duplicate service %q in config/services.json", svc.Name)
		}
		seen[svc.Name] = true

		if models.IsProtectedService(svc.Name) {
			t.Fatalf("curated service %q must not be in ProtectedServices", svc.Name)
		}
		if !validCategories[svc.Category] {
			t.Fatalf("service %q has unexpected category %q", svc.Name, svc.Category)
		}

		riskCounts[svc.Risk]++

		switch svc.RecommendedAction {
		case "Manual":
			if svc.RecommendedStart != 3 {
				t.Fatalf("service %q RecommendedAction=Manual must have RecommendedStart=3, got %d", svc.Name, svc.RecommendedStart)
			}
		case "Disabled":
			if svc.RecommendedStart != 4 {
				t.Fatalf("service %q RecommendedAction=Disabled must have RecommendedStart=4, got %d", svc.Name, svc.RecommendedStart)
			}
		default:
			t.Fatalf("service %q has invalid RecommendedAction %q", svc.Name, svc.RecommendedAction)
		}

		if svc.Name == "Spooler" {
			spoolerNote = svc.WarningNote
		}
		if svc.Name == "bthserv" {
			bthNote = svc.WarningNote
		}
	}

	if riskCounts["Safe"] != 9 || riskCounts["Moderate"] != 8 || riskCounts["Aggressive"] != 3 {
		t.Fatalf("unexpected risk distribution: %+v (expected Safe=9, Moderate=8, Aggressive=3)", riskCounts)
	}
	if spoolerNote == "" || bthNote == "" {
		t.Fatalf("expected warningNote on Spooler and bthserv, got spooler=%q bth=%q", spoolerNote, bthNote)
	}
}
