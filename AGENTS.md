# AGENTS.md

## Purpose

`gurt` is a command-line LLM client: `gurt "question"` or
`some-cmd | gurt -s "instructions"` sends a prompt to the configured
provider (Anthropic, Gemini, OpenAI or an OpenAI-compatible API) and
prints the reply. One static Go binary, for terminals and scripts. Its
first scripted user is the commit-message hook in the owner's dotfiles.

## Working Rules

- Read `HANDOFF.md` before starting work.
- Keep `HANDOFF.md` current when goals, findings, or next steps change.
- Keep gurt small: text in, reply out. No built-in system prompt and no
  tools in the CLI; scripts depend on the model seeing only what they
  send. Discuss before adding features beyond that.
- Scripts depend on the exit status (non-zero on an empty or truncated
  reply) and on plain-text output when stdout is not a terminal. Do not
  change either silently.
- Ask before destructive commands, broad filesystem changes, or
  irreversible external actions.
- Prefer small, documented changes over one-off fixes.
- Local release checks: `goreleaser check`, then
  `goreleaser build --snapshot --clean --single-target`. Never run a full
  `goreleaser release --snapshot` locally (all four targets build at once and
  exhaust RAM); if every target is truly needed, add `--parallelism 1`.
- Before ending a long session, update the handoff with current state and
  next steps.

## Important Files

- `HANDOFF.md` — current state and next steps
- `docs/PRD.md` — product requirements: CLI surface, output and exit
  status, config schema, provider/model resolution, providers. **Source
  of truth for product decisions.** Update it (not HANDOFF) when product
  scope changes.
- `cmd_prompt.go` — the prompt command; `helpers.go` — config, provider
  construction; `internal/llm/` — providers; `internal/config/` — schema
  and resolution.
