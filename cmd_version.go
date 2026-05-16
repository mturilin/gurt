// What: `gurt version` — prints the binary version.
// Why: Standard CLI affordance; useful for bug reports and for users
//      checking what's installed.
// Design notes: Reads VCS info via runtime/debug.ReadBuildInfo. When
//      built without VCS metadata (e.g. `go run`), prints "(devel)".
// Gotchas: ReadBuildInfo's Main.Version is "(devel)" for non-tagged
//      local builds — handle that as a normal case rather than an error.

package main

import (
	"fmt"
	"runtime/debug"
)

func cmdVersion(_ []string) {
	info, ok := debug.ReadBuildInfo()
	if !ok || info.Main.Version == "" || info.Main.Version == "(devel)" {
		fmt.Println("gurt (devel)")
		return
	}
	fmt.Printf("gurt %s\n", info.Main.Version)
}
