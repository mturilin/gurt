// What: Shared helpers used by the `ask` and `man` subcommands —
//       config loading, provider/model resolution, provider
//       construction, the tool-use loop, and a fatal-error printer.
// Why: Pull common scaffolding out of cmd_ask.go and cmd_man.go so the
//      subcommand files stay focused on their prompts and arg parsing.
// Design notes: runToolLoop drives the LLM call → tool execution →
//      followup-call cycle. It mutates the local copy of req.Messages
//      to extend the transcript, and caps iterations at
//      maxToolLoopRounds so a misbehaving model can't burn unbounded
//      tokens. The cap defined in tools.go is also referenced here.
// Gotchas: fatalf is a generic name in package main — keep callers
//      passing a prefix string so the user-facing error makes clear
//      which subcommand failed.

package main

import (
	"context"
	"fmt"
	"os"

	"github.com/mturilin/gurt/internal/config"
	"github.com/mturilin/gurt/internal/llm"
)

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

// resolve returns (providerName, modelName) for the given flags and
// mode ("interactive" | "command").
func resolve(cfg *config.Config, providerFlag, modelFlag, mode string) (string, string, error) {
	provName, err := cfg.ResolveProvider(providerFlag)
	if err != nil {
		return "", "", err
	}
	modelName := cfg.ResolveModel(provName, mode, modelFlag)
	return provName, modelName, nil
}

// buildProvider constructs the concrete llm.Provider for the named
// provider. Only Anthropic is implemented in M2; others return a clear
// "not implemented" error so users discover the limitation cleanly.
func buildProvider(name string, cfg *config.Config) (llm.Provider, error) {
	switch name {
	case "anthropic":
		return llm.NewAnthropic(cfg.Anthropic.EnvKey)
	default:
		return nil, fmt.Errorf("provider %q is declared in config but not yet implemented (only anthropic is wired)", name)
	}
}

// runToolLoop drives the LLM call until the model returns a final
// answer (StopReason != "tool_use") or the loop cap is hit. Each tool
// call requested by the model is dispatched via runToolUse and the
// result is appended to the transcript before the next call.
//
// Returns the final accumulated text from the model.
func runToolLoop(ctx context.Context, provider llm.Provider, req llm.Request) (string, error) {
	for round := 0; round < maxToolLoopRounds; round++ {
		resp, err := provider.Complete(ctx, req)
		if err != nil {
			return "", err
		}
		if resp.StopReason != "tool_use" {
			return resp.Text, nil
		}

		// Append the assistant turn that requested the tool calls.
		req.Messages = append(req.Messages, llm.Message{
			Role:     llm.RoleAssistant,
			Text:     resp.Text,
			ToolUses: resp.ToolUses,
		})

		// Run each tool and collect results.
		results := make([]llm.ToolResult, 0, len(resp.ToolUses))
		for _, use := range resp.ToolUses {
			results = append(results, runToolUse(use))
		}

		// Append the user turn with all tool results.
		req.Messages = append(req.Messages, llm.Message{
			Role:        llm.RoleUser,
			ToolResults: results,
		})
	}
	return "", fmt.Errorf("tool loop exceeded %d rounds without a final answer", maxToolLoopRounds)
}

func fatalf(prefix, format string, args ...any) {
	fmt.Fprintf(os.Stderr, prefix+": "+format+"\n", args...)
	os.Exit(1)
}
