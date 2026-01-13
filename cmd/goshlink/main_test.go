// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/ginsys/goshlink/internal/config"
)

func TestGetConfigPath(t *testing.T) {
	tests := []struct {
		name           string
		xdgConfigHome  string
		setXDG         bool
		expectedSuffix string
	}{
		{
			name:           "with XDG_CONFIG_HOME set",
			xdgConfigHome:  "/custom/config",
			setXDG:         true,
			expectedSuffix: filepath.Join("custom", "config", "goshlink", "config.toml"),
		},
		{
			name:           "without XDG_CONFIG_HOME",
			xdgConfigHome:  "",
			setXDG:         false,
			expectedSuffix: filepath.Join(".config", "goshlink", "config.toml"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Save original XDG_CONFIG_HOME
			originalXDG := os.Getenv("XDG_CONFIG_HOME")
			defer func() {
				if originalXDG != "" {
					os.Setenv("XDG_CONFIG_HOME", originalXDG)
				} else {
					os.Unsetenv("XDG_CONFIG_HOME")
				}
			}()

			// Set or unset XDG_CONFIG_HOME for test
			if tt.setXDG {
				os.Setenv("XDG_CONFIG_HOME", tt.xdgConfigHome)
			} else {
				os.Unsetenv("XDG_CONFIG_HOME")
			}

			got := config.GetConfigPath()

			// Check that path contains expected suffix
			if !filepath.IsAbs(got) && !tt.setXDG {
				// When XDG is not set and home dir lookup fails, may get relative path
				// This is expected fallback behavior
			}

			// Verify the path ends with the expected structure
			if !endsWithPath(got, tt.expectedSuffix) {
				t.Errorf("config.GetConfigPath() = %v, want path ending with %v", got, tt.expectedSuffix)
			}
		})
	}
}

// endsWithPath checks if the given path ends with the expected suffix
func endsWithPath(fullPath, suffix string) bool {
	// Normalize both paths for comparison
	fullPath = filepath.Clean(fullPath)
	suffix = filepath.Clean(suffix)

	// Check if fullPath ends with suffix
	return len(fullPath) >= len(suffix) &&
		fullPath[len(fullPath)-len(suffix):] == suffix
}
