// SPDX-License-Identifier: GPL-3.0-only
package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/BurntSushi/toml"
)

// Config represents the application configuration
type Config struct {
	BaseURL       string            `toml:"base_url"`
	APIKey        string            `toml:"api_key"`
	DefaultDomain string            `toml:"default_domain"`
	ListSort      string            `toml:"list_sort"`
	Domains       map[string]string `toml:"domains"`
}

// Load loads configuration from file and environment variables
// Precedence: CLI flags (passed separately) > env vars > config file
func Load() (*Config, error) {
	cfg := &Config{
		ListSort: "domain,path", // default value
		Domains:  make(map[string]string),
	}

	// Load config file
	if err := loadConfigFile(cfg); err != nil {
		return nil, fmt.Errorf("loading config file: %w", err)
	}

	// Override with environment variables
	loadEnvVars(cfg)

	return cfg, nil
}

// loadConfigFile loads configuration from TOML file
func loadConfigFile(cfg *Config) error {
	configPath := getConfigPath()
	if configPath == "" {
		// No config file found, continue with defaults
		return nil
	}

	data, err := os.ReadFile(configPath)
	if err != nil {
		if os.IsNotExist(err) {
			// Config file doesn't exist, continue with defaults
			return nil
		}
		return fmt.Errorf("reading config file %s: %w", configPath, err)
	}

	// Unmarshal directly into cfg, preserving default values for unset fields
	if err := toml.Unmarshal(data, cfg); err != nil {
		return fmt.Errorf("parsing config file %s: %w", configPath, err)
	}

	return nil
}

// GetConfigPath returns the expected config file path using XDG conventions
// This is the path where the config file should be located, whether it exists or not
func GetConfigPath() string {
	// Check XDG_CONFIG_HOME
	if xdgConfigHome := os.Getenv("XDG_CONFIG_HOME"); xdgConfigHome != "" {
		return filepath.Join(xdgConfigHome, "goshlink", "config.toml")
	}

	// Fallback to ~/.config
	if homeDir, err := os.UserHomeDir(); err == nil {
		return filepath.Join(homeDir, ".config", "goshlink", "config.toml")
	}

	// Last resort fallback (should rarely happen)
	return filepath.Join(".config", "goshlink", "config.toml")
}

// getConfigPath returns the path to the config file if it exists, otherwise empty string
func getConfigPath() string {
	path := GetConfigPath()
	if fileExists(path) {
		return path
	}
	return ""
}

// fileExists checks if a file exists
func fileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

// loadEnvVars loads configuration from environment variables
func loadEnvVars(cfg *Config) {
	if val := os.Getenv("GOSHLINK_BASE_URL"); val != "" {
		cfg.BaseURL = val
	}
	if val := os.Getenv("GOSHLINK_API_KEY"); val != "" {
		cfg.APIKey = val
	}
	if val := os.Getenv("GOSHLINK_DEFAULT_DOMAIN"); val != "" {
		cfg.DefaultDomain = val
	}
	if val := os.Getenv("GOSHLINK_LIST_SORT"); val != "" {
		cfg.ListSort = val
	}
}

// Merge merges CLI flags into the configuration
// Only non-empty flag values override existing config
func (c *Config) Merge(baseURL, apiKey, defaultDomain string) {
	if baseURL != "" {
		c.BaseURL = baseURL
	}
	if apiKey != "" {
		c.APIKey = apiKey
	}
	if defaultDomain != "" {
		c.DefaultDomain = defaultDomain
	}
}

// Validate checks that required configuration values are present
func (c *Config) Validate() error {
	var missing []string

	if c.BaseURL == "" {
		missing = append(missing, "base_url")
	}
	if c.APIKey == "" {
		missing = append(missing, "api_key")
	}
	if c.DefaultDomain == "" {
		missing = append(missing, "default_domain")
	}

	if len(missing) > 0 {
		return fmt.Errorf("missing required configuration: %s", strings.Join(missing, ", "))
	}

	return nil
}

// ResolveDomain resolves a domain alias to the actual domain
// If the input contains a dot, it's treated as a literal domain
// Otherwise, it's looked up in the domains map
func (c *Config) ResolveDomain(domainOrAlias string) (string, error) {
	// If it contains a dot, treat as literal domain
	if strings.Contains(domainOrAlias, ".") {
		return domainOrAlias, nil
	}

	// Look up alias
	if domain, ok := c.Domains[domainOrAlias]; ok {
		return domain, nil
	}

	// Not found in aliases - return error
	return "", fmt.Errorf("unknown domain alias: %s", domainOrAlias)
}
