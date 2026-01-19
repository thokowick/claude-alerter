// Package config handles configuration loading and management
package config

import (
	"encoding/json"
	"os"
	"path/filepath"

	"github.com/thokowick/claude-alerter/pkg/ide"
)

// Config represents the alerter configuration
type Config struct {
	// Notification settings
	EnableNotification bool   `json:"enable_notification"`
	EnableSound        bool   `json:"enable_sound"`
	SoundFile          string `json:"sound_file,omitempty"`
	IconPath           string `json:"icon_path,omitempty"`

	// IDE settings
	PreferredIDE   string `json:"preferred_ide,omitempty"` // Preferred IDE: vscode, cursor, intellij, etc.
	OpenIDEOnClick bool   `json:"open_ide_on_click"`       // Open IDE when notification is clicked

	// Which events to alert on
	AlertOnIdle       bool `json:"alert_on_idle"`       // Alert when Claude is waiting for input
	AlertOnPermission bool `json:"alert_on_permission"` // Alert when permission is needed
	AlertOnStop       bool `json:"alert_on_stop"`       // Alert when Claude finishes a task
	AlertOnError      bool `json:"alert_on_error"`      // Alert on tool failures

	// Filtering
	IgnoreProjects []string `json:"ignore_projects,omitempty"` // Projects to ignore
	OnlyProjects   []string `json:"only_projects,omitempty"`   // Only alert for these projects

	// Quiet hours (24h format, e.g., "22:00" to "08:00")
	QuietStart string `json:"quiet_start,omitempty"`
	QuietEnd   string `json:"quiet_end,omitempty"`

	// Advanced
	CooldownSeconds int  `json:"cooldown_seconds"` // Minimum seconds between alerts
	Verbose         bool `json:"verbose"`          // Enable verbose logging
}

// GetPreferredIDE returns the parsed IDE type
func (c *Config) GetPreferredIDE() ide.IDE {
	if c.PreferredIDE == "" {
		return ide.Unknown
	}
	return ide.ParseIDE(c.PreferredIDE)
}

// DefaultConfig returns the default configuration
func DefaultConfig() *Config {
	return &Config{
		EnableNotification: true,
		EnableSound:        true,
		PreferredIDE:       "",   // Auto-detect
		OpenIDEOnClick:     true, // Click notification to open IDE
		AlertOnIdle:        true,
		AlertOnPermission:  true,
		AlertOnStop:        false,
		AlertOnError:       false,
		CooldownSeconds:    5,
		Verbose:            false,
	}
}

// ConfigPaths returns the possible configuration file paths in priority order
func ConfigPaths() []string {
	home, _ := os.UserHomeDir()
	paths := []string{}

	// Check CLAUDE_PROJECT_DIR first (project-specific config)
	if projectDir := os.Getenv("CLAUDE_PROJECT_DIR"); projectDir != "" {
		paths = append(paths, filepath.Join(projectDir, ".claude", "alerter.json"))
	}

	// User home config
	if home != "" {
		paths = append(paths,
			filepath.Join(home, ".claude", "alerter.json"),
			filepath.Join(home, ".config", "claude-alerter", "config.json"),
		)
	}

	return paths
}

// Load loads configuration from the first available config file
func Load() (*Config, error) {
	config := DefaultConfig()

	for _, path := range ConfigPaths() {
		data, err := os.ReadFile(path)
		if err != nil {
			continue // File doesn't exist or can't be read
		}

		if err := json.Unmarshal(data, config); err != nil {
			return nil, err
		}
		return config, nil
	}

	// No config file found, use defaults
	return config, nil
}

// LoadFromFile loads configuration from a specific file
func LoadFromFile(path string) (*Config, error) {
	config := DefaultConfig()

	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	if err := json.Unmarshal(data, config); err != nil {
		return nil, err
	}

	return config, nil
}

// Save saves the configuration to the user's home directory
func (c *Config) Save() error {
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}

	configDir := filepath.Join(home, ".claude")
	if err := os.MkdirAll(configDir, 0755); err != nil {
		return err
	}

	data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(filepath.Join(configDir, "alerter.json"), data, 0644)
}

// SaveToProject saves the configuration to the current project
func (c *Config) SaveToProject(projectDir string) error {
	configDir := filepath.Join(projectDir, ".claude")
	if err := os.MkdirAll(configDir, 0755); err != nil {
		return err
	}

	data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(filepath.Join(configDir, "alerter.json"), data, 0644)
}

// ShouldAlertForProject checks if alerts should be sent for the given project
func (c *Config) ShouldAlertForProject(projectName string) bool {
	// If only_projects is set, check if project is in the list
	if len(c.OnlyProjects) > 0 {
		for _, p := range c.OnlyProjects {
			if p == projectName {
				return true
			}
		}
		return false
	}

	// Check ignore list
	for _, p := range c.IgnoreProjects {
		if p == projectName {
			return false
		}
	}

	return true
}
