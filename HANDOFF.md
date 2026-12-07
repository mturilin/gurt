# Handoff

## Goal

`gurt` is a command-line LLM client in Go: send a prompt, print the
reply, any provider, one static binary for terminals and scripts
(docs/PRD.md). Until 2026-12-06 it was planned as an LLM extension of
`man` with a split-pane TUI and a command mode; that was dropped.

## Current State

**M2.7 (2026-12-06, uncommitted)** — gurt becomes a plain LLM client:
all providers, prompt as the only command, release binaries.

- Redesign: `gurt [flags] [text...]` sends a prompt (args, then piped
  stdin after a blank line; stdin alone when there are no args);
  `gurt prompt ...` is the explicit form. Flags: `-s`, `-provider`,
  `-model`, `-config`, `-max-tokens` (8192), `-timeout` (2m),
  `-no-pager`, `-v`. Rendered markdown + pager at a terminal, plain
  text when piped. Exit 1 on an empty or truncated reply.
- Removed: `ask`, `man`, `do`, the `gurt <command>` man passthrough,
  the `load_man_page` tool and tool loop, the per-mode config sections
  (`[interactive]`, `[command]`) and `max_chat_turns`; old configs still
  load (unknown keys are ignored, tested).
- Providers: `internal/llm/gemini.go` (genai SDK; the model's own
  Content is replayed via `Message.Raw`/`Response.Raw`, as Gemini
  requires for thought signatures in tool use; synthetic `call_<n>` IDs
  when Gemini sends none) and `internal/llm/openai.go` (openai-go SDK;
  openai, groq, openrouter, ollama, deepseek, mistral). `buildProvider`
  (helpers.go) wires all eight; a missing key or model is an error
  before any call. Tool support stays in the provider layer, unused.
- Defaults: claude-sonnet-5-5, gpt-6.1-sol, gemini-4-hydrogen, groq
  openai/gpt-oss-20b. OpenAI, Gemini and Groq auto-detect. `Defaults()`
  is the single source of default models.
- Release: `.goreleaser.yaml` + `.github/workflows/release.yml` (on a
  `v*` tag); version stamped into `main.version`. No tag pushed yet.
- Tests: OpenAI-compatible round trip against httptest, Gemini
  translation, prompt assembly, model resolution, old-config loading.
  Live-checked on gemini-4-hydrogen, groq openai/gpt-oss-20b and
  claude-haiku-5-5.

Milestones M1–M2.6 below describe the man-oriented design that M2.7
replaced; kept for history.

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
- gurt adds nothing to the prompt (no system prompt, no tools): scripts
  rely on the model seeing only what they send.
- Scripts rely on the exit status and plain-text output in pipes.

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
- Providers through official SDKs only (Anthropic, genai, openai-go);
  one OpenAI-compatible client for the six providers that speak that
  format (2026-12-06).
- Work on gurt is tracked here in HANDOFF.md; the repo has no issue
  tracker (2026-12-06).

## Open Questions

- None open. Settled 2026-12-06: providers are pluggable through
  `llm.Provider` (all eight implemented); stdlib `flag` stays; no TUI
  and no command mode (gurt is a plain client); distribution is
  GoReleaser binaries installed with mise.

## Next Steps

1. Commit M2.7, push, tag `v0.1.0` (the release workflow builds the
   binaries), then install with `mise use -g github:mturilin/gurt`.
2. Wire the chezmoi commit-message hook to `gurt` (dotfiles issue
   chezmoi-jsx).
3. Later, only if wanted: streaming output, a chat mode (the provider
   layer already does tool use).

## Resume Prompt

Start Codex from this directory and say:

```text
Read AGENTS.md and HANDOFF.md, then continue from the next step.
```
