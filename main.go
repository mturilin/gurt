// What: gurt — LLM-powered extension of the unix `man` command (v0).
// Why: First milestone is to prove the build, args, and subprocess plumbing
//      end-to-end before adding any LLM or TUI code. So v0 is a thin
//      passthrough: `gurt foo` runs `man foo`.
// Design notes: Stdlib only. No CLI parsing library yet — `os.Args` is
//      enough until a second subcommand exists. Stdio is wired straight
//      through so `man`'s pager (less) keeps working interactively.
// Gotchas: Requires `man` and a manpage for the requested command to be
//      installed on PATH. Exits with `man`'s exit status when possible.

package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: gurt <command>")
		os.Exit(2)
	}

	cmd := exec.Command("man", os.Args[1])
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) {
			os.Exit(exitErr.ExitCode())
		}
		fmt.Fprintf(os.Stderr, "gurt: %v\n", err)
		os.Exit(1)
	}
}
