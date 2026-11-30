package config

import (
	_ "embed"
	"encoding/json"
	"fmt"

	"windows11-debre/internal/models"
)

//go:embed tweaks.json
var tweaksJSON []byte

//go:embed services.json
var servicesJSON []byte

//go:embed apps.json
var appsJSON []byte

// LoadTweaks parses the embedded tweaks catalog.
func LoadTweaks() ([]models.TweakDefinition, error) {
	var items []models.TweakDefinition
	if err := json.Unmarshal(tweaksJSON, &items); err != nil {
		return nil, fmt.Errorf("parse config/tweaks.json: %w", err)
	}
	return items, nil
}

// LoadServices parses the embedded services catalog.
func LoadServices() ([]models.ServiceDefinition, error) {
	var items []models.ServiceDefinition
	if err := json.Unmarshal(servicesJSON, &items); err != nil {
		return nil, fmt.Errorf("parse config/services.json: %w", err)
	}
	return items, nil
}

// LoadApps parses the embedded AppX bloatware catalog.
func LoadApps() ([]models.AppDefinition, error) {
	var items []models.AppDefinition
	if err := json.Unmarshal(appsJSON, &items); err != nil {
		return nil, fmt.Errorf("parse config/apps.json: %w", err)
	}
	return items, nil
}
