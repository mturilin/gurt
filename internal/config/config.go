// What: TOML config schema, defaults, and load function for gurt.
// Why: Centralize all user-tunable settings (default provider, pager,
//      per-provider key variable, model and endpoint) in one place that's
//      well-defined and testable.
// Design notes: All known providers are explicit fields. Adding a new
//      provider requires implementing its LLM client anyway, so
//      schema-side enumeration is not a real limitation. Defaults()
//      returns a Config that is usable zero-config when an env key is
//      present: the providers with a default model (Anthropic, OpenAI,
//      Gemini, Groq) auto-detect; OpenRouter, DeepSeek and Mistral have
//      no sensible default model and Ollama needs a running server, so
//      those start disabled and are used only when named.
//      Defaults() is also the last rung of model resolution, so the
//      default model of each provider lives here and nowhere else.
// Gotchas: Keys gurt no longer reads ([interactive], [command],
//      [prompt], max_chat_turns from before gurt became a plain LLM
//      client) are ignored, not rejected: BurntSushi/toml leaves unknown
//      keys undecoded without an error, so old config files keep working.
//      TOML parsing via BurntSushi/toml is strict about types. The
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
	Default    Default  `toml:"default"`
	Anthropic  Provider `toml:"anthropic"`
	OpenAI     Provider `toml:"openai"`
	Gemini     Provider `toml:"gemini"`
	Groq       Provider `toml:"groq"`
	OpenRouter Provider `toml:"openrouter"`
	Ollama     Provider `toml:"ollama"`
	DeepSeek   Provider `toml:"deepseek"`
	Mistral    Provider `toml:"mistral"`
}

type Default struct {
	Provider string `toml:"provider"`
	Pager    string `toml:"pager"`
}

type Provider struct {
	Disabled bool   `toml:"disabled"`
	EnvKey   string `toml:"env_key"`
	Model    string `toml:"model"`
	Endpoint string `toml:"endpoint,omitempty"` // API base URL; "" = the provider's public API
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
		Default:    Default{Pager: "less -R -F -X"},
		Anthropic:  Provider{EnvKey: "ANTHROPIC_API_KEY", Model: "claude-sonnet-5-5"},
		OpenAI:     Provider{EnvKey: "OPENAI_API_KEY", Model: "gpt-6.1-sol"},
		Gemini:     Provider{EnvKey: "GEMINI_API_KEY", Model: "gemini-4-hydrogen"},
		Groq:       Provider{EnvKey: "GROQ_API_KEY", Model: "openai/gpt-oss-20b"},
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
