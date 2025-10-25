package config

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestDefaultConfig(t *testing.T) {
	cfg := DefaultConfig()

	if cfg == nil {
		t.Fatal("DefaultConfig() returned nil")
	}

	if cfg.BaseBranch != "main" {
		t.Errorf("DefaultConfig().BaseBranch = %v, want 'main'", cfg.BaseBranch)
	}

	if cfg.StaleDays != 60 {
		t.Errorf("DefaultConfig().StaleDays = %v, want 60", cfg.StaleDays)
	}

	if len(cfg.ProtectedBranches) != 4 {
		t.Errorf("DefaultConfig().ProtectedBranches has %d items, want 4", len(cfg.ProtectedBranches))
	}

	expectedProtected := []string{"main", "master", "develop", "production"}
	for i, expected := range expectedProtected {
		if cfg.ProtectedBranches[i] != expected {
			t.Errorf("DefaultConfig().ProtectedBranches[%d] = %v, want %v", i, cfg.ProtectedBranches[i], expected)
		}
	}

	if cfg.UI.DefaultSort != "date" {
		t.Errorf("DefaultConfig().UI.DefaultSort = %v, want 'date'", cfg.UI.DefaultSort)
	}
}

func TestConfigMerge(t *testing.T) {
	tests := []struct {
		name           string
		initial        *Config
		baseBranch     string
		staleDays      int
		wantBaseBranch string
		wantStaleDays  int
	}{
		{
			name:           "merge both values",
			initial:        DefaultConfig(),
			baseBranch:     "master",
			staleDays:      30,
			wantBaseBranch: "master",
			wantStaleDays:  30,
		},
		{
			name:           "merge only base branch",
			initial:        DefaultConfig(),
			baseBranch:     "develop",
			staleDays:      0,
			wantBaseBranch: "develop",
			wantStaleDays:  60, // unchanged from default
		},
		{
			name:           "merge only stale days",
			initial:        DefaultConfig(),
			baseBranch:     "",
			staleDays:      90,
			wantBaseBranch: "main", // unchanged from default
			wantStaleDays:  90,
		},
		{
			name:           "merge nothing (empty values)",
			initial:        DefaultConfig(),
			baseBranch:     "",
			staleDays:      0,
			wantBaseBranch: "main",
			wantStaleDays:  60,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.initial.Merge(tt.baseBranch, tt.staleDays)

			if tt.initial.BaseBranch != tt.wantBaseBranch {
				t.Errorf("After Merge(), BaseBranch = %v, want %v", tt.initial.BaseBranch, tt.wantBaseBranch)
			}

			if tt.initial.StaleDays != tt.wantStaleDays {
				t.Errorf("After Merge(), StaleDays = %v, want %v", tt.initial.StaleDays, tt.wantStaleDays)
			}
		})
	}
}

func TestSaveAndLoad(t *testing.T) {
	// Create a temporary config file path
	tmpDir := t.TempDir()
	tmpConfigPath := filepath.Join(tmpDir, ".git-cleanup-buddy.json")

	// Override home directory for testing
	os.Setenv("HOME", tmpDir)
	defer os.Unsetenv("HOME")

	t.Run("save config", func(t *testing.T) {
		cfg := &Config{
			BaseBranch: "develop",
			StaleDays:  45,
			ProtectedBranches: []string{"main", "develop"},
			UI: UIConfig{
				DefaultSort: "name",
			},
		}

		err := Save(cfg)
		if err != nil {
			t.Fatalf("Save() error = %v", err)
		}

		// Verify file exists
		if _, err := os.Stat(tmpConfigPath); os.IsNotExist(err) {
			t.Error("Config file was not created")
		}

		// Verify file content
		data, err := os.ReadFile(tmpConfigPath)
		if err != nil {
			t.Fatalf("Failed to read config file: %v", err)
		}

		var savedCfg Config
		if err := json.Unmarshal(data, &savedCfg); err != nil {
			t.Fatalf("Failed to unmarshal config: %v", err)
		}

		if savedCfg.BaseBranch != "develop" {
			t.Errorf("Saved config BaseBranch = %v, want 'develop'", savedCfg.BaseBranch)
		}
	})

	t.Run("load existing config", func(t *testing.T) {
		cfg, err := Load()
		if err != nil {
			t.Fatalf("Load() error = %v", err)
		}

		if cfg.BaseBranch != "develop" {
			t.Errorf("Loaded config BaseBranch = %v, want 'develop'", cfg.BaseBranch)
		}

		if cfg.StaleDays != 45 {
			t.Errorf("Loaded config StaleDays = %v, want 45", cfg.StaleDays)
		}
	})

	t.Run("load creates default when not exists", func(t *testing.T) {
		// Remove the config file
		os.Remove(tmpConfigPath)

		cfg, err := Load()
		if err != nil {
			t.Fatalf("Load() error = %v", err)
		}

		// Should return default config
		if cfg.BaseBranch != "main" {
			t.Errorf("Default config BaseBranch = %v, want 'main'", cfg.BaseBranch)
		}

		// Should have created the file
		if _, err := os.Stat(tmpConfigPath); os.IsNotExist(err) {
			t.Error("Default config file was not created")
		}
	})

	t.Run("load invalid JSON", func(t *testing.T) {
		// Write invalid JSON
		os.WriteFile(tmpConfigPath, []byte("invalid json{"), 0644)

		_, err := Load()
		if err == nil {
			t.Error("Load() expected error for invalid JSON, got nil")
		}
	})
}

func TestGetConfigPath(t *testing.T) {
	// Create a temporary home directory for testing
	tmpDir := t.TempDir()

	// Set HOME environment variable
	os.Setenv("HOME", tmpDir)
	defer os.Unsetenv("HOME")

	path, err := GetConfigPath()
	if err != nil {
		t.Fatalf("GetConfigPath() error = %v", err)
	}

	if path == "" {
		t.Error("GetConfigPath() returned empty string")
	}

	if filepath.Base(path) != ".git-cleanup-buddy.json" {
		t.Errorf("GetConfigPath() filename = %v, want '.git-cleanup-buddy.json'", filepath.Base(path))
	}
}
