# gurt — Product Requirements Document

Status: **v1** — 2026-12-06 (supersedes the 2026-05-16 draft, which
described gurt as an LLM extension of `man`)
Owner: mturilin

## What

`gurt` is a command-line LLM client: send a prompt, get the reply. Any
provider (Anthropic, Gemini, OpenAI and the OpenAI-compatible APIs),
from a terminal or a script, as one static binary.

```sh
gurt "what does SIGHUP do to a daemon?"
git diff --cached | gurt -s "Write a commit message for this diff."
gurt --provider groq --model openai/gpt-oss-20b "pick a name for a cat"
```

## Why

Scripts that need a model (a commit-message hook, a pipeline step) kept
depending on Node or Python tools that broke whenever the runtime moved
(aicommit2 stopped working on each Node LTS change). A Go binary has no
runtime to keep in step: install it once (mise, `go install` or a
release download) and it runs on Linux and macOS, amd64 and arm64.

It is deliberately small, like Simon Willison's `llm` without the plugin
system: text in, reply out, the provider and key set up once in config.

## CLI surface

| Command | Purpose |
|---|---|
| `gurt [flags] [text...]` | Send a prompt and print the reply. |
| `gurt prompt [flags] [text...]` | The same, explicitly: for text that starts with a reserved word (`version`, `config`, `prompt`, `help`). |
| `gurt config path` | Print the config file path. |
| `gurt version` | Print the version. |
| `gurt help` | Usage. |

**The prompt** is the arguments joined by spaces, then, when stdin is
not a terminal, everything read from stdin after a blank line. With no
arguments and piped stdin, stdin alone is the prompt.

**Flags** (GNU-style, before the text):

| Flag | Default | Purpose |
|---|---|---|
| `-s`, `--system <text>` | none | System prompt |
| `-p`, `--provider <name>` | see below | Provider |
| `-m`, `--model <name>` | see below | Model |
| `-c`, `--config <path>` | see below | Alternate config file |
| `--max-tokens <n>` | 8192 | Output token limit |
| `-t`, `--timeout <dur>` | 2m | Limit for the API call (0 = none) |
| `--no-pager` | off | Do not page long replies at a terminal |
| `-v`, `--verbose` | off | Print provider, model, config path (and redacted secret rules/lines) to stderr |
| `--no-secrets` | off | Scan prompt with gitleaks; refuse to send and exit 1 on any finding |
| `--redact` | off | Scan prompt with gitleaks and replace each finding with `[REDACTED]` before sending |

**Output.** At a terminal the reply is rendered as markdown (glamour,
`tokyo_night` style, wrapped to the terminal width, capped at 120
columns) and paged when it does not fit (`less -R -F -X`). Piped or
redirected, control characters (except tab and newline), ANSI/terminal
escape sequences, and invisible Unicode (bidi overrides, zero-width,
tag characters) are stripped by default, and the plain reply text is
printed with one trailing newline. With `NO_COLOR` set at a terminal,
plain text is printed without styling.

**Exit status.** 0 on a reply; 1 on any error, on a `--no-secrets`
finding (nothing is sent; rule ID and line are printed to stderr, never
the secret value), on an empty reply, and on a reply cut off at the
token limit (the partial text is still printed); 2 on a usage error. A
script must never take half a reply for a whole one.

**No built-in instructions, no tools.** The model sees only what the
caller sends. gurt adds no system prompt of its own.

### Pager

Pager command (highest wins): `GURT_PAGER` env → `[default].pager` →
`PAGER` env → `less -R -F -X`. Skipped with `--no-pager`,
`GURT_NO_PAGER=1`, or when stdout is not a terminal.

## Configuration

### File location

`$XDG_CONFIG_HOME/gurt/config.toml` (default `~/.config/gurt/config.toml`).
Override with `--config` (`-c`) or `GURT_CONFIG`. No file: built-in defaults.

### Schema (TOML)

```toml
[default]
provider = "gemini"                  # "" = auto-detect (below)
pager = "less -R -F -X"

[anthropic]
env_key = "ANTHROPIC_API_KEY"        # the variable holding the key
model = "claude-sonnet-5-5"

[openai]
env_key = "OPENAI_API_KEY"
model = "gpt-6.1-sol"

[gemini]
env_key = "GEMINI_API_KEY"
model = "gemini-4-hydrogen"

[groq]
env_key = "GROQ_API_KEY"
model = "openai/gpt-oss-20b"

[openrouter]
disabled = true                      # no default model: set one to use it
env_key = "OPENROUTER_API_KEY"

[ollama]
disabled = true
endpoint = "http://localhost:11434"  # server root; gurt adds /v1
model = "llama3.2"

[deepseek]
disabled = true
env_key = "DEEPSEEK_API_KEY"

[mistral]
disabled = true
env_key = "MISTRAL_API_KEY"
```

- Keys are never stored in the config: `env_key` names the environment
  variable gurt reads the key from at run time.
- `endpoint` overrides any provider's API base URL (a proxy, a gateway).
- `disabled` only affects auto-detection; naming a provider uses it
  anyway.
- Keys from older gurt versions (`[interactive]`, `[command]`,
  `max_chat_turns`) are ignored.

### Provider selection (highest wins)

1. `--provider` (`-p`)
2. `GURT_PROVIDER`
3. `[default].provider`
4. Auto-detect: the first provider in the order anthropic, openai,
   gemini, groq, openrouter, ollama, deepseek, mistral that is not
   disabled and whose `env_key` variable is set

### Model selection (highest wins)

1. `--model` (`-m`)
2. `GURT_MODEL`
3. `[<provider>].model`
4. The built-in default (`Defaults()` in `internal/config/config.go`).
   OpenRouter, DeepSeek and Mistral have none; gurt says so instead of
   calling the API.

## Providers

Three implementations behind `llm.Provider`:

- **Anthropic** — official `anthropic-sdk-go`.
- **Gemini** — official `google.golang.org/genai`, the native Gemini
  API (its OpenAI-compatible endpoint drops thought signatures, which
  multi-turn tool use needs).
- **OpenAI-compatible** — official `openai-go`, one client at each
  provider's base URL: OpenAI, Groq, OpenRouter, Ollama, DeepSeek,
  Mistral.

A missing key or model is an error before any call. Requests send no
temperature (current Claude and OpenAI reasoning models reject a
non-default one).

The provider layer also supports tool use (tested, not used by the CLI
today), kept for a possible chat or agent mode.

## Implementation notes

- Go (version from `go.mod`), GNU-style flags via `github.com/spf13/pflag`, no CLI framework.
- Config: `github.com/BurntSushi/toml`. Rendering: `charmbracelet/glamour`. Secret scanning: `github.com/zricethezav/gitleaks/v8`.
- Distribution: GoReleaser (`.goreleaser.yaml`) builds static
  linux/darwin × amd64/arm64 archives on a pushed `v*` tag
  (`.github/workflows/release.yml`). Install with
  `mise use -g github:mturilin/gurt` or
  `go install github.com/mturilin/gurt@latest`.

## Out of scope (for now)

- Conversations / chat mode, history, templates, plugins.
- Streaming output.
- Attachments (images, files) beyond piping text.
- Windows.
- Removed in v1 (2026-12-06): the man-page Q&A (`ask`, `man`), the
  `gurt <command>` man view and its planned split-pane TUI, and `do`
  (natural language → shell command).
