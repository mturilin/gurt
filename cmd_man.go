// What: `gurt man <command> [<question...>]` — man-anchored Q&A about a
//       specific command. With a question, runs the LLM with the man
//       page in context. Without a question, falls back to the
//       interactive (currently passthrough) view.
// Why: When the user already knows the tool, anchoring to its man page
//      gives the LLM ground truth for flag names and syntax — fewer
//      hallucinations than the general `ask` form. The optional question
//      keeps `gurt man <cmd>` ergonomic as a synonym for `gurt <cmd>`.
// Design notes: Shares tool definitions and the tool-use loop with
//      cmd_ask via gurtTools / runToolUse / runToolLoop. Uses the
//      "command" resolution mode for cheap-and-fast model preference.
// Gotchas: If `man <cmd>` returns nonzero (no manpage), we bail before
//      calling the LLM — saves a round trip and avoids a confusing
//      "the man page is empty" answer.

package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/mturilin/gurt/internal/llm"
)

const manSystemPromptTmpl = `You are gurt, a unix command assistant. The user is asking a question about ` + "`%s`" + `. The man page for ` + "`%s`" + ` is included below for ground truth — cite flags and syntax from it accurately.

You also have the load_man_page tool to consult related commands when relevant (e.g. asking about find may want xargs; asking about tar may want gzip). Use it sparingly.

Respond in EXACTLY this format:

<primary command>

<explanation>

Variants:
  <variant>  # <when to use>
  <variant>  # <when to use>

Rules per section:

1. PRIMARY COMMAND (first line):
   - The single best command. No markdown, no code fences, no leading "$". Copy-pasteable as-is.
   - Use clear placeholders like ` + "`pattern`" + ` or ` + "`file.txt`" + ` when the user must substitute something.

2. EXPLANATION (after a blank line):
   - 2-5 sentences. Concrete: what the command does, what each flag means, important caveats. No preambles, no trailing meta-notes.

3. VARIANTS (after a blank line, only when meaningfully different alternatives exist):
   - Heading "Variants:" on its own line.
   - 2-4 indented entries, each: two spaces + command + two spaces + "#" + one space + short tag of when to use it.
   - Omit the entire Variants block when no useful adjacent case exists.

If the question cannot be answered from the man page, output "# cannot determine command from the man page" on the first line and explain why in one sentence. No variants.

OUTPUT FORMATTING: Use plain text only — no markdown bold (**), no italic (*), no tables, no list bullets (-, *, •). The terminal renderer adds colors and bullets to your output; markdown bleeds through as literal characters and looks bad.

Man page for ` + "`%s`" + `:

` + "```" + `
%s
` + "```"

func cmdMan(args []string) {
	fs := flag.NewFlagSet("man", flag.ExitOnError)
	providerFlag := fs.String("provider", "", "Override provider (anthropic, openai, ...)")
	modelFlag := fs.String("model", "", "Override model")
	cfgPath := fs.String("config", "", "Alternate config path")
	verbose := fs.Bool("v", false, "Verbose logging to stderr")
	fs.Usage = func() {
		fmt.Fprintln(os.Stderr, "usage: gurt man [flags] <command> [<question...>]")
		fs.PrintDefaults()
	}
	if err := fs.Parse(args); err != nil {
		os.Exit(2)
	}
	rest := fs.Args()
	if len(rest) == 0 {
		fs.Usage()
		os.Exit(2)
	}
	command := rest[0]

	// No question → fall back to the interactive view (passthrough today).
	if len(rest) < 2 {
		cmdInteractiveFallback(command, nil)
		return
	}
	question := strings.Join(rest[1:], " ")

	cfg, cfgFile, err := loadConfig(*cfgPath)
	if err != nil {
		fatalf("gurt man", "%v", err)
	}
	provName, modelName, err := resolve(cfg, *providerFlag, *modelFlag, "command")
	if err != nil {
		fatalf("gurt man", "%v", err)
	}
	if *verbose {
		fmt.Fprintf(os.Stderr, "gurt: provider=%s model=%s config=%s\n", provName, modelName, cfgFile)
	}

	manText, err := fetchManSectioned(command, 0)
	if err != nil {
		fatalf("gurt man", "%v", err)
	}

	provider, err := buildProvider(provName, cfg)
	if err != nil {
		fatalf("gurt man", "%v", err)
	}

	sysPrompt := fmt.Sprintf(manSystemPromptTmpl, command, command, command, manText)
	out, err := runToolLoop(context.Background(), provider, llm.Request{
		Model:       modelName,
		System:      sysPrompt,
		MaxTokens:   1024,
		Temperature: 0.2,
		Tools:       gurtTools(),
		Messages: []llm.Message{
			{Role: llm.RoleUser, Text: question},
		},
	})
	if err != nil {
		fatalf("gurt man", "%v", err)
	}
	os.Stdout.WriteString(renderAnswer(out))
}
