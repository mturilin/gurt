// What: Provider and model resolution honoring the PRD precedence rules.
// Why: Resolution must be testable in isolation. Keep it pure — read env
//      explicitly here, no other I/O — so unit tests can override env
//      via t.Setenv without spinning up a process.
// Design notes: Auto-detection iterates ProviderOrder and picks the first
//      non-disabled provider whose env key is set. This keeps zero-config
//      working: drop an ANTHROPIC_API_KEY into the environment and gurt
//      picks Anthropic without any setup.
// Gotchas: Explicit selection (flag / env / default) is permissive — it
//      does NOT honor the `disabled` flag, because an explicit override
//      is by definition the user saying "use this anyway." Only the
//      auto-detect path respects `disabled`.

package config

import (
	"fmt"
	"os"
)

// ProviderOrder is the priority list for auto-detection.
var ProviderOrder = []string{
	"anthropic", "openai", "gemini", "groq",
	"openrouter", "ollama", "deepseek", "mistral",
}

// IsKnownProvider reports whether name is in ProviderOrder.
func IsKnownProvider(name string) bool {
	for _, n := range ProviderOrder {
		if n == name {
			return true
		}
	}
	return false
}

// ResolveProvider returns the provider name to use for this invocation.
//
// Precedence (highest wins):
//  1. flagProvider (from --provider)
//  2. GURT_PROVIDER env
//  3. c.Default.Provider
//  4. First provider in ProviderOrder that is non-disabled AND whose
//     env_key is set in the environment.
func (c *Config) ResolveProvider(flagProvider string) (string, error) {
	validate := func(name string) (string, error) {
		if !IsKnownProvider(name) {
			return "", fmt.Errorf("unknown provider %q (known: %v)", name, ProviderOrder)
		}
		return name, nil
	}
	if flagProvider != "" {
		return validate(flagProvider)
	}
	if v := os.Getenv("GURT_PROVIDER"); v != "" {
		return validate(v)
	}
	if c.Default.Provider != "" {
		return validate(c.Default.Provider)
	}
	for _, name := range ProviderOrder {
		p := c.Provider(name)
		if p.Disabled || p.EnvKey == "" {
			continue
		}
		if os.Getenv(p.EnvKey) != "" {
			return name, nil
		}
	}
	return "", fmt.Errorf("no provider configured and no provider env var set; run `gurt config path` to find your config")
}

// ResolveModel returns the model to use for the given provider. ""
// means no model is known: the caller reports it.
//
// Precedence (highest wins):
//  1. flagModel (from --model)
//  2. GURT_MODEL env
//  3. c.<provider>.Model
//  4. Defaults().<provider>.Model
func (c *Config) ResolveModel(provider, flagModel string) string {
	if flagModel != "" {
		return flagModel
	}
	if v := os.Getenv("GURT_MODEL"); v != "" {
		return v
	}
	if m := c.Provider(provider).Model; m != "" {
		return m
	}
	return Defaults().Provider(provider).Model
}
