// What: Unit tests for provider and model resolution precedence.
// Why: Resolution rules are the kind of thing where a regression silently
//      changes user behavior (wrong model, wrong provider, silent fallback
//      to a different account). Pin them down with tests up front.
// Design notes: All env-sensitive tests use t.Setenv so they auto-restore
//      and stay isolated. Each test exercises one rung of the precedence
//      ladder.

package config

import (
	"testing"
)

func clearProviderEnv(t *testing.T) {
	t.Helper()
	t.Setenv("GURT_PROVIDER", "")
	t.Setenv("GURT_MODEL", "")
	c := Defaults()
	for _, name := range ProviderOrder {
		if k := c.Provider(name).EnvKey; k != "" {
			t.Setenv(k, "")
		}
	}
}

func TestResolveProvider_FlagWins(t *testing.T) {
	clearProviderEnv(t)
	t.Setenv("GURT_PROVIDER", "groq")
	c := Defaults()
	c.Default.Provider = "openai"
	got, err := c.ResolveProvider("gemini")
	if err != nil {
		t.Fatal(err)
	}
	if got != "gemini" {
		t.Errorf("got %q, want gemini (flag should beat env+default)", got)
	}
}

func TestResolveProvider_FlagUnknown(t *testing.T) {
	c := Defaults()
	_, err := c.ResolveProvider("doesnotexist")
	if err == nil {
		t.Fatal("want error for unknown provider")
	}
}

func TestResolveProvider_EnvBeatsDefault(t *testing.T) {
	clearProviderEnv(t)
	t.Setenv("GURT_PROVIDER", "groq")
	c := Defaults()
	c.Default.Provider = "openai"
	got, _ := c.ResolveProvider("")
	if got != "groq" {
		t.Errorf("got %q, want groq (env should beat default)", got)
	}
}

func TestResolveProvider_DefaultBeatsAutoDetect(t *testing.T) {
	clearProviderEnv(t)
	t.Setenv("ANTHROPIC_API_KEY", "sk-test")
	c := Defaults()
	c.Default.Provider = "groq"
	got, _ := c.ResolveProvider("")
	if got != "groq" {
		t.Errorf("got %q, want groq (default should beat auto-detect)", got)
	}
}

func TestResolveProvider_AutoDetect(t *testing.T) {
	clearProviderEnv(t)
	t.Setenv("OPENAI_API_KEY", "sk-test")
	c := Defaults()
	c.OpenAI.Disabled = false
	got, err := c.ResolveProvider("")
	if err != nil {
		t.Fatal(err)
	}
	if got != "openai" {
		t.Errorf("got %q, want openai (only key set)", got)
	}
}

func TestResolveProvider_AutoDetectSkipsDisabled(t *testing.T) {
	clearProviderEnv(t)
	t.Setenv("ANTHROPIC_API_KEY", "sk-test")
	t.Setenv("OPENAI_API_KEY", "sk-test")
	c := Defaults()
	c.Anthropic.Disabled = true
	c.OpenAI.Disabled = false
	got, _ := c.ResolveProvider("")
	if got != "openai" {
		t.Errorf("got %q, want openai (anthropic disabled)", got)
	}
}

func TestResolveProvider_NoneAvailable(t *testing.T) {
	clearProviderEnv(t)
	c := Defaults()
	_, err := c.ResolveProvider("")
	if err == nil {
		t.Fatal("want error when no provider available")
	}
}

func TestResolveModel_FlagWins(t *testing.T) {
	clearProviderEnv(t)
	t.Setenv("GURT_MODEL", "from-env")
	c := Defaults()
	c.Interactive.Model = "from-interactive"
	got := c.ResolveModel("anthropic", "interactive", "from-flag")
	if got != "from-flag" {
		t.Errorf("got %q, want from-flag", got)
	}
}

func TestResolveModel_EnvBeatsPerMode(t *testing.T) {
	clearProviderEnv(t)
	t.Setenv("GURT_MODEL", "from-env")
	c := Defaults()
	c.Interactive.Model = "from-interactive"
	got := c.ResolveModel("anthropic", "interactive", "")
	if got != "from-env" {
		t.Errorf("got %q, want from-env", got)
	}
}

func TestResolveModel_PerModeBeatsPerProvider(t *testing.T) {
	clearProviderEnv(t)
	c := Defaults()
	c.Interactive.Model = "from-interactive"
	c.Command.Model = "from-command"
	if got := c.ResolveModel("anthropic", "interactive", ""); got != "from-interactive" {
		t.Errorf("interactive: got %q, want from-interactive", got)
	}
	if got := c.ResolveModel("anthropic", "command", ""); got != "from-command" {
		t.Errorf("command: got %q, want from-command", got)
	}
}

func TestResolveModel_PerProviderBeatsHardcoded(t *testing.T) {
	clearProviderEnv(t)
	c := Defaults()
	// Anthropic.Model is set to "claude-sonnet-4-6" by Defaults()
	got := c.ResolveModel("anthropic", "interactive", "")
	if got != "claude-sonnet-4-6" {
		t.Errorf("got %q, want claude-sonnet-4-6", got)
	}
}

func TestResolveModel_FallbackToHardcoded(t *testing.T) {
	clearProviderEnv(t)
	c := Defaults()
	c.Anthropic.Model = ""
	got := c.ResolveModel("anthropic", "interactive", "")
	if got != "claude-sonnet-4-6" {
		t.Errorf("got %q, want claude-sonnet-4-6 (hardcoded fallback)", got)
	}
}
