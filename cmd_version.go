// What: `gurt version` — prints the binary version.
// Why: Standard CLI affordance; useful for bug reports and for users
//      checking what's installed.
// Design notes: Release binaries get the version stamped into `version`
//      by GoReleaser (-X main.version). Other builds fall back to
//      runtime/debug.ReadBuildInfo, which carries the module version for
//      `go install github.com/mturilin/gurt@vX.Y.Z`. When neither is
//      known (e.g. `go run`), prints "(devel)".
// Gotchas: ReadBuildInfo's Main.Version is "(devel)" for non-tagged
//      local builds — handle that as a normal case rather than an error.

package main

import (
	"fmt"
	"runtime/debug"
)

// version is set at link time by release builds (.goreleaser.yaml).
var version = ""

func cmdVersion(_ []string) {
	if version != "" {
		fmt.Printf("gurt %s\n", version)
		return
	}
	info, ok := debug.ReadBuildInfo()
	if !ok || info.Main.Version == "" || info.Main.Version == "(devel)" {
		fmt.Println("gurt (devel)")
		return
	}
	fmt.Printf("gurt %s\n", info.Main.Version)
}
