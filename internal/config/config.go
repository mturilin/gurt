// What: TOML config schema, defaults, and load function for gurt.
// Why: Centralize all user-tunable settings (provider, model, per-mode
//      overrides, TUI prefs) in one place that's well-defined and
//      testable.
// Design notes: All known providers are explicit fields. Adding a new
//      provider requires implementing its LLM client anyway, so
//      schema-side enumeration is not a real limitation. Defaults()
//      returns a Config that is usable zero-config when an env key is
//      present (Anthropic auto-detects, others start disabled).
// Gotchas: TOML parsing via BurntSushi/toml is strict about types. The
//      Defaults() constructor must set every field the file might omit
//      so partial configs merge cleanly.

package config

import (
	"errors"
	"fmt"
	"io/fs"
	"os"

	"github.com/BurntSushi/toml"
)

type Config struct {
	Default     Default  `toml:"default"`
	Interactive Mode     `toml:"interactive"`
	Command     Mode     `toml:"command"`
	Anthropic   Provider `toml:"anthropic"`
	OpenAI      Provider `toml:"openai"`
	Gemini      Provider `toml:"gemini"`
	Groq        Provider `toml:"groq"`
	OpenRouter  Provider `toml:"openrouter"`
	Ollama      Provider `toml:"ollama"`
	DeepSeek    Provider `toml:"deepseek"`
	Mistral     Provider `toml:"mistral"`
}

type Default struct {
	Provider     string `toml:"provider"`
	MaxChatTurns int    `toml:"max_chat_turns"`
	Pager        string `toml:"pager"`
}

type Mode struct {
	Model     string `toml:"model"`
	PaneRatio string `toml:"pane_ratio,omitempty"`
}

type Provider struct {
	Disabled bool   `toml:"disabled"`
	EnvKey   string `toml:"env_key"`
	Model    string `toml:"model"`
	Endpoint string `toml:"endpoint,omitempty"`
}

// Provider returns the named provider section, or a zero Provider if the
// name is unknown. Use IsKnownProvider to disambiguate.
func (c *Config) Provider(name string) Provider {
	switch name {
	case "anthropic":
		return c.Anthropic
	case "openai":
		return c.OpenAI
	case "gemini":
		return c.Gemini
	case "groq":
		return c.Groq
	case "openrouter":
		return c.OpenRouter
	case "ollama":
		return c.Ollama
	case "deepseek":
		return c.DeepSeek
	case "mistral":
		return c.Mistral
	}
	return Provider{}
}

// Defaults returns the config used when no file exists or fields are missing.
// Keep this coherent with the example schema in docs/PRD.md.
func Defaults() *Config {
	return &Config{
		Default: Default{
			MaxChatTurns: 20,
			Pager:        "less -R -F -X",
		},
		Interactive: Mode{
			PaneRatio: "70:30",
		},
		Anthropic:  Provider{EnvKey: "ANTHROPIC_API_KEY", Model: "claude-sonnet-4-6"},
		OpenAI:     Provider{Disabled: true, EnvKey: "OPENAI_API_KEY", Model: "gpt-4o"},
		Gemini:     Provider{Disabled: true, EnvKey: "GEMINI_API_KEY", Model: "gemini-2.0-flash"},
		Groq:       Provider{Disabled: true, EnvKey: "GROQ_API_KEY", Model: "llama-3.3-70b-versatile"},
		OpenRouter: Provider{Disabled: true, EnvKey: "OPENROUTER_API_KEY"},
		Ollama:     Provider{Disabled: true, Endpoint: "http://localhost:11434", Model: "llama3.2"},
		DeepSeek:   Provider{Disabled: true, EnvKey: "DEEPSEEK_API_KEY"},
		Mistral:    Provider{Disabled: true, EnvKey: "MISTRAL_API_KEY"},
	}
}

// Load reads the config from path, returning Defaults() when the file
// does not exist. A present-but-malformed file returns an error.
func Load(path string) (*Config, error) {
	c := Defaults()
	if _, err := os.Stat(path); err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return c, nil
		}
		return nil, err
	}
	if _, err := toml.DecodeFile(path, c); err != nil {
		return nil, fmt.Errorf("parse %s: %w", path, err)
	}
	return c, nil
}
