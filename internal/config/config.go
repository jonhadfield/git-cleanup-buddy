package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

// Config represents the application configuration
type Config struct {
	BaseBranch        string   `json:"baseBranch"`
	StaleDays         int      `json:"staleDays"`
	ProtectedBranches []string `json:"protectedBranches"`
	UI                UIConfig `json:"ui"`
}

// UIConfig represents UI-specific configuration
type UIConfig struct {
	DefaultSort string `json:"defaultSort"` // "name", "date", "author"
}

// DefaultConfig returns the default configuration
func DefaultConfig() *Config {
	return &Config{
		BaseBranch: "main",
		StaleDays:  60,
		ProtectedBranches: []string{
			"main",
			"master",
			"develop",
			"production",
		},
		UI: UIConfig{
			DefaultSort: "date",
		},
	}
}

// GetConfigPath returns the path to the configuration file
func GetConfigPath() (string, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("failed to get home directory: %w", err)
	}
	return filepath.Join(homeDir, ".git-cleanup-buddy.json"), nil
}

// Load reads the configuration from file, creating a default if it doesn't exist
func Load() (*Config, error) {
	configPath, err := GetConfigPath()
	if err != nil {
		return nil, err
	}

	// If config doesn't exist, create default
	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		cfg := DefaultConfig()
		if err := Save(cfg); err != nil {
			return nil, fmt.Errorf("failed to create default config: %w", err)
		}
		return cfg, nil
	}

	// Read existing config
	data, err := os.ReadFile(configPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("failed to parse config file: %w", err)
	}

	return &cfg, nil
}

// Save writes the configuration to file
func Save(cfg *Config) error {
	configPath, err := GetConfigPath()
	if err != nil {
		return err
	}

	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal config: %w", err)
	}

	if err := os.WriteFile(configPath, data, 0644); err != nil {
		return fmt.Errorf("failed to write config file: %w", err)
	}

	return nil
}

// Merge merges CLI flags into the configuration
func (c *Config) Merge(baseBranch string, staleDays int) {
	if baseBranch != "" {
		c.BaseBranch = baseBranch
	}
	if staleDays > 0 {
		c.StaleDays = staleDays
	}
}
