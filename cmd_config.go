// What: `gurt config <subcommand>` — config management.
// Why: Users need to know where the config file lives. v1 ships only
//      `gurt config path`; get/set/list are deferred until there's
//      demand.
// Design notes: Subcommand dispatch is a flat switch — when the surface
//      grows past 3-4 sub-subcommands, lift to a proper parser.
// Gotchas: `gurt config path` prints the *expected* path even when the
//      file does not exist yet. That's intentional: the user usually
//      wants the path so they can create the file.

package main

import (
	"fmt"
	"os"

	"github.com/mturilin/gurt/internal/config"
)

func cmdConfig(args []string) {
	if len(args) == 0 {
		fmt.Fprintln(os.Stderr, "usage: gurt config path")
		os.Exit(2)
	}
	switch args[0] {
	case "path":
		path, err := config.Locate()
		if err != nil {
			fmt.Fprintf(os.Stderr, "gurt config: %v\n", err)
			os.Exit(1)
		}
		fmt.Println(path)
	default:
		fmt.Fprintf(os.Stderr, "gurt config: unknown subcommand %q (try `path`)\n", args[0])
		os.Exit(2)
	}
}
