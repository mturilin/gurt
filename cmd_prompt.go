// What: The prompt command — `gurt [flags] [text...]` (or the explicit
//       `gurt prompt ...`): send one prompt to the configured model and
//       print the reply.
// Why: This is gurt: text in, reply out, from any provider, usable both
//      at a terminal and from scripts (a commit-message hook, a shell
//      pipeline).
// Design notes: The prompt is the arguments joined by spaces, then, when
//      stdin is not a terminal, everything read from stdin, separated by
//      a blank line. So `git diff | gurt "Summarize:"` and `gurt < file`
//      both work. No built-in system prompt and no tools: the model sees
//      only what the caller sends (`-s` adds a system prompt). At a
//      terminal the reply is rendered as markdown and paged when long;
//      piped or redirected it is the plain text (render.go, pager.go).
// Gotchas: Exit status is 1 on any failure, including an empty reply and
//      a reply cut off at the token limit (the partial text is still
//      printed, and a note goes to stderr): a caller must not take half a
//      commit message for a whole one. Stdin is read whenever it is not a
//      terminal, so a caller with a stdin pipe that never closes waits
//      forever; give it </dev/null. -timeout covers the API call only.

package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/mturilin/gurt/internal/llm"
)

func cmdPrompt(args []string) {
	fs := flag.NewFlagSet("prompt", flag.ExitOnError)
	system := fs.String("s", "", "System prompt")
	providerFlag := fs.String("provider", "", "Override provider (anthropic, openai, gemini, groq, ...)")
	modelFlag := fs.String("model", "", "Override model")
	cfgPath := fs.String("config", "", "Alternate config path")
	maxTokens := fs.Int("max-tokens", answerMaxTokens, "Output token limit")
	timeout := fs.Duration("timeout", 2*time.Minute, "Limit for the API call (0 = none)")
	verbose := fs.Bool("v", false, "Verbose logging to stderr")
	noPager := fs.Bool("no-pager", false, "Do not page long replies at a terminal")
	fs.Usage = func() {
		fmt.Fprintln(os.Stderr, "usage: gurt [flags] [text...]   (stdin, when piped, is appended)")
		fs.PrintDefaults()
	}
	if err := fs.Parse(args); err != nil {
		os.Exit(2)
	}

	text, err := promptText(fs.Args(), os.Stdin)
	if err != nil {
		fatalf("gurt", "%v", err)
	}
	if strings.TrimSpace(text) == "" {
		fs.Usage()
		os.Exit(2)
	}

	cfg, cfgFile, err := loadConfig(*cfgPath)
	if err != nil {
		fatalf("gurt", "%v", err)
	}
	provName, modelName, err := resolve(cfg, *providerFlag, *modelFlag)
	if err != nil {
		fatalf("gurt", "%v", err)
	}
	if *verbose {
		fmt.Fprintf(os.Stderr, "gurt: provider=%s model=%s config=%s\n", provName, modelName, cfgFile)
	}
	provider, err := buildProvider(provName, cfg)
	if err != nil {
		fatalf("gurt", "%v", err)
	}

	ctx := context.Background()
	if *timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, *timeout)
		defer cancel()
	}
	resp, err := provider.Complete(ctx, llm.Request{
		Model:     modelName,
		System:    *system,
		MaxTokens: *maxTokens,
		Messages:  []llm.Message{{Role: llm.RoleUser, Text: text}},
	})
	if err != nil {
		fatalf("gurt", "%v", err)
	}
	out := strings.TrimRight(resp.Text, "\n")
	if out == "" && resp.StopReason == "max_tokens" {
		fatalf("gurt", "empty reply from %s: the token limit (%d) ran out first, likely on reasoning; raise -max-tokens", modelName, *maxTokens)
	}
	if out == "" {
		fatalf("gurt", "empty reply from %s (stop reason: %s)", modelName, resp.StopReason)
	}
	emitAnswer(out, cfg.Default.Pager, *noPager)
	if resp.StopReason == "max_tokens" {
		fatalf("gurt", "reply cut off at the token limit (%d); raise -max-tokens", *maxTokens)
	}
}

// promptText joins the argument words and, when stdin is not a terminal,
// appends stdin after a blank line.
func promptText(args []string, stdin *os.File) (string, error) {
	text := strings.Join(args, " ")
	info, err := stdin.Stat()
	if err != nil || info.Mode()&os.ModeCharDevice != 0 {
		return text, nil
	}
	b, err := io.ReadAll(stdin)
	if err != nil {
		return "", fmt.Errorf("read stdin: %w", err)
	}
	in := string(b)
	switch {
	case strings.TrimSpace(in) == "":
		return text, nil
	case text == "":
		return in, nil
	}
	return text + "\n\n" + in, nil
}
