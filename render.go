// What: Terminal renderer for gurt's LLM answers. Wraps glamour so the
//       LLM can speak markdown naturally and we get themed, width-aware,
//       syntax-highlighted output for free.
// Why: A hand-rolled ANSI parser doesn't scale: no shell syntax
//       highlighting, no adaptive theming, no width awareness, brittle
//       structure detection. glamour is the de facto Go solution — used
//       by glow, gh, mods, lazygit.
// Design notes: Uses the bundled tokyo_night style — vibrant syntax
//       highlighting for fenced code blocks (otherwise glamour's "auto"
//       picks a more muted theme where the primary command renders as
//       plain indented text). Word wrap is set to terminal width
//       (capped at 120). In pipes / NO_COLOR mode we emit raw markdown,
//       clean for further tools.
// Gotchas: glamour requires a TermRenderer instance per render call (or
//       at least per width change); we construct one each time. Cheap.
//       If construction fails (shouldn't), we fall back to raw markdown.

package main

import (
	"os"
	"strings"

	"github.com/charmbracelet/glamour"
	"golang.org/x/term"
)

const maxRenderWidth = 120

// renderAnswer styles markdown for terminal display. In pipes /
// NO_COLOR mode it returns the raw markdown unchanged (trailing newline
// normalized).
func renderAnswer(md string) string {
	trimmed := strings.TrimSpace(md)
	if !useColor() {
		return trimmed + "\n"
	}

	r, err := glamour.NewTermRenderer(
		glamour.WithStandardStyle("tokyo_night"),
		glamour.WithWordWrap(renderWidth()),
	)
	if err != nil {
		return trimmed + "\n"
	}
	out, err := r.Render(trimmed)
	if err != nil {
		return trimmed + "\n"
	}
	return out
}

// renderWidth returns the column count to wrap at, capped at
// maxRenderWidth so very wide terminals don't get sprawling paragraphs.
func renderWidth() int {
	w, _, err := term.GetSize(int(os.Stdout.Fd()))
	if err != nil || w <= 0 {
		return 100
	}
	if w > maxRenderWidth {
		return maxRenderWidth
	}
	return w
}

// useColor reports whether we should emit ANSI codes for stdout.
// Honors NO_COLOR (https://no-color.org — user override beats anything
// else) and GURT_FORCE_COLOR (testing override).
func useColor() bool {
	if os.Getenv("NO_COLOR") != "" {
		return false
	}
	if os.Getenv("GURT_FORCE_COLOR") != "" {
		return true
	}
	return isStdoutTTY()
}

// isStdoutTTY reports whether stdout is a terminal (not a pipe/file).
func isStdoutTTY() bool {
	info, err := os.Stdout.Stat()
	if err != nil {
		return false
	}
	return (info.Mode() & os.ModeCharDevice) != 0
}
