// What: gurt entry point — a command-line LLM client. `gurt <text>`
//       sends a prompt; a few reserved words are subcommands.
// Why: One static binary that calls any provider (Anthropic, Gemini,
//      OpenAI and OpenAI-compatible APIs) from a shell or a script, with
//      no language runtime to install or keep in step (the reason
//      Node-based tools broke on each Node upgrade).
// Design notes: GNU-style flag parsing via pflag and a flat switch; no
//      CLI framework. Anything that is not a reserved word (version,
//      config, prompt, help) is a prompt, flags included, so
//      `gurt -s "..." text` works. With no arguments and piped stdin,
//      stdin is the prompt.
// Gotchas: A prompt whose first word is a reserved word needs the
//      explicit form: `gurt prompt version history of git`.

package main

import (
	"fmt"
	"os"
)

const usage = `usage: gurt [flags] [text...]          send a prompt (text, then piped stdin) and print the reply
       gurt prompt [flags] [text...]   the same, for text that starts with a reserved word
       gurt config path                print config file path
       gurt version                    print version
       gurt help                       this help

Run 'gurt prompt -h' for the flags.`

func main() {
	if len(os.Args) < 2 {
		if stdinPiped() {
			cmdPrompt(nil)
			return
		}
		fmt.Fprintln(os.Stderr, usage)
		os.Exit(2)
	}
	sub := os.Args[1]
	rest := os.Args[2:]

	switch sub {
	case "version", "--version", "-V":
		cmdVersion(rest)
	case "config":
		cmdConfig(rest)
	case "help", "--help", "-h":
		fmt.Println(usage)
	case "prompt":
		cmdPrompt(rest)
	default:
		cmdPrompt(os.Args[1:])
	}
}

// stdinPiped reports whether stdin is a pipe or file rather than a
// terminal.
func stdinPiped() bool {
	info, err := os.Stdin.Stat()
	return err == nil && info.Mode()&os.ModeCharDevice == 0
}
