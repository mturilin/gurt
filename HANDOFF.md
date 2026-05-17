# Handoff

## Goal

Build `gurt`: an LLM-powered extension of the unix `man` command, with two
modes — interactive (man-page + chat) and command-suggestion (natural
language → shell command, with confirmation before execution).

## Current State

**M2.6 complete (2026-05-16)** — markdown output + glamour renderer +
bat-style pager. LLM speaks markdown; `render.go` is now a thin
wrapper around `glamour.NewTermRenderer(WithAutoStyle(),
WithWordWrap(width))`. `pager.go` adds bat-style paging via
`less -R -F -X` (quiet for short output, paged for long), with
pager-resolution chain GURT_PAGER → config → PAGER → default.
Honors `--no-pager` flag and `GURT_NO_PAGER` env. `GURT_FORCE_PAGER`
for testing through pipes. Both `ask` and `man` prompts rewritten to
encourage markdown (code blocks for commands, `##` headings, real
bullet lists).

**M2.5 (2026-05-16)** — `ask` / `man` split + tool use + custom
terminal renderer. Both subcommands give the LLM a `load_man_page`
tool so it can ground its answer in real man content. Output format
unified: primary command, explanation, optional Variants block;
knowledge fallback paragraph for non-command questions in `ask`.
`gurt man <cmd>` without a question falls back to the temporary
passthrough (M4 will replace this with the TUI). Tool-use loop is
capped at 5 rounds.

`render.go` adds a terminal-aware output layer: primary commands in
bold cyan, "Variants:" header bold, each variant line gets a `▸`
bullet with column-aligned `# comment` in dim grey. Honors `NO_COLOR`
(user override wins) and `GURT_FORCE_COLOR` (dev/testing override).
Plain text in pipes. Both system prompts updated to forbid markdown so
the renderer has a clean surface.

Files added/changed: `internal/llm/{llm,anthropic}.go` (Tool/ToolUse/
ToolResult types + SDK translation), `tools.go` (tool defs + runner),
`helpers.go` (shared config load / resolve / provider / tool loop /
fatal helper), `cmd_passthrough.go` (renamed from old `cmd_man.go`,
function `cmdInteractiveFallback`), `cmd_man.go` (new — `gurt man`
subcommand), `cmd_ask.go` (refactored — general questions),
`render.go` (terminal renderer).

**M2 (2026-05-16)** — first LLM path (now superseded by M2.5).

**M1 (2026-05-16)** — subcommand dispatcher, TOML config schema, XDG
locator, full provider/model resolution with unit tests. `gurt version`,
`gurt config path`, `gurt help` working. `gurt do` still a "not yet
implemented" stub.

Deps: `github.com/BurntSushi/toml v1.6.0`,
`github.com/anthropics/anthropic-sdk-go` (latest),
`github.com/charmbracelet/glamour` (latest — pulls in chroma, lipgloss,
termenv, reflow). Go 1.26.2 via mise. GitHub remote `mturilin/gurt`,
pushed through `2271fef` (M2 + M2.5 committed locally as `5f74779`
but not pushed yet; M2.6 uncommitted).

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

1. **M3 — `do` subcommand**: NL → proposed command → confirm `[y/N]` →
   exec. Reuse the flag parsing pattern from `cmd_ask.go`. Different
   system prompt (no manpage context; emit only the bare command, no
   explanation). Enforce `--dry-run`.
2. **M4 — Interactive split-pane TUI**: add `bubbletea`/`lipgloss`/
   `bubbles`, build `internal/tui/` with viewport (man) + textarea
   (chat). Add streaming to `llm.Provider`. Wire `cmd_interactive.go`
   and remove `cmd_man.go`.
3. Push remaining commits to `origin/main` whenever ready.
4. Reach for `cobra` only if subcommand help/nesting starts hurting.

## Resume Prompt

Start Codex from this directory and say:

```text
Read AGENTS.md and HANDOFF.md, then continue from the next step.
```
