// SPDX-License-Identifier: GPL-3.0-only
package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestResolveDomain(t *testing.T) {
	cfg := &Config{
		Domains: map[string]string{
			"prod": "s.example.com",
			"work": "go.example.net",
			"lab":  "s.home.arpa",
		},
	}

	tests := []struct {
		name        string
		input       string
		expected    string
		expectError bool
	}{
		{
			name:        "literal domain with dot",
			input:       "s.example.com",
			expected:    "s.example.com",
			expectError: false,
		},
		{
			name:        "alias prod",
			input:       "prod",
			expected:    "s.example.com",
			expectError: false,
		},
		{
			name:        "alias work",
			input:       "work",
			expected:    "go.example.net",
			expectError: false,
		},
		{
			name:        "alias lab",
			input:       "lab",
			expected:    "s.home.arpa",
			expectError: false,
		},
		{
			name:        "unknown alias",
			input:       "unknown",
			expected:    "",
			expectError: true,
		},
		{
			name:        "literal with subdomain",
			input:       "short.example.com",
			expected:    "short.example.com",
			expectError: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := cfg.ResolveDomain(tt.input)

			if tt.expectError {
				if err == nil {
					t.Errorf("expected error but got none")
				}
			} else {
				if err != nil {
					t.Errorf("unexpected error: %v", err)
				}
				if result != tt.expected {
					t.Errorf("expected %q, got %q", tt.expected, result)
				}
			}
		})
	}
}

func TestValidate(t *testing.T) {
	tests := []struct {
		name        string
		cfg         *Config
		expectError bool
	}{
		{
			name: "valid config",
			cfg: &Config{
				BaseURL:       "https://s.example.com",
				APIKey:        "test-key",
				DefaultDomain: "s.example.com",
			},
			expectError: false,
		},
		{
			name: "missing base_url",
			cfg: &Config{
				APIKey:        "test-key",
				DefaultDomain: "s.example.com",
			},
			expectError: true,
		},
		{
			name: "missing api_key",
			cfg: &Config{
				BaseURL:       "https://s.example.com",
				DefaultDomain: "s.example.com",
			},
			expectError: true,
		},
		{
			name: "missing default_domain",
			cfg: &Config{
				BaseURL: "https://s.example.com",
				APIKey:  "test-key",
			},
			expectError: true,
		},
		{
			name:        "all missing",
			cfg:         &Config{},
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.cfg.Validate()

			if tt.expectError {
				if err == nil {
					t.Errorf("expected error but got none")
				}
			} else {
				if err != nil {
					t.Errorf("unexpected error: %v", err)
				}
			}
		})
	}
}

func TestMerge(t *testing.T) {
	cfg := &Config{
		BaseURL:       "https://original.com",
		APIKey:        "original-key",
		DefaultDomain: "original.com",
	}

	cfg.Merge("https://new.com", "", "new.com")

	if cfg.BaseURL != "https://new.com" {
		t.Errorf("expected BaseURL to be updated to 'https://new.com', got %q", cfg.BaseURL)
	}

	if cfg.APIKey != "original-key" {
		t.Errorf("expected APIKey to remain 'original-key', got %q", cfg.APIKey)
	}

	if cfg.DefaultDomain != "new.com" {
		t.Errorf("expected DefaultDomain to be updated to 'new.com', got %q", cfg.DefaultDomain)
	}
}

func TestLoadEnvVars(t *testing.T) {
	// Set environment variables
	os.Setenv("GOSHLINK_BASE_URL", "https://env.example.com")
	os.Setenv("GOSHLINK_API_KEY", "env-key")
	os.Setenv("GOSHLINK_DEFAULT_DOMAIN", "env.example.com")
	os.Setenv("GOSHLINK_LIST_SORT", "path,domain")
	defer func() {
		os.Unsetenv("GOSHLINK_BASE_URL")
		os.Unsetenv("GOSHLINK_API_KEY")
		os.Unsetenv("GOSHLINK_DEFAULT_DOMAIN")
		os.Unsetenv("GOSHLINK_LIST_SORT")
	}()

	cfg := &Config{}
	loadEnvVars(cfg)

	if cfg.BaseURL != "https://env.example.com" {
		t.Errorf("expected BaseURL 'https://env.example.com', got %q", cfg.BaseURL)
	}

	if cfg.APIKey != "env-key" {
		t.Errorf("expected APIKey 'env-key', got %q", cfg.APIKey)
	}

	if cfg.DefaultDomain != "env.example.com" {
		t.Errorf("expected DefaultDomain 'env.example.com', got %q", cfg.DefaultDomain)
	}

	if cfg.ListSort != "path,domain" {
		t.Errorf("expected ListSort 'path,domain', got %q", cfg.ListSort)
	}
}

func TestLoadConfigFile(t *testing.T) {
	// Create a temporary config file
	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, "config.toml")

	configContent := `
base_url = "https://file.example.com"
api_key = "file-key"
default_domain = "file.example.com"
list_sort = "domain,path"

[domains]
test = "test.example.com"
`

	if err := os.WriteFile(configPath, []byte(configContent), 0644); err != nil {
		t.Fatalf("failed to write config file: %v", err)
	}

	// Override XDG_CONFIG_HOME to use temp directory
	os.Setenv("XDG_CONFIG_HOME", tmpDir)
	defer os.Unsetenv("XDG_CONFIG_HOME")

	// Create subdirectory structure
	configDir := filepath.Join(tmpDir, "goshlink")
	if err := os.MkdirAll(configDir, 0755); err != nil {
		t.Fatalf("failed to create config directory: %v", err)
	}

	finalConfigPath := filepath.Join(configDir, "config.toml")
	if err := os.WriteFile(finalConfigPath, []byte(configContent), 0644); err != nil {
		t.Fatalf("failed to write final config file: %v", err)
	}

	cfg := &Config{
		Domains: make(map[string]string),
	}

	if err := loadConfigFile(cfg); err != nil {
		t.Fatalf("failed to load config file: %v", err)
	}

	if cfg.BaseURL != "https://file.example.com" {
		t.Errorf("expected BaseURL 'https://file.example.com', got %q", cfg.BaseURL)
	}

	if cfg.APIKey != "file-key" {
		t.Errorf("expected APIKey 'file-key', got %q", cfg.APIKey)
	}

	if cfg.DefaultDomain != "file.example.com" {
		t.Errorf("expected DefaultDomain 'file.example.com', got %q", cfg.DefaultDomain)
	}

	if cfg.ListSort != "domain,path" {
		t.Errorf("expected ListSort 'domain,path', got %q", cfg.ListSort)
	}

	if domain, ok := cfg.Domains["test"]; !ok || domain != "test.example.com" {
		t.Errorf("expected Domains['test'] = 'test.example.com', got %q", domain)
	}
}
