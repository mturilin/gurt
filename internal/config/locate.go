// What: XDG-aware locator for gurt's config file.
// Why: Standardize where config lives across systems and let users
//      override via GURT_CONFIG or XDG_CONFIG_HOME without code changes.
// Design notes: Plain stdlib. Does not check whether the file actually
//      exists — that's Load()'s job. Locate() always returns a path so
//      callers can print/create it.
// Gotchas: GURT_CONFIG takes precedence over XDG, matching the principle
//      that explicit per-invocation overrides win.

package config

import (
	"os"
	"path/filepath"
)

// Locate returns the path where gurt should read its config file.
//
// Precedence (highest wins):
//  1. GURT_CONFIG env var
//  2. $XDG_CONFIG_HOME/gurt/config.toml
//  3. ~/.config/gurt/config.toml
func Locate() (string, error) {
	if v := os.Getenv("GURT_CONFIG"); v != "" {
		return v, nil
	}
	if v := os.Getenv("XDG_CONFIG_HOME"); v != "" {
		return filepath.Join(v, "gurt", "config.toml"), nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".config", "gurt", "config.toml"), nil
}
