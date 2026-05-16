// What: gurt entry point — parses argv[1] as a subcommand and dispatches.
// Why: Centralizes routing so each subcommand handler is a small,
//      isolated function in its own file. Avoids a CLI framework
//      dependency until subcommands grow enough to justify cobra.
// Design notes: Stdlib only. Unknown first-arg is treated as a command
//      name and falls through to the interactive-mode handler (currently
//      a man passthrough until M4 lands the split-pane TUI).
// Gotchas: Global flags (--provider, --model, ...) are NOT parsed here;
//      each subcommand parses its own flag set when it needs them. This
//      will be revisited if/when we adopt cobra.

package main

import (
	"fmt"
	"os"
)

const usage = `usage: gurt <command>           interactive mode (M4: split-pane TUI; currently: man passthrough)
       gurt ask <question...>   general question — command + explanation + variants, knowledge fallback for non-command questions
       gurt man <cmd> [<q...>]  man-anchored Q&A (with question) or interactive view (without)
       gurt do <request...>     command suggestion + confirm exec (M3)
       gurt config path         print config file path
       gurt version             print version
       gurt help                this help`

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, usage)
		os.Exit(2)
	}
	sub := os.Args[1]
	rest := os.Args[2:]

	switch sub {
	case "version", "--version", "-V":
		cmdVersion(rest)
	case "config":
		cmdConfig(rest)
	case "help", "--help", "-h":
		fmt.Println(usage)
	case "ask":
		cmdAsk(rest)
	case "man":
		cmdMan(rest)
	case "do":
		fmt.Fprintln(os.Stderr, "gurt: `do` not yet implemented (coming in M3)")
		os.Exit(1)
	default:
		// Interactive mode for `gurt <command>`. Until M4 lands the
		// split-pane TUI, this is a thin passthrough to `man`.
		cmdInteractiveFallback(sub, rest)
	}
}
