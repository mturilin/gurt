// What: Bat-style auto-pager for gurt's answer output.
// Why: Long answers (sed, awk, ffmpeg full reference) overflow the
//      terminal. Bat-style pagering (`less -R -F -X`) is quiet for
//      short output (-F exits immediately if content fits one screen)
//      and helpful for long output. Users expect this from modern
//      Unix CLIs.
// Design notes: Pager command resolution chain: GURT_PAGER env →
//      config `[default].pager` → PAGER env → built-in default
//      `less -R -F -X`. Skipped entirely when stdout isn't a TTY, when
//      the user passes --no-pager, or when GURT_NO_PAGER is set.
//      GURT_FORCE_PAGER lets tests exercise the paged path through a pipe.
// Gotchas: We exec the pager via `sh -c <spec>` so users can put flags
//      and pipes in their pager spec naturally ("less -R -F -X").

package main

import (
	"os"
	"os/exec"
	"strings"
)

const defaultPager = "less -R -F -X"

// emitAnswer is the single output path for `ask`/`man`: render the
// markdown, then either print to stdout directly or pipe through the
// configured pager based on TTY/env/flag.
//
// configuredPager is the user's [default].pager value (may be empty).
// noPager forces the direct-print path.
func emitAnswer(md, configuredPager string, noPager bool) {
	rendered := renderAnswer(md)

	if !shouldPage(noPager) {
		os.Stdout.WriteString(rendered)
		return
	}

	spec := resolvePagerCmd(configuredPager)
	if spec == "" {
		os.Stdout.WriteString(rendered)
		return
	}

	cmd := exec.Command("sh", "-c", spec)
	cmd.Stdin = strings.NewReader(rendered)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		// Pager failed (e.g. spec invalid) — fall back to direct print
		// so the user still sees their answer.
		os.Stdout.WriteString(rendered)
	}
}

func shouldPage(noPagerFlag bool) bool {
	if noPagerFlag || os.Getenv("GURT_NO_PAGER") != "" {
		return false
	}
	if os.Getenv("GURT_FORCE_PAGER") != "" {
		return true
	}
	return isStdoutTTY()
}

// resolvePagerCmd returns the pager command spec to run, honoring the
// precedence: GURT_PAGER → config → PAGER → built-in default.
func resolvePagerCmd(fromConfig string) string {
	if v := os.Getenv("GURT_PAGER"); v != "" {
		return v
	}
	if fromConfig != "" {
		return fromConfig
	}
	if v := os.Getenv("PAGER"); v != "" {
		return v
	}
	return defaultPager
}
