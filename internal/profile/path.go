package profile

import (
	"os"
	"path/filepath"
	"runtime"
)

// DefaultPath resolves the conventional profile location for goos. It does not
// touch the filesystem, so tests and callers can inject the environment.
//
// Linux follows XDG: $XDG_STATE_HOME/mob3/profile.bin, or
// ~/.local/state/mob3/profile.bin. macOS uses Application Support. Other
// platforms are not supported and report false.
func DefaultPath(goos, home, xdgState string) (string, bool) {
	if home == "" || !filepath.IsAbs(home) {
		return "", false
	}
	switch goos {
	case "darwin":
		return filepath.Join(home, "Library", "Application Support", "mob3", "profile.bin"), true
	case "linux":
		if xdgState != "" && filepath.IsAbs(xdgState) {
			return filepath.Join(xdgState, "mob3", "profile.bin"), true
		}
		return filepath.Join(home, ".local", "state", "mob3", "profile.bin"), true
	}
	return "", false
}

// SystemDefaultPath is DefaultPath for the running process.
func SystemDefaultPath() (string, bool) {
	return DefaultPath(runtime.GOOS, os.Getenv("HOME"), os.Getenv("XDG_STATE_HOME"))
}
