// What: Tests for `gurt prompt` flag parsing and prompt assembly from
//       arguments and stdin.
// Why: Scripts depend on the exact joining rule (args, blank line, stdin)
//      and on GNU-style flag parsing.
// Design notes: os.Pipe stands in for piped stdin; a pipe is not a
//      character device, so promptText reads it.

package main

import (
	"bytes"
	"errors"
	"io"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/spf13/pflag"
)

func pipeWith(t *testing.T, s string) *os.File {
	t.Helper()
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	w.WriteString(s)
	w.Close()
	t.Cleanup(func() { r.Close() })
	return r
}

func TestPromptText(t *testing.T) {
	cases := []struct {
		name  string
		args  []string
		stdin string
		want  string
	}{
		{"args only", []string{"hello", "there"}, "", "hello there"},
		{"stdin only", nil, "diff\n", "diff\n"},
		{"both", []string{"Summarize:"}, "diff\n", "Summarize:\n\ndiff\n"},
		{"blank stdin ignored", []string{"hi"}, "  \n", "hi"},
	}
	for _, c := range cases {
		got, err := promptText(c.args, pipeWith(t, c.stdin))
		if err != nil {
			t.Fatal(err)
		}
		if got != c.want {
			t.Errorf("%s: got %q, want %q", c.name, got, c.want)
		}
	}
}

func TestParsePromptFlagsLong(t *testing.T) {
	f, pos, _, err := parsePromptFlags([]string{
		"--system", "be brief",
		"--provider", "groq",
		"--model", "llama",
		"--config", "/tmp/gurt.toml",
		"--max-tokens", "1024",
		"--timeout", "30s",
		"--no-pager",
		"--verbose",
		"--no-secrets",
		"hello", "world",
	}, io.Discard)
	if err != nil {
		t.Fatalf("parsePromptFlags: %v", err)
	}
	if f.system != "be brief" || f.provider != "groq" || f.model != "llama" ||
		f.config != "/tmp/gurt.toml" || f.maxTokens != 1024 || f.timeout != 30*time.Second ||
		!f.noPager || !f.verbose || !f.noSecrets || f.redact {
		t.Errorf("unexpected flags: %+v", f)
	}
	if strings.Join(pos, " ") != "hello world" {
		t.Errorf("unexpected positional args: %v", pos)
	}
}

func TestParsePromptFlagsShortGrouped(t *testing.T) {
	f, pos, _, err := parsePromptFlags([]string{
		"-vs", "sys",
		"-p", "gemini",
		"-m", "flash",
		"-c", "alt.toml",
		"-t", "45s",
		"--redact",
		"explain",
	}, io.Discard)
	if err != nil {
		t.Fatalf("parsePromptFlags: %v", err)
	}
	if !f.verbose || f.system != "sys" || f.provider != "gemini" || f.model != "flash" ||
		f.config != "alt.toml" || f.timeout != 45*time.Second || !f.redact {
		t.Errorf("unexpected flags: %+v", f)
	}
	if strings.Join(pos, " ") != "explain" {
		t.Errorf("unexpected positional args: %v", pos)
	}
}

func TestParsePromptFlagsMutuallyExclusiveSecrets(t *testing.T) {
	_, _, _, err := parsePromptFlags([]string{"--no-secrets", "--redact", "hi"}, io.Discard)
	if err == nil {
		t.Fatalf("expected error when both --no-secrets and --redact are set")
	}
}

func TestParsePromptFlagsRejectsSingleDashLong(t *testing.T) {
	if _, _, _, err := parsePromptFlags([]string{"-no-pager", "hi"}, io.Discard); err == nil {
		t.Fatalf("expected error for single-dash long flag -no-pager")
	}
	if _, _, _, err := parsePromptFlags([]string{"-timeout", "10s", "hi"}, io.Discard); err == nil {
		t.Fatalf("expected error for single-dash long flag -timeout")
	}
}

func TestParsePromptFlagsNotInterspersed(t *testing.T) {
	f, pos, _, err := parsePromptFlags([]string{"what", "does", "-v", "mean"}, io.Discard)
	if err != nil {
		t.Fatalf("parsePromptFlags: %v", err)
	}
	if f.verbose {
		t.Errorf("expected -v after prompt text not to set verbose")
	}
	if strings.Join(pos, " ") != "what does -v mean" {
		t.Errorf("unexpected positional args: %v", pos)
	}
}

func TestParsePromptFlagsHelpUsesDoubleDash(t *testing.T) {
	var buf bytes.Buffer
	_, _, _, err := parsePromptFlags([]string{"-h"}, &buf)
	if !errors.Is(err, pflag.ErrHelp) {
		t.Fatalf("expected ErrHelp, got %v", err)
	}
	out := buf.String()
	for _, want := range []string{"--system", "--provider", "--model", "--config", "--max-tokens", "--timeout", "--no-pager", "--verbose", "--no-secrets", "--redact"} {
		if !strings.Contains(out, want) {
			t.Errorf("help output missing %q:\n%s", want, out)
		}
	}
}
