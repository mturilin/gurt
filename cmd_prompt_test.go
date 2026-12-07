// What: Tests for how `gurt prompt` assembles its prompt from arguments
//       and stdin.
// Why: Scripts depend on the exact joining rule (args, blank line, stdin).
// Design notes: os.Pipe stands in for piped stdin; a pipe is not a
//      character device, so promptText reads it.

package main

import (
	"os"
	"testing"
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
