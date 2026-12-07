// What: Unit tests for provider and model resolution precedence.
// Why: Resolution rules are the kind of thing where a regression silently
//      changes user behavior (wrong model, wrong provider, silent fallback
//      to a different account). Pin them down with tests up front.
// Design notes: All env-sensitive tests use t.Setenv so they auto-restore
//      and stay isolated. Each test exercises one rung of the precedence
//      ladder.

package config

import (
	"os"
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
	c.Anthropic.Model = "from-config"
	if got := c.ResolveModel("anthropic", "from-flag"); got != "from-flag" {
		t.Errorf("got %q, want from-flag", got)
	}
}

func TestResolveModel_EnvBeatsConfig(t *testing.T) {
	clearProviderEnv(t)
	t.Setenv("GURT_MODEL", "from-env")
	c := Defaults()
	c.Anthropic.Model = "from-config"
	if got := c.ResolveModel("anthropic", ""); got != "from-env" {
		t.Errorf("got %q, want from-env", got)
	}
}

func TestResolveModel_ConfigBeatsDefault(t *testing.T) {
	clearProviderEnv(t)
	c := Defaults()
	c.Gemini.Model = "from-config"
	if got := c.ResolveModel("gemini", ""); got != "from-config" {
		t.Errorf("got %q, want from-config", got)
	}
}

func TestResolveModel_FallbackToDefault(t *testing.T) {
	clearProviderEnv(t)
	c := Defaults()
	c.Anthropic.Model = ""
	if got := c.ResolveModel("anthropic", ""); got != "claude-sonnet-5-5" {
		t.Errorf("got %q, want claude-sonnet-5-5 (built-in default)", got)
	}
}

func TestResolveModel_NoDefaultIsEmpty(t *testing.T) {
	clearProviderEnv(t)
	c := Defaults()
	if got := c.ResolveModel("openrouter", ""); got != "" {
		t.Errorf("got %q, want empty (openrouter has no default model)", got)
	}
}

func TestLoad_IgnoresRetiredKeys(t *testing.T) {
	path := t.TempDir() + "/config.toml"
	old := "[default]\nprovider = \"gemini\"\nmax_chat_turns = 20\n\n[interactive]\nmodel = \"x\"\npane_ratio = \"70:30\"\n\n[command]\nmodel = \"y\"\n"
	if err := os.WriteFile(path, []byte(old), 0o600); err != nil {
		t.Fatal(err)
	}
	c, err := Load(path)
	if err != nil {
		t.Fatalf("old config must still load: %v", err)
	}
	if c.Default.Provider != "gemini" {
		t.Errorf("provider = %q, want gemini", c.Default.Provider)
	}
}
