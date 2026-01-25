// Package config handles loading and managing ExShell's configuration.
// A shell is only as good as its configuration, and ours is gonna be epic.
// It smartly detects the OS to find the config file in the right place.
package config

import (
	"os"
	"path/filepath"
	"runtime"
)

// GetConfigDir returns the appropriate configuration directory based on the OS.
// This is how we play nice with different systems.
// On Linux, it respects the XDG Base Directory Specification (~/.config/exshell).
// On Windows, it uses the AppData directory (%APPDATA%/ExShell).
// On macOS, it would use ~/Library/Application Support/ExShell.
// So clean, so fresh.
func GetConfigDir() (string, error) {
	var configDir string

	switch runtime.GOOS {
	case "windows":
		// On Windows, we use the %APPDATA% directory. It's the "Windows way".
		appData := os.Getenv("APPDATA")
		if appData == "" {
			// If APPDATA is not set, we fall back to the user's home directory.
			// This is our error-tolerant side showing.
			homeDir, err := os.UserHomeDir()
			if err != nil {
				return "", err
			}
			configDir = filepath.Join(homeDir, "ExShell")
		} else {
			configDir = filepath.Join(appData, "ExShell")
		}

	case "linux":
		// On Linux, we follow the XDG standard like good citizens.
		// $XDG_CONFIG_HOME or default to ~/.config
		xdgConfigHome := os.Getenv("XDG_CONFIG_HOME")
		if xdgConfigHome == "" {
			homeDir, err := os.UserHomeDir()
			if err != nil {
				return "", err
			}
			xdgConfigHome = filepath.Join(homeDir, ".config")
		}
		configDir = filepath.Join(xdgConfigHome, "exshell")

	case "darwin":
		// macOS also has a special place for app configs.
		homeDir, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		configDir = filepath.Join(homeDir, "Library", "Application Support", "ExShell")

	default:
		// For any other exotic OS, we'll just use the home directory.
		// We're inclusive like that.
		homeDir, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		configDir = filepath.Join(homeDir, ".exshell")
	}

	// Create the directory if it doesn't exist.
	// We're proactive and don't wait for things to fail.
	err := os.MkdirAll(configDir, 0750)
	if err != nil {
		return "", err
	}

	return configDir, nil
}
