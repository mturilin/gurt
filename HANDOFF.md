# Handoff

## Goal

Build `gurt`: an LLM-powered extension of the unix `man` command, with two
modes — interactive (man-page + chat) and command-suggestion (natural
language → shell command, with confirmation before execution).

## Current State

**M1 complete (2026-05-16)** — foundations done. Subcommand dispatcher
in `main.go` routes to `cmd_*.go` handlers. `internal/config/` package
holds TOML schema, XDG locator, and provider/model resolution with the
PRD precedence rules and unit tests. `gurt version`, `gurt config path`,
`gurt help` all work. `gurt ls` still works as a man passthrough
(temporary until M4). `gurt ask` and `gurt do` print "not yet
implemented" notices.

Single external dep: `github.com/BurntSushi/toml v1.6.0`. Go 1.26.2 via
mise. GitHub remote: `mturilin/gurt` (unpushed since `f9ce101`).

## Important Context

- **Product spec lives in `docs/PRD.md`** (drafted 2026-05-16) — modes,
  CLI surface, config schema, provider/model resolution, safety contract.
  Read it before changing product behavior.
- Two-mode design is the load-bearing product idea — interactive vs.
  command. See `AGENTS.md` and the PRD.
- Command mode must always confirm before executing. This is
  non-negotiable unless explicitly redesigned.

## Files / Systems Involved

- `/home/mikhail/Development/gurt/` — project root
- `.git/` — empty repo, no commits, no remote yet

## Commands Run

```bash
mv /home/mikhail/Development/woman /home/mikhail/Development/gurt
```

Result: folder renamed. Git repo carried over (no commits to update).

## Findings

- None yet — pre-implementation.

## Decisions

- Project name: `gurt` (renamed from placeholder `woman`).
- Location: `/home/mikhail/Development/gurt/` (alongside other code
  projects, not under `~/agents/`).
- Template size: `minimal`.
- **Language: Go** (chosen 2026-05-16 as a "try it / decide if I like it"
  experiment; FP preference deprioritized for now in favor of fast iteration
  and a mature ecosystem for CLI / HTTP / TUI).
- **Stdlib-first**: no third-party deps in the scaffold. Add libraries only
  when each has a clear job.
- GitHub repo: `mturilin/gurt` (renamed from `woman` on 2026-05-16, public).

## Open Questions

- **LLM backend?** Claude API first (Anthropic SDK for Go), with a
  provider interface so Ollama/local can be added later? Or pluggable from
  day one?
- **CLI library?** Stdlib `flag` is enough for now; `cobra` if subcommands
  proliferate. Decide when the second subcommand appears.
- **TUI library?** Likely `bubbletea` + `lipgloss` for interactive mode.
  Defer until interactive mode is actually being built.
- **How does command mode resolve a request to a command?** Pure LLM
  generation, or LLM + curated tool/command catalog?
- **Safety beyond confirm-before-exec?** Allowlist, dry-run preview,
  sandbox, audit log?
- **Distribution?** `go install`, prebuilt release binaries, AUR pkg?

## Next Steps

1. **M2 — `ask` subcommand**: add `anthropic-sdk-go`, create
   `internal/llm/` package with a `Provider` interface and Anthropic
   implementation, wire `cmd_ask.go` to fetch `man <cmd>` text, call the
   LLM with a "exact command + explanation" system prompt, print result.
2. **M3 — `do` subcommand**: NL → proposed command → confirm prompt →
   exec. Enforce `--dry-run`.
3. **M4 — Interactive split-pane TUI**: add `bubbletea`/`lipgloss`/
   `bubbles`, build `internal/tui/` with viewport (man) + textarea
   (chat), wire as `cmd_interactive.go` and remove `cmd_man.go`.
4. Push to `origin/main` (still unpushed — last commit `f9ce101` plus M1).
5. Reach for `cobra` only if subcommand help/nesting starts hurting.

## Resume Prompt

Start Codex from this directory and say:

```text
Read AGENTS.md and HANDOFF.md, then continue from the next step.
```
