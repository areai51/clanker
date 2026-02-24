package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// TimeWindow represents a time range during which an app is allowed to run
type TimeWindow struct {
	Start string `json:"start"` // Format: "HH:MM" (24-hour)
	End   string `json:"end"`   // Format: "HH:MM" (24-hour)
}

// AllowedApp represents an app with its allowed time windows
type AllowedApp struct {
	Name        string       `json:"name"`        // Executable name (e.g., "chrome.exe")
	TimeWindows []TimeWindow `json:"time_windows"` // Allowed time ranges
}

// Config represents the main configuration
type Config struct {
	AllowedApps      []AllowedApp `json:"allowed_apps"`
	MaxActiveMinutes int          `json:"max_active_minutes"` // Default 45
	LogFile          string       `json:"log_file"`           // Path to log file
	CheckIntervalSec int          `json:"check_interval_sec"` // How often to check (default 5)
}

// DefaultConfig returns a config with sensible defaults
func DefaultConfig() *Config {
	appData := os.Getenv("APPDATA")
	if appData == "" {
		appData = "C:\\ProgramData\\Clanker"
	}

	return &Config{
		AllowedApps:      []AllowedApp{},
		MaxActiveMinutes: 45,
		LogFile:          filepath.Join(appData, "Clanker", "clanker.log"),
		CheckIntervalSec: 5,
	}
}

// Load reads and parses the config file
func Load(path string) (*Config, error) {
	cfg := DefaultConfig()

	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			// Return default config if file doesn't exist
			return cfg, nil
		}
		return nil, fmt.Errorf("reading config file: %w", err)
	}

	if err := json.Unmarshal(data, cfg); err != nil {
		return nil, fmt.Errorf("parsing config file: %w", err)
	}

	// Ensure log directory exists
	logDir := filepath.Dir(cfg.LogFile)
	if err := os.MkdirAll(logDir, 0755); err != nil {
		return nil, fmt.Errorf("creating log directory: %w", err)
	}

	return cfg, nil
}

// Save writes the config to a file
func (c *Config) Save(path string) error {
	data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return fmt.Errorf("marshaling config: %w", err)
	}

	if err := os.WriteFile(path, data, 0644); err != nil {
		return fmt.Errorf("writing config file: %w", err)
	}

	return nil
}

// IsAppAllowed checks if an app is allowed to run at the given time
func (c *Config) IsAppAllowed(appName string, t time.Time) bool {
	appName = strings.ToLower(appName)

	for _, allowedApp := range c.AllowedApps {
		if strings.ToLower(allowedApp.Name) == appName {
			if len(allowedApp.TimeWindows) == 0 {
				// No time windows means always allowed
				return true
			}

			currentTime := t.Format("15:04")

			for _, window := range allowedApp.TimeWindows {
				if c.isTimeInWindow(currentTime, window) {
					return true
				}
			}
			return false
		}
	}

	// App not in allowlist - not allowed
	return false
}

// isTimeInWindow checks if current time is within the given window
func (c *Config) isTimeInWindow(current string, window TimeWindow) bool {
	return current >= window.Start && current <= window.End
}

// GetConfigPath returns the default config file path
func GetConfigPath() string {
	programData := os.Getenv("PROGRAMDATA")
	if programData == "" {
		programData = "C:\\ProgramData"
	}
	return filepath.Join(programData, "Clanker", "config.json")
}
