package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Paths holds the resolved locations the OpenRouter provider reads and writes.
type Paths struct {
	ConfigDir  string
	ConfigFile string
	CacheDir   string
	CacheFile  string

	// LegacyConfigDir is the directory an earlier release used. It is read only
	// as a fallback so an existing configuration and credential keep working
	// after the rename; nothing is ever written there.
	LegacyConfigDir string
}

// ManagementTokenFile is the permission-restricted fallback for the
// management key. It is used only when the OS keyring is unavailable.
func (p Paths) ManagementTokenFile() string {
	return filepath.Join(p.ConfigDir, "management-token")
}

// APIKeyFile is the fallback file for a regular API key.
func (p Paths) APIKeyFile() string {
	return filepath.Join(p.ConfigDir, "api-key")
}

// LegacyConfigFile is the previous configuration file. It is consulted only
// when the current file is absent.
func (p Paths) LegacyConfigFile() string {
	return filepath.Join(p.LegacyConfigDir, "config.yaml")
}

// LegacyManagementTokenFile is the previous fallback file for the management
// key. It is consulted only after the current keyring and file come up empty.
func (p Paths) LegacyManagementTokenFile() string {
	return filepath.Join(p.LegacyConfigDir, "management-token")
}

// LegacyAPIKeyFile is the previous fallback file for a regular API key.
func (p Paths) LegacyAPIKeyFile() string {
	return filepath.Join(p.LegacyConfigDir, "api-key")
}

// DefaultPaths resolves platform-appropriate directories through the standard
// library so XDG and OS overrides are honoured automatically.
func DefaultPaths() (Paths, error) {
	configDir, err := userDir("XDG_CONFIG_HOME", os.UserConfigDir)
	if err != nil {
		return Paths{}, fmt.Errorf("config: resolve user config dir: %w", err)
	}
	cacheDir, err := userDir("XDG_CACHE_HOME", os.UserCacheDir)
	if err != nil {
		return Paths{}, fmt.Errorf("config: resolve user cache dir: %w", err)
	}

	p := Paths{
		ConfigDir:       filepath.Join(configDir, "burnblocks", "openrouter"),
		CacheDir:        filepath.Join(cacheDir, "burnblocks", "openrouter"),
		LegacyConfigDir: filepath.Join(configDir, "routeburn"),
	}
	p.ConfigFile = filepath.Join(p.ConfigDir, "config.yaml")
	p.CacheFile = filepath.Join(p.CacheDir, "snapshot.json")
	return p, nil
}

func parentDir(path string) string {
	dir := filepath.Dir(path)
	if dir == "" {
		return "."
	}
	return dir
}

// userDir prefers an explicit XDG directory when the user set one, and falls
// back to the platform-native location otherwise. On macOS the standard library
// ignores XDG, but users who set it expect it to win.
func userDir(envVar string, fallback func() (string, error)) (string, error) {
	if v := strings.TrimSpace(os.Getenv(envVar)); v != "" {
		return v, nil
	}
	return fallback()
}
