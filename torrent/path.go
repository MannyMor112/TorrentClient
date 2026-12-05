package torrent

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

// ExpandPath resolves leading "~" or "$HOME" prefixes using os.UserHomeDir (so
// cross-platform configs work on Windows where $HOME is usually unset),
// expands any remaining environment variables, and returns a cleaned OS path.
func ExpandPath(p string) string {
	if p == "" {
		return ""
	}
	if home, err := os.UserHomeDir(); err == nil && home != "" {
		switch {
		case p == "~" || p == "$HOME":
			return filepath.Clean(home)
		case strings.HasPrefix(p, "~/") || strings.HasPrefix(p, `~\`):
			p = home + string(os.PathSeparator) + p[2:]
		case strings.HasPrefix(p, "$HOME/") || strings.HasPrefix(p, `$HOME\`):
			p = home + string(os.PathSeparator) + p[len("$HOME/"):]
		}
	}
	p = os.ExpandEnv(p)
	return filepath.Clean(filepath.FromSlash(p))
}

// DefaultConfigDir returns the OS-native directory for Stratum's config and
// resume database.
func DefaultConfigDir() string {
	appDir := "Stratum"
	if runtime.GOOS == "linux" {
		appDir = "stratum"
	}
	if dir, err := os.UserConfigDir(); err == nil && dir != "" {
		return filepath.Join(dir, appDir)
	}
	if home, err := os.UserHomeDir(); err == nil && home != "" {
		return filepath.Join(home, ".stratum")
	}
	return "."
}

// DefaultDataDir returns the default download directory inside the user's
// Downloads folder.
func DefaultDataDir() string {
	if home, err := os.UserHomeDir(); err == nil && home != "" {
		return filepath.Join(home, "Downloads", "Stratum")
	}
	return filepath.FromSlash("./downloads")
}

// DefaultDatabasePath returns the default BoltDB session database path.
func DefaultDatabasePath() string {
	return filepath.Join(DefaultConfigDir(), "session.db")
}

// DefaultConfigPath returns the default YAML configuration file path.
func DefaultConfigPath() string {
	return filepath.Join(DefaultConfigDir(), "config.yaml")
}
