// What: Terminal renderer for gurt's structured answer output. Applies
//       ANSI colors and bullet conversion when stdout is a TTY; falls
//       back to plain text in pipes.
// Why: The raw LLM output is correct but visually flat ("Variants:"
//      followed by indented lines reads as a wall of text). Colored
//      commands, dim comments, and bullet markers give the eye obvious
//      anchors when scanning a response.
// Design notes: Targeted parser, not a markdown renderer. Recognizes
//      two structural cues — a "command-shaped" first line, and a
//      literal "Variants:" heading — and styles them. Everything else
//      passes through untouched. Column-aligns variant comments using
//      the longest command's display width.
// Gotchas: Heuristic for "is line 0 a primary command?" is intentionally
//      conservative (short, no trailing period, not the cannot-determine
//      marker) — a false positive would color prose, which looks weird.
//      Variant regex requires exactly the "  # " separator the prompt
//      asks for; non-matching lines just don't get the bullet treatment.

package main

import (
	"fmt"
	"os"
	"regexp"
	"strings"
)

const (
	ansiReset = "\033[0m"
	ansiBold  = "\033[1m"
	ansiDim   = "\033[2m"
	ansiCyan  = "\033[36m"
)

// variantRe matches "  <command>  # <comment>" — leading whitespace,
// then the command, then exactly "  # ", then the comment.
var variantRe = regexp.MustCompile(`^(\s+)(.+?)  # (.+)$`)

// useColor reports whether we should emit ANSI codes for stdout.
// Honors the conventional NO_COLOR env var (any non-empty value
// disables) and a GURT_FORCE_COLOR override for testing through pipes.
func useColor() bool {
	// NO_COLOR (https://no-color.org) is a universal user opt-out and
	// must beat any internal force flag.
	if os.Getenv("NO_COLOR") != "" {
		return false
	}
	if os.Getenv("GURT_FORCE_COLOR") != "" {
		return true
	}
	info, err := os.Stdout.Stat()
	if err != nil {
		return false
	}
	return (info.Mode() & os.ModeCharDevice) != 0
}

// renderAnswer styles an LLM answer for terminal display. When stdout
// is not a TTY (piped/redirected), returns trimmed plain text so
// downstream tools see clean output.
func renderAnswer(text string) string {
	trimmed := strings.TrimSpace(text)
	if !useColor() {
		return trimmed + "\n"
	}

	lines := strings.Split(trimmed, "\n")

	primaryIdx := detectPrimaryCommand(lines)
	variantsIdx, variants, variantsEnd := parseVariants(lines)

	maxCmdLen := 0
	for _, v := range variants {
		if l := len(v.cmd); l > maxCmdLen {
			maxCmdLen = l
		}
	}

	var out strings.Builder
	for i, l := range lines {
		switch {
		case i == primaryIdx:
			fmt.Fprintf(&out, "%s%s%s%s\n", ansiBold, ansiCyan, l, ansiReset)
		case variantsIdx >= 0 && i == variantsIdx:
			fmt.Fprintf(&out, "%sVariants:%s\n", ansiBold, ansiReset)
		case variantsIdx >= 0 && i > variantsIdx && i <= variantsEnd:
			v := variants[i-variantsIdx-1]
			padding := strings.Repeat(" ", maxCmdLen-len(v.cmd))
			fmt.Fprintf(&out, "  %s▸%s %s%s%s%s  %s# %s%s\n",
				ansiDim, ansiReset,
				ansiCyan, v.cmd, ansiReset,
				padding,
				ansiDim, v.comment, ansiReset,
			)
		default:
			out.WriteString(l)
			out.WriteByte('\n')
		}
	}
	return out.String()
}

// detectPrimaryCommand returns 0 when line 0 looks like a copy-pasteable
// command, else -1. Conservative heuristic — false positives turn prose
// cyan, which looks bad.
func detectPrimaryCommand(lines []string) int {
	if len(lines) < 2 {
		return -1
	}
	line0 := lines[0]
	if line0 == "" || len(line0) > 120 {
		return -1
	}
	if strings.HasPrefix(line0, "# cannot") {
		return -1
	}
	if strings.HasSuffix(strings.TrimSpace(line0), ".") {
		return -1
	}
	if strings.TrimSpace(lines[1]) != "" {
		return -1
	}
	return 0
}

type variantEntry struct {
	cmd     string
	comment string
}

// parseVariants finds the "Variants:" header and parses subsequent
// indented "<cmd>  # <comment>" lines. Returns the header index, the
// parsed entries, and the index of the last variant line (inclusive).
// Returns (-1, nil, -1) when no variants block is present.
func parseVariants(lines []string) (int, []variantEntry, int) {
	headerIdx := -1
	for i, l := range lines {
		if strings.TrimSpace(l) == "Variants:" {
			headerIdx = i
			break
		}
	}
	if headerIdx < 0 {
		return -1, nil, -1
	}

	var entries []variantEntry
	endIdx := headerIdx
	for i := headerIdx + 1; i < len(lines); i++ {
		m := variantRe.FindStringSubmatch(lines[i])
		if m == nil {
			break
		}
		entries = append(entries, variantEntry{cmd: m[2], comment: m[3]})
		endIdx = i
	}
	return headerIdx, entries, endIdx
}
