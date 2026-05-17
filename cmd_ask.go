// What: `gurt ask <question...>` — general unix/command question. No
//       single command is anchored; the LLM picks the right tool from
//       general knowledge and may call load_man_page to ground its
//       answer in actual flag syntax.
// Why: Most-used everyday form: "how do I do X?" without knowing the
//      tool yet. Companion to `gurt man <cmd> <q>` which is for
//      already-known tools.
// Design notes: Output is markdown; the renderer (glamour) handles
//      themed/syntax-highlighted display and auto-paging. Knowledge
//      fallback in the prompt lets the LLM produce a clean prose answer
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

const askSystemPrompt = "You are gurt, a unix command assistant. The user has a general question. You have the load_man_page tool to look up man pages for any command — use it to verify flag names and syntax when you're unsure.\n\n" +
	"Respond in **markdown**. The terminal renderer (glamour) will handle styling, syntax highlighting, and word-wrapping.\n\n" +
	"Two response modes — choose based on what the question is actually asking:\n\n" +
	"### A. COMMAND-ANSWER\n" +
	"When the question has a clear \"what command should I run\" answer. Format:\n\n" +
	"    ```bash\n" +
	"    <primary command>\n" +
	"    ```\n\n" +
	"    <2-5 sentence explanation: what it does, what each flag means, important caveats>\n\n" +
	"    ## Variants\n\n" +
	"    - `<variant command>` — <short tag of when to use it>\n" +
	"    - `<variant command>` — <short tag of when to use it>\n\n" +
	"Rules:\n" +
	"- Primary command goes in a ```bash code fence. Copy-pasteable as-is. Use clear placeholders like `pattern` or `file.txt` when the user must substitute.\n" +
	"- Explanation is 2-5 sentences. Be concrete. Use `inline backticks` for flag and path references.\n" +
	"- Variants section starts with the `## Variants` heading and 2-4 markdown list items. Each item: command in backticks, em dash separator, short \"when to use\" tag.\n" +
	"- Omit the entire Variants section when no useful adjacent case exists.\n\n" +
	"### B. KNOWLEDGE-ANSWER\n" +
	"When the question is conceptual (e.g. \"what is SIGKILL\", \"difference between TCP and UDP\"). Respond with clean markdown — short paragraphs, ## headings if helpful, `inline code` for technical terms. No primary-command code block, no Variants section.\n\n" +
	"Do not include any preamble. Do not echo the labels \"COMMAND-ANSWER\" or \"KNOWLEDGE-ANSWER\" — those are internal mode names.\n\n" +
	"Use markdown naturally: code blocks for commands, backticks for inline code/flags, `##` for section headings, `**bold**` and `*italic*` sparingly. Avoid heavy structures like markdown tables unless they really help.\n"

func cmdAsk(args []string) {
	fs := flag.NewFlagSet("ask", flag.ExitOnError)
	providerFlag := fs.String("provider", "", "Override provider (anthropic, openai, ...)")
	modelFlag := fs.String("model", "", "Override model")
	cfgPath := fs.String("config", "", "Alternate config path")
	verbose := fs.Bool("v", false, "Verbose logging to stderr")
	noPager := fs.Bool("no-pager", false, "Disable pager even on TTY")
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
	emitAnswer(out, cfg.Default.Pager, *noPager)
}
