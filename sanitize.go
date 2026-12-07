// What: Output sanitization for non-terminal (piped/redirected) replies.
// Why: A crafted or prompt-injected model reply can embed ANSI/OSC escape
//      sequences, carriage returns, or bidi/zero-width Unicode that act on
//      a terminal later (for example when `git log` prints a commit
//      message).
// Design notes: Runs in a single pass over the string after normalizing
//      CRLF to LF:
//      1. Strips 7-bit (ESC ...) and 8-bit (C1) terminal escape sequences
//         (CSI, OSC, DCS, SOS, PM, APC, and 2-byte/nF ESC sequences).
//      2. Strips C0/C1 control characters (unicode.Cc) except \t and \n.
//      3. Strips invisible Unicode format characters (unicode.Cf: bidi
//         overrides/isolates, zero-width spaces/joiners, BOM, tag chars).
// Gotchas: Only intended for plain piped output; terminal output is
//      rendered through glamour which emits its own ANSI styling.

package main

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// sanitizeOutput strips terminal escape sequences, control characters
// (except tab and newline), and invisible Unicode format characters.
func sanitizeOutput(s string) string {
	s = strings.ReplaceAll(s, "\r\n", "\n")

	var b strings.Builder
	b.Grow(len(s))

	for i := 0; i < len(s); {
		if s[i] == 0x1b {
			i = skipESCSequence(s, i)
			continue
		}

		r, size := utf8.DecodeRuneInString(s[i:])
		switch r {
		case 0x9b: // 8-bit CSI
			i = skipCSIBody(s, i+size)
			continue
		case 0x9d, 0x90, 0x98, 0x9e, 0x9f: // 8-bit OSC, DCS, SOS, PM, APC
			i = skipStringSequenceBody(s, i+size)
			continue
		}

		if r == '\t' || r == '\n' {
			b.WriteRune(r)
		} else if !unicode.Is(unicode.Cc, r) && !unicode.Is(unicode.Cf, r) {
			b.WriteRune(r)
		}
		i += size
	}

	return b.String()
}

// skipESCSequence advances past a 7-bit ESC sequence starting at s[i] == 0x1b.
func skipESCSequence(s string, i int) int {
	i++ // consume ESC
	if i >= len(s) {
		return i
	}
	switch s[i] {
	case '[': // CSI: ESC [
		return skipCSIBody(s, i+1)
	case ']', 'P', 'X', '^', '_': // OSC, DCS, SOS, PM, APC
		return skipStringSequenceBody(s, i+1)
	default:
		// nF / 2-byte ESC sequence: intermediate bytes 0x20-0x2F, final 0x30-0x7E.
		for i < len(s) && s[i] >= 0x20 && s[i] <= 0x2f {
			i++
		}
		if i < len(s) && s[i] >= 0x30 && s[i] <= 0x7e {
			i++
		}
		return i
	}
}

// skipCSIBody advances past CSI parameter/intermediate bytes and its final byte.
func skipCSIBody(s string, i int) int {
	for i < len(s) && s[i] >= 0x30 && s[i] <= 0x3f {
		i++
	}
	for i < len(s) && s[i] >= 0x20 && s[i] <= 0x2f {
		i++
	}
	if i < len(s) && s[i] >= 0x40 && s[i] <= 0x7e {
		i++
	}
	return i
}

// skipStringSequenceBody advances past an OSC/DCS/SOS/PM/APC payload until
// BEL (0x07), 7-bit ST (ESC \), 8-bit ST (U+009C), or end of string.
func skipStringSequenceBody(s string, i int) int {
	for i < len(s) {
		if s[i] == 0x07 {
			return i + 1
		}
		if s[i] == 0x1b {
			if i+1 < len(s) && s[i+1] == '\\' {
				return i + 2
			}
			// Another ESC starts a new sequence; stop before it so it is parsed too.
			return i
		}
		r, size := utf8.DecodeRuneInString(s[i:])
		if r == 0x9c { // 8-bit ST
			return i + size
		}
		i += size
	}
	return i
}
