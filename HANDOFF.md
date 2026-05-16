# Handoff

## Goal

Build `gurt`: an LLM-powered extension of the unix `man` command, with two
modes — interactive (man-page + chat) and command-suggestion (natural
language → shell command, with confirmation before execution).

## Current State

Initial scaffold in place: `main.go` is a thin passthrough to `man`,
proving the build/args/subprocess plumbing. Go 1.26.2 via mise. Zero
external dependencies so far — stdlib only. GitHub remote points to
`mturilin/gurt`.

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

1. Add a `chat` subcommand: pipe the man page text into a Claude API call
   and stream the answer back. Decide on the LLM backend (likely Anthropic
   SDK for Go to start).
2. Add interactive mode: read man page, then drop into a REPL where the
   user can ask follow-up questions with the page in context.
3. Add command mode: natural-language input → proposed shell command →
   show + confirm → exec. Confirm-before-exec is the hard contract.
4. Reach for `cobra` only when there are 2+ subcommands competing.
5. Reach for `bubbletea` only when interactive mode is actually being built.

## Resume Prompt

Start Codex from this directory and say:

```text
Read AGENTS.md and HANDOFF.md, then continue from the next step.
```
