// What: Shared helpers for gurt's commands — config loading,
//       provider/model resolution, provider construction, and a
//       fatal-error printer.
// Why: Keeps cmd_prompt.go about the prompt itself, and gives any later
//      command (a chat mode, say) the same setup path.
// Design notes: Requests set no temperature and a generous token limit:
//      current Claude and OpenAI reasoning models reject a non-default
//      temperature, and thinking models spend output tokens on reasoning
//      before the answer, so a tight limit returns an empty reply.
// Gotchas: fatalf is a generic name in package main — keep callers
//      passing a prefix string so the user-facing error makes clear
//      which command failed.

package main

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/mturilin/gurt/internal/config"
	"github.com/mturilin/gurt/internal/llm"
)

// answerMaxTokens is the default output-token limit.
const answerMaxTokens = 8192

// loadConfig resolves the config path (Locate() unless overridden), then
// loads it. Returns the loaded Config plus the path actually used (for
// `-v` logging).
func loadConfig(override string) (*config.Config, string, error) {
	path := override
	if path == "" {
		p, err := config.Locate()
		if err != nil {
			return nil, "", fmt.Errorf("config locate: %w", err)
		}
		path = p
	}
	cfg, err := config.Load(path)
	if err != nil {
		return nil, "", fmt.Errorf("config load: %w", err)
	}
	return cfg, path, nil
}

// resolve returns (providerName, modelName) for the given flags. It
// fails when no model is known for the provider.
func resolve(cfg *config.Config, providerFlag, modelFlag string) (string, string, error) {
	provName, err := cfg.ResolveProvider(providerFlag)
	if err != nil {
		return "", "", err
	}
	modelName := cfg.ResolveModel(provName, modelFlag)
	if err := requireModel(provName, modelName); err != nil {
		return "", "", err
	}
	return provName, modelName, nil
}

// openAICompatibleURLs are the public API base URLs of the providers
// served by llm.OpenAICompatible. "" keeps the SDK default
// (api.openai.com). A provider's `endpoint` in config overrides these.
var openAICompatibleURLs = map[string]string{
	"openai":     "",
	"groq":       "https://api.groq.com/openai/v1",
	"openrouter": "https://openrouter.ai/api/v1",
	"deepseek":   "https://api.deepseek.com/v1",
	"mistral":    "https://api.mistral.ai/v1",
	"ollama":     "", // from endpoint, see below
}

// buildProvider constructs the concrete llm.Provider for the named
// provider. The API key comes from the environment variable the
// provider's `env_key` names; a missing key is an error here rather than
// a 401 from the API. Ollama needs no key: its `endpoint` is the server
// root, and its OpenAI-compatible API is under /v1.
func buildProvider(name string, cfg *config.Config) (llm.Provider, error) {
	p := cfg.Provider(name)
	apiKey := func() (string, error) {
		if p.EnvKey == "" {
			return "", fmt.Errorf("%s: no env_key set in [%s]", name, name)
		}
		v := os.Getenv(p.EnvKey)
		if v == "" {
			return "", fmt.Errorf("%s: environment variable %s is not set (env_key in [%s])", name, p.EnvKey, name)
		}
		return v, nil
	}

	switch name {
	case "anthropic":
		return llm.NewAnthropic(p.EnvKey)
	case "gemini":
		key, err := apiKey()
		if err != nil {
			return nil, err
		}
		return llm.NewGemini(context.Background(), key, p.Endpoint)
	case "ollama":
		base := strings.TrimSuffix(p.Endpoint, "/")
		if base == "" {
			base = "http://localhost:11434"
		}
		if !strings.HasSuffix(base, "/v1") {
			base += "/v1"
		}
		return llm.NewOpenAICompatible(name, "ollama", base), nil
	}
	if base, ok := openAICompatibleURLs[name]; ok {
		key, err := apiKey()
		if err != nil {
			return nil, err
		}
		if p.Endpoint != "" {
			base = p.Endpoint
		}
		return llm.NewOpenAICompatible(name, key, base), nil
	}
	return nil, fmt.Errorf("unknown provider %q", name)
}

// requireModel turns an unresolved model into an error that says where to
// set one.
func requireModel(provider, model string) error {
	if model != "" {
		return nil
	}
	return fmt.Errorf("no model for provider %s: pass --model, set GURT_MODEL, or set model in [%s]", provider, provider)
}

func fatalf(prefix, format string, args ...any) {
	fmt.Fprintf(os.Stderr, prefix+": "+format+"\n", args...)
	os.Exit(1)
}
