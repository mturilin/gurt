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
//      only what the caller sends (`-s`/`--system` adds a system prompt).
//      At a terminal the reply is rendered as markdown and paged when
//      long; piped or redirected it is sanitized (control chars, ANSI
//      escapes, invisible Unicode stripped) and printed as plain text
//      (sanitize.go, render.go, pager.go). `--no-secrets` and `--redact`
//      scan the prompt with gitleaks before sending (secrets.go).
// Gotchas: Exit status is 1 on any failure, including an empty reply, a
//      reply cut off at the token limit (the partial text is still
//      printed, and a note goes to stderr), and a `--no-secrets` match:
//      a caller must not take half a commit message for a whole one.
//      Stdin is read whenever it is not a terminal, so a caller with a
//      stdin pipe that never closes waits forever; give it </dev/null.
//      `--timeout` covers the API call only. Flags must appear before the
//      prompt text (interspersed flags are disabled so prompt words like
//      `-r` are not parsed as gurt flags).

package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/mturilin/gurt/internal/llm"
	"github.com/spf13/pflag"
)

type promptFlags struct {
	system    string
	provider  string
	model     string
	config    string
	maxTokens int
	timeout   time.Duration
	noPager   bool
	verbose   bool
	noSecrets bool
	redact    bool
}

func newPromptFlagSet(f *promptFlags, out io.Writer) *pflag.FlagSet {
	fs := pflag.NewFlagSet("prompt", pflag.ContinueOnError)
	fs.SetOutput(out)
	fs.SetInterspersed(false)
	fs.SortFlags = false

	fs.StringVarP(&f.system, "system", "s", "", "System prompt")
	fs.StringVarP(&f.provider, "provider", "p", "", "Override provider (anthropic, openai, gemini, groq, ...)")
	fs.StringVarP(&f.model, "model", "m", "", "Override model")
	fs.StringVarP(&f.config, "config", "c", "", "Alternate config path")
	fs.IntVar(&f.maxTokens, "max-tokens", answerMaxTokens, "Output token limit")
	fs.DurationVarP(&f.timeout, "timeout", "t", 2*time.Minute, "Limit for the API call (0 = none)")
	fs.BoolVar(&f.noPager, "no-pager", false, "Do not page long replies at a terminal")
	fs.BoolVarP(&f.verbose, "verbose", "v", false, "Verbose logging to stderr")
	fs.BoolVar(&f.noSecrets, "no-secrets", false, "Scan prompt for secrets; refuse to send and exit 1 on any finding")
	fs.BoolVar(&f.redact, "redact", false, "Scan prompt for secrets and replace each finding with [REDACTED]")

	fs.Usage = func() {
		fmt.Fprintln(out, "usage: gurt [flags] [text...]   (stdin, when piped, is appended)")
		fs.PrintDefaults()
	}
	return fs
}

func parsePromptFlags(args []string, out io.Writer) (promptFlags, []string, *pflag.FlagSet, error) {
	var f promptFlags
	fs := newPromptFlagSet(&f, out)
	if err := fs.Parse(args); err != nil {
		return f, nil, fs, err
	}
	if f.noSecrets && f.redact {
		return f, nil, fs, errors.New("--no-secrets and --redact cannot be used together")
	}
	return f, fs.Args(), fs, nil
}

func cmdPrompt(args []string) {
	f, posArgs, fs, err := parsePromptFlags(args, os.Stderr)
	if err != nil {
		if errors.Is(err, pflag.ErrHelp) {
			os.Exit(0)
		}
		fmt.Fprintf(os.Stderr, "gurt: %v\n", err)
		os.Exit(2)
	}

	text, err := promptText(posArgs, os.Stdin)
	if err != nil {
		fatalf("gurt", "%v", err)
	}
	if strings.TrimSpace(text) == "" {
		fs.Usage()
		os.Exit(2)
	}

	if f.noSecrets {
		findings, err := scanSecrets(text)
		if err != nil {
			fatalf("gurt", "%v", err)
		}
		if len(findings) > 0 {
			fatalf("gurt", "secrets detected in prompt (%s); nothing sent", formatSecretFindings(findings))
		}
	} else if f.redact {
		redacted, findings, err := redactSecrets(text)
		if err != nil {
			fatalf("gurt", "%v", err)
		}
		text = redacted
		if f.verbose && len(findings) > 0 {
			fmt.Fprintf(os.Stderr, "gurt: redacted secrets: %s\n", formatSecretFindings(findings))
		}
	}

	cfg, cfgFile, err := loadConfig(f.config)
	if err != nil {
		fatalf("gurt", "%v", err)
	}
	provName, modelName, err := resolve(cfg, f.provider, f.model)
	if err != nil {
		fatalf("gurt", "%v", err)
	}
	if f.verbose {
		fmt.Fprintf(os.Stderr, "gurt: provider=%s model=%s config=%s\n", provName, modelName, cfgFile)
	}
	provider, err := buildProvider(provName, cfg)
	if err != nil {
		fatalf("gurt", "%v", err)
	}

	ctx := context.Background()
	if f.timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, f.timeout)
		defer cancel()
	}
	resp, err := provider.Complete(ctx, llm.Request{
		Model:     modelName,
		System:    f.system,
		MaxTokens: f.maxTokens,
		Messages:  []llm.Message{{Role: llm.RoleUser, Text: text}},
	})
	if err != nil {
		fatalf("gurt", "%v", err)
	}

	raw := resp.Text
	if !isStdoutTTY() {
		raw = sanitizeOutput(raw)
	}
	out := strings.TrimRight(raw, "\n")
	if out == "" && resp.StopReason == "max_tokens" {
		fatalf("gurt", "empty reply from %s: the token limit (%d) ran out first, likely on reasoning; raise --max-tokens", modelName, f.maxTokens)
	}
	if out == "" {
		fatalf("gurt", "empty reply from %s (stop reason: %s)", modelName, resp.StopReason)
	}
	emitAnswer(out, cfg.Default.Pager, f.noPager)
	if resp.StopReason == "max_tokens" {
		fatalf("gurt", "reply cut off at the token limit (%d); raise --max-tokens", f.maxTokens)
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
