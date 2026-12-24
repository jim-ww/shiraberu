package main

import (
	"os"
	"path/filepath"
)

// cacheHome returns the user cache directory: $XDG_CACHE_HOME or ~/.cache on
// Unix, ~/Library/Caches on macOS, %LocalAppData% on Windows.
func cacheHome() string {
	if dir, err := os.UserCacheDir(); err == nil {
		return dir
	}
	home, err := os.UserHomeDir()
	if err != nil {
		home = "."
	}
	return filepath.Join(home, ".cache")
}

// configHome returns the user config directory: $XDG_CONFIG_HOME or ~/.config on
// Unix, ~/Library/Application Support on macOS, %AppData% on Windows.
func configHome() string {
	if dir, err := os.UserConfigDir(); err == nil {
		return dir
	}
	home, err := os.UserHomeDir()
	if err != nil {
		home = "."
	}
	return filepath.Join(home, ".config")
}
