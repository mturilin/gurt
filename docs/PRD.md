# gurt — Product Requirements Document

Status: **Draft v1** — 2026-05-16
Owner: mturilin

## What

`gurt` is an LLM-powered extension of the unix `man` command. It lets users
read man pages with an attached chat REPL, and translate natural-language
requests into shell commands with explicit confirm-before-execute.

## Why

`man` pages are dense, exhaustive, and bad at answering specific
questions ("how do I sort by size?"). Users currently context-switch out
to a browser or LLM chat to bridge the gap. `gurt` collapses that loop:
the page, the question, and the answer live in one terminal session.

Command mode addresses the inverse: users often know *what* they want to
do but not the exact `gh`/`docker`/`rsync` invocation. Surfacing the
proposed command and gating exec behind explicit confirmation gives users
the speed of natural-language tooling without the foot-gun risk of
silent execution.

## Modes

### 1. Interactive mode

`gurt <command>` opens a **split-pane TUI**: man page rendered in a
scrollable top pane, chat input + history in a bottom pane. The man
page is the LLM context for the chat. The user can move focus between
panes and resize the split.

**Layout**

- Horizontal split, man on top, chat on bottom.
- Default ratio 70/30 (`[interactive].pane_ratio = "70:30"`).
- Focused pane has a bright lipgloss border; unfocused is dimmed.

**Keybindings**

| Key | Action | Where |
|---|---|---|
| `Ctrl+W` then `j` / `k` | Move focus down / up between panes | global |
| `Ctrl+W` then `+` / `-` | Grow / shrink man pane | global |
| `Tab` | Cycle pane focus (alternative to `Ctrl+W k/j`) | global |
| `Ctrl+C` | Quit gurt | global |
| `Esc` | Cancel in-flight LLM stream | global |
| `j` / `k`, `g` / `G`, `Ctrl+D` / `Ctrl+U`, `/`, `n` / `N` | Scroll, jump, page, search | man pane |
| `q` | Quit gurt | man pane only |
| Type + `Enter` | Send message | chat pane |
| `Shift+Enter` | Newline in input | chat pane |
| `Up` / `Down` | History prev / next (when input is at edges) | chat pane |

Both `Tab` and `Ctrl+W j/k` are wired so vim/zellij muscle memory and
modern TUI muscle memory both work.

### 2. Command mode

`gurt do <natural-language request...>` sends the request to the LLM,
which returns a proposed shell command. gurt displays the command,
waits for explicit user confirmation, then executes it.

**Safety contract — non-negotiable without a redesign discussion:**

- Never execute without explicit confirmation.
- No session-wide "trust" or auto-yes flag.
- `--dry-run` shows the proposed command but refuses to exec even if
  the user confirms.

## CLI Surface

### Subcommands

| Subcommand | Purpose | v1? |
|---|---|---|
| `gurt <command>` | Interactive mode | ✅ |
| `gurt do <request...>` | Command mode | ✅ |
| `gurt ask <question...>` | General Q&A: no man anchor; LLM picks the tool. Output: command + explanation + variants (or knowledge-style paragraph for non-command questions). | ✅ |
| `gurt man <cmd> <question...>` | Man-anchored Q&A: question about a specific command with that command's man page in LLM context. Same output format as `ask`. | ✅ |
| `gurt man <cmd>` (no question) | Synonym for `gurt <cmd>` — opens interactive view (passthrough today, TUI in M4). | ✅ |
| `gurt config path` | Print config file path | ✅ |
| `gurt config get \| set \| list` | Manage config values | later |
| `gurt setup` | Interactive provider setup wizard | later |
| `gurt doctor` | Check provider health + key presence | later |
| `gurt version` | Print version | ✅ |
| `gurt help` | Help | ✅ |

### Global flags

| Flag | Env var | Purpose |
|---|---|---|
| `--provider <name>` | `GURT_PROVIDER` | Override active provider |
| `--model <name>` | `GURT_MODEL` | Override model |
| `--config <path>` | `GURT_CONFIG` | Alternate config file |
| `-v, --verbose` | `GURT_VERBOSE=1` | Debug logging |
| `--no-stream` | `GURT_NO_STREAM=1` | Disable SSE streaming (for piping/debug) |
| `--dry-run` | — | Command mode: show but never exec |

### Tool use

Both `ask` and `man` expose a `load_man_page` tool to the LLM:

```json
{
  "name": "load_man_page",
  "description": "Load the man page for a unix command. Use this when you need to verify flags or syntax for a specific command before answering.",
  "input_schema": {
    "type": "object",
    "properties": {
      "command": { "type": "string" },
      "section": { "type": "integer" }
    },
    "required": ["command"]
  }
}
```

- `ask` uses it heavily — the LLM doesn't have a man page in system context, so it pulls them as needed.
- `man` already has the primary command's page in context but uses the tool to look up related commands (e.g. asking about `find` may pull `xargs`).
- The tool-use loop is capped at 5 rounds to bound cost.
- The returned page is truncated to ~8000 chars to fit context for very long pages (bash, ffmpeg).

### Output format for `ask` and `man`

The LLM produces **markdown**. The terminal renderer (glamour) styles
it for the terminal with theme detection (light/dark), syntax
highlighting for code blocks, and width-aware wrapping.

For questions with a clear command answer:

````
```bash
<primary command>
```

<2-5 sentence explanation, with `inline code` for flags/paths>

