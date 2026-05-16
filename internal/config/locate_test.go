// What: Tests for the XDG-aware config path locator.
// Why: Path resolution silently breaking is the kind of bug that leads
//      to "why isn't my config being read" reports. Lock in the
//      precedence rules.

package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLocate_GurtConfigOverride(t *testing.T) {
	t.Setenv("GURT_CONFIG", "/tmp/explicit.toml")
	t.Setenv("XDG_CONFIG_HOME", "/tmp/xdg")
	got, err := Locate()
	if err != nil {
		t.Fatal(err)
	}
	if got != "/tmp/explicit.toml" {
		t.Errorf("got %q, want /tmp/explicit.toml", got)
	}
}

func TestLocate_XDGOverride(t *testing.T) {
	t.Setenv("GURT_CONFIG", "")
	t.Setenv("XDG_CONFIG_HOME", "/tmp/xdg")
	got, err := Locate()
	if err != nil {
		t.Fatal(err)
	}
	want := "/tmp/xdg/gurt/config.toml"
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestLocate_HomeDefault(t *testing.T) {
	t.Setenv("GURT_CONFIG", "")
	t.Setenv("XDG_CONFIG_HOME", "")
	home, err := os.UserHomeDir()
	if err != nil {
		t.Skipf("no home dir: %v", err)
	}
	got, err := Locate()
	if err != nil {
		t.Fatal(err)
	}
	want := filepath.Join(home, ".config", "gurt", "config.toml")
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}
