# AGENTS.md

## Purpose

`gurt` is an LLM-powered extension of the unix `man` command. It answers
questions about commands, tools, and system usage by combining traditional
man-page content with an LLM, and it can also suggest and execute shell
commands on the user's behalf.

## Modes

1. **Interactive mode** — like `man`, but with an LLM chat attached. The
   user can read the page and ask follow-up questions in the same session.
2. **Command mode** — natural-language requests that resolve to shell
   commands. Example: `gurt create a gh repo for this folder`. The tool
   must always **show the proposed command and require explicit
   confirmation** before executing it. Never execute silently.

## Working Rules

- Read `HANDOFF.md` before starting work.
- Keep `HANDOFF.md` current when goals, findings, or next steps change.
- The command-mode confirmation step is a core safety contract. Do not
  weaken it (no auto-yes, no session-wide "trust", no skipping on
  "obviously safe" commands) without an explicit design discussion.
- Ask before destructive commands, broad filesystem changes, or
  irreversible external actions.
- Prefer small, documented changes over one-off fixes.
- Before ending a long session, update the handoff with current state and
  next steps.

## Open Design Decisions

These are intentionally unresolved — pick them at scaffolding time, then
record the choice and rationale in `HANDOFF.md` (Decisions section).

- **Language / runtime** (Python, Go, Rust, Babashka, …)
- **LLM backend** (Claude API, local model via Ollama, pluggable provider)
- **Command-mode safety model** beyond confirm-before-exec (allowlist,
  dry-run, sandboxing, audit log)

## Important Files

- `HANDOFF.md` — current state and next steps
- `docs/PRD.md` — product requirements: modes, CLI surface, config
  schema, provider/model resolution order, safety contract. **Source of
  truth for product decisions.** Update it (not HANDOFF) when product
  scope changes.
