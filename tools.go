// What: Tool definitions exposed to the LLM, plus a dispatcher that runs
//       a tool call and returns its result.
// Why: Both `ask` and `man` subcommands give the LLM the same toolset
//      (currently just `load_man_page`) so it can ground its answers in
//      real man content as needed. Sharing one definition + runner here
//      keeps both call sites consistent.
// Design notes: Tools are declared as plain map[string]any to match the
//      llm.Tool schema field, which uses JSON Schema. The runner switches
//      on tool name and returns a textual result; errors are returned as
//      tool results (IsError=true) so the model can recover, not as Go
//      errors that abort the loop.
// Gotchas: load_man_page truncates output to maxManBytes to avoid blowing
//      the context window on huge pages (e.g., bash, ffmpeg).

package main

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"strings"

	"github.com/mturilin/gurt/internal/llm"
)

const (
	maxManBytes      = 8000
	loadManPageName  = "load_man_page"
	maxToolLoopRounds = 5
)

// gurtTools returns the tools gurt exposes to the LLM in both ask and
// man subcommands.
func gurtTools() []llm.Tool {
	return []llm.Tool{
		{
			Name: loadManPageName,
			Description: "Load the man page for a unix command. Use this when you need to verify flags or syntax for a specific command before answering. Returns the rendered text of the man page (truncated for very long pages).",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"command": map[string]any{
						"type":        "string",
						"description": "Command name (e.g. 'find', 'grep').",
					},
					"section": map[string]any{
						"type":        "integer",
						"description": "Optional man section number (e.g. 2 for syscalls, 3 for library functions).",
					},
				},
				"required": []string{"command"},
			},
		},
	}
}

// runToolUse dispatches a single tool call and returns its result. A
// failed tool returns an llm.ToolResult with IsError=true rather than a
// Go error — the model can read the error and adjust.
func runToolUse(use llm.ToolUse) llm.ToolResult {
	switch use.Name {
	case loadManPageName:
		return runLoadManPage(use)
	default:
		return llm.ToolResult{
			ToolUseID: use.ID,
			Content:   fmt.Sprintf("unknown tool %q", use.Name),
			IsError:   true,
		}
	}
}

func runLoadManPage(use llm.ToolUse) llm.ToolResult {
	var args struct {
		Command string `json:"command"`
		Section int    `json:"section"`
	}
	if err := json.Unmarshal(use.Input, &args); err != nil {
		return llm.ToolResult{
			ToolUseID: use.ID,
			Content:   fmt.Sprintf("bad input: %v", err),
			IsError:   true,
		}
	}
	if args.Command == "" {
		return llm.ToolResult{
			ToolUseID: use.ID,
			Content:   "missing required field `command`",
			IsError:   true,
		}
	}

	text, err := fetchManSectioned(args.Command, args.Section)
	if err != nil {
		return llm.ToolResult{
			ToolUseID: use.ID,
			Content:   err.Error(),
			IsError:   true,
		}
	}
	if len(text) > maxManBytes {
		text = text[:maxManBytes] + "\n\n[... truncated; page exceeds limit ...]"
	}
	return llm.ToolResult{
		ToolUseID: use.ID,
		Content:   text,
	}
}

// fetchManSectioned runs `man [section] <cmd>` with the pager disabled
// and a fixed width. Section 0 means "no section specified".
func fetchManSectioned(command string, section int) (string, error) {
	var cmd *exec.Cmd
	if section > 0 {
		cmd = exec.Command("man", fmt.Sprintf("%d", section), command)
	} else {
		cmd = exec.Command("man", command)
	}
	cmd.Env = append(os.Environ(), "MANPAGER=cat", "MANWIDTH=80")
	out, err := cmd.Output()
	if err != nil {
		// exec.Error / *ExitError — surface a clean message.
		if ee, ok := err.(*exec.ExitError); ok {
			return "", fmt.Errorf("man %s: %s", command, strings.TrimSpace(string(ee.Stderr)))
		}
		return "", fmt.Errorf("man %s: %v", command, err)
	}
	return string(out), nil
}
