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
