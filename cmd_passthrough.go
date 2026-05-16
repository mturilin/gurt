// What: Temporary `gurt <command>` handler — shells out to `man <command>`.
// Why: Keeps `gurt ls` and `gurt man ls` (no question) working as a
//      useful man passthrough until M4 replaces this with the split-pane
//      TUI (man + chat).
// Design notes: Stdio is wired straight through so `man`'s pager (less)
//      keeps working interactively. Extra positional args are forwarded
//      to `man`, which mostly does the right thing (e.g. `man 2 open`).
// Gotchas: This file will be deleted in M4 when interactive mode lands.

package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
)

// cmdInteractiveFallback runs the temporary v0 stand-in for interactive
// mode. Invoked from main's default branch (`gurt <command>`) and from
// `gurt man <cmd>` when no question is supplied.
func cmdInteractiveFallback(name string, extra []string) {
	args := append([]string{name}, extra...)
	cmd := exec.Command("man", args...)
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