## Variants

- `<variant command>` — <when to use>
- `<variant command>` — <when to use>
````

For pure-knowledge questions (`ask` only — e.g. "what is SIGKILL"),
the LLM responds with clean markdown — short paragraphs, optional
`##` headings, `inline code` for technical terms. No primary-command
code block, no Variants section.

When stdout is piped or `NO_COLOR` is set, raw markdown is emitted
verbatim (clean for further processing).

### Pager

Bat-style auto-pager: gurt pipes rendered output through `less -R -F -X`
by default. The `-F` flag quits less immediately if content fits one
screen, so short answers print inline without pager UI; long answers
get the pager. The `-X` keeps content visible after less exits.

Pager command resolution (highest wins):

1. `GURT_PAGER` env
2. `[default].pager` in config
3. `PAGER` env
4. Built-in default `less -R -F -X`

Skip the pager entirely via `--no-pager` flag or `GURT_NO_PAGER=1`.
The pager is also skipped when stdout isn't a TTY.

### Deferred: bare natural language

`gurt create a gh repo for this folder` (no `do` subcommand) is appealing
but introduces magic parsing (when does the first word mean "command
name" vs "start of a sentence"?). v1 requires the explicit `do`
subcommand. Revisit in v2 once real usage shows the pattern.

## Configuration

### File location

- `$XDG_CONFIG_HOME/gurt/config.toml` (defaults to
  `~/.config/gurt/config.toml`)
- Override with `--config` flag or `GURT_CONFIG` env var

### Format

**TOML.** Parsed via `github.com/BurntSushi/toml` (de facto Go TOML lib,
no transitive deps).

### Schema

```toml
[default]
provider = "anthropic"
max_chat_turns = 20
pager = "less -R -F -X"

[interactive]
model = "claude-sonnet-4-6"          # smart for chat
pane_ratio = "70:30"                 # man pane : chat pane

[command]
model = "claude-haiku-4-5-20251001"  # cheap/fast for one-shot suggestions

[anthropic]
env_key = "ANTHROPIC_API_KEY"
model = "claude-sonnet-4-6"          # provider default if no per-mode override

[openai]
disabled = true
env_key = "OPENAI_API_KEY"
model = "gpt-4o"

[gemini]
disabled = true
env_key = "GEMINI_API_KEY"

[groq]
disabled = true
env_key = "GROQ_API_KEY"

[openrouter]
disabled = true
env_key = "OPENROUTER_API_KEY"

[ollama]
disabled = true
endpoint = "http://localhost:11434"
model = "llama3.2"
```

### Provider selection precedence (highest wins)

1. `--provider` flag
2. `GURT_PROVIDER` env var
3. `[default].provider` in config
4. **Auto-detect** — first non-disabled provider whose `env_key` is set

### Model resolution precedence (highest wins)

1. `--model` flag
2. `GURT_MODEL` env var
3. `[<mode>].model` where mode is `interactive` or `command`
4. `[<provider>].model`
5. Hardcoded fallback per provider

### Provider list (v1 spec, only Anthropic implemented)

`anthropic`, `openai`, `gemini`, `groq`, `openrouter`, `ollama`,
`deepseek`, `mistral`. All declared in config schema from day one so
adding the implementation is a code change, not a config change.

### Default behavior with no config file

Fall through to env-var auto-detect with hardcoded default models per
provider. `gurt --help` should print the example config block.

## Implementation Notes

- **Language**: Go 1.26
- **CLI lib**: stdlib `flag` + manual subcommand dispatch for v1. Move to
  `cobra` only when subcommand help/nesting starts hurting.
- **Config lib**: `github.com/BurntSushi/toml`
- **LLM client (v1)**: `github.com/anthropics/anthropic-sdk-go` (official)
- **Streaming**: SSE via SDK. `--no-stream` flag falls back to full-response.
- **Markdown renderer**: `github.com/charmbracelet/glamour` for ask/man
  output. Uses the bundled `tokyo_night` style for vibrant syntax
  highlighting on code blocks (`chroma`). Wraps to terminal width
  (capped at 120). In pipes or with `NO_COLOR`, emits raw markdown.
- **TUI**: Charm stack — `github.com/charmbracelet/bubbletea`,
  `lipgloss`, `bubbles`. Compose `viewport` (scrollable man text) and
  `textarea` (chat input) inside a custom split-pane model. In-scope
  for v1 — interactive mode is the primary UX.
- **Man rendering**: capture `man <cmd>` stdout (with `MANPAGER=cat` and
  width set via `MANWIDTH`) and feed into a `viewport`. ANSI from `man`
  is preserved when the terminal supports it.

## Out of Scope (for now)

- Bare-natural-language invocation (`gurt create a gh repo`)
- `gurt config get/set/list`, `setup` wizard, `doctor`
- Per-command custom prompts
- Local caching of LLM responses
- Plugins / extensions
- Windows support
- Audit log of executed commands (consider for v2 with command mode hardening)

## Open Questions

- Should command mode support multi-step plans (LLM proposes 3 commands,
  user steps through each)? Probably v2.
- Should interactive mode persist chat history across sessions per
  command? E.g., `~/.local/share/gurt/history/ls.jsonl`. Probably v2.
- Allowlist / sandbox layer for command mode beyond confirmation —
  needed before this tool gets used in CI or scripts? Likely yes
  eventually, not in v1.
