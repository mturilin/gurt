// What: `gurt ask <question...>` — general unix/command question. No
//       single command is anchored; the LLM picks the right tool from
//       general knowledge and may call load_man_page to ground its
//       answer in actual flag syntax.
// Why: Most-used everyday form: "how do I do X?" without knowing the
//      tool yet. Companion to `gurt man <cmd> <q>` which is for
//      already-known tools.
// Design notes: Same output format as `man` (command + explanation +
//      variants) for questions with a primary-command answer. Knowledge
//      fallback in the prompt lets the LLM produce a short paragraph
//      when there's no single command answer (e.g. "what is SIGKILL").
//      Uses the "command" resolution mode (cheap-and-fast model).
// Gotchas: The model can run away calling the man tool for many related
//      commands; the loop cap in runToolLoop guards against this.

package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/mturilin/gurt/internal/llm"
)

const askSystemPrompt = `You are gurt, a unix command assistant. The user has a general question. You have the load_man_page tool to look up man pages for any command — use it to verify flag names and syntax when you're unsure.

Two response modes:

A. COMMAND-ANSWER (default): when the question has a clear "what command should I run" answer.
   Respond in EXACTLY this format:

   <primary command>

   <explanation>

   Variants:
     <variant>  # <when to use>
     <variant>  # <when to use>

   Rules:
   - PRIMARY COMMAND on the first line. No markdown, no code fences, no leading "$". Copy-pasteable as-is. Use clear placeholders like ` + "`pattern`" + ` or ` + "`file.txt`" + ` when the user must substitute something.
   - EXPLANATION after a blank line: 2-5 sentences. Concrete: what the command does, what each flag means, important caveats. No preambles, no trailing meta-notes.
   - VARIANTS after a blank line, only when meaningfully different alternatives exist: heading "Variants:" then 2-4 indented entries (two spaces + command + two spaces + "#" + one space + short tag of when to use it). Omit the entire Variants block when no useful adjacent case exists.

B. KNOWLEDGE-ANSWER: when the question is conceptual and has no single-command answer (e.g. "what is SIGKILL", "difference between TCP and UDP", "what does setuid mean").
   Respond with a clear 3-5 sentence explanation. No primary-command line, no variants block. Be concrete and accurate.

Choose A or B based on what the question is actually asking. Do not include any preamble. Do not include the labels "COMMAND-ANSWER" or "KNOWLEDGE-ANSWER" in your output — those are internal mode names, not part of the response.

OUTPUT FORMATTING: Use plain text only — no markdown bold (**), no italic (*), no tables, no list bullets (-, *, •). The terminal renderer adds colors and bullets to your output; markdown bleeds through as literal characters and looks bad.`

func cmdAsk(args []string) {
	fs := flag.NewFlagSet("ask", flag.ExitOnError)
	providerFlag := fs.String("provider", "", "Override provider (anthropic, openai, ...)")
	modelFlag := fs.String("model", "", "Override model")
	cfgPath := fs.String("config", "", "Alternate config path")
	verbose := fs.Bool("v", false, "Verbose logging to stderr")
	fs.Usage = func() {
		fmt.Fprintln(os.Stderr, "usage: gurt ask [flags] <question...>")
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
	question := strings.Join(rest, " ")

	cfg, cfgFile, err := loadConfig(*cfgPath)
	if err != nil {
		fatalf("gurt ask", "%v", err)
	}
	provName, modelName, err := resolve(cfg, *providerFlag, *modelFlag, "command")
	if err != nil {
		fatalf("gurt ask", "%v", err)
	}
	if *verbose {
		fmt.Fprintf(os.Stderr, "gurt: provider=%s model=%s config=%s\n", provName, modelName, cfgFile)
	}

	provider, err := buildProvider(provName, cfg)
	if err != nil {
		fatalf("gurt ask", "%v", err)
	}

	out, err := runToolLoop(context.Background(), provider, llm.Request{
		Model:       modelName,
		System:      askSystemPrompt,
		MaxTokens:   1024,
		Temperature: 0.2,
		Tools:       gurtTools(),
		Messages: []llm.Message{
			{Role: llm.RoleUser, Text: question},
		},
	})
	if err != nil {
		fatalf("gurt ask", "%v", err)
	}
	os.Stdout.WriteString(renderAnswer(out))
}
