// What: Provider-agnostic LLM interface used by gurt's subcommands.
// Why: Decouple gurt's `ask`/`man`/interactive logic from any specific
//      LLM SDK so we can add OpenAI/Ollama/etc. later without touching
//      callers. Supports tool use so the LLM can request external
//      operations (loading man pages, etc.).
// Design notes: The Message type carries exactly one of Text, ToolUses,
//      or ToolResults — kept as separate fields rather than a union so
//      callers can build messages with field-name clarity. The provider
//      implementation translates this to provider-specific content blocks.
// Gotchas: Caller is responsible for the tool-use loop: when StopReason
//      is "tool_use", run the requested tools, append both the assistant
//      turn (with ToolUses) and a user turn (with ToolResults), then
//      call Complete again. Implementations should NOT loop internally.
//      Copy Response.Raw into the assistant Message so providers that
//      need their own turn format back (Gemini) can replay it.
//      Implementations map their stop reasons onto Anthropic's names
//      ("end_turn", "tool_use", "max_tokens") so callers check one set.

package llm

import (
	"context"
	"encoding/json"
)

// Provider is the narrow interface every backend must satisfy.
type Provider interface {
	Complete(ctx context.Context, req Request) (Response, error)
}

// Request is a single non-streaming completion request.
type Request struct {
	Model       string
	System      string
	Messages    []Message
	Tools       []Tool
	MaxTokens   int
	Temperature float64
}

// Message is one turn in the conversation. Exactly one of Text,
// ToolUses, or ToolResults is meaningful — the rest are zero.
type Message struct {
	Role        Role
	Text        string       // plain text turn
	ToolUses    []ToolUse    // assistant turn requesting tool calls
	ToolResults []ToolResult // user turn returning tool results
	// Raw is the provider's own form of an assistant turn, copied from
	// Response.Raw. A provider that recognises its type replays it
	// verbatim instead of rebuilding the turn from Text/ToolUses; Gemini
	// needs this to send back thought signatures on function calls.
	// Other providers ignore it.
	Raw any
}

type Role string

const (
	RoleUser      Role = "user"
	RoleAssistant Role = "assistant"
)

// Tool is a function exposed to the model.
type Tool struct {
	Name        string
	Description string
	// InputSchema is a JSON Schema (draft 2020-12) for the tool's input.
	// Pass a map representation; the impl marshals as needed.
	InputSchema map[string]any
}

// ToolUse is a single tool call requested by the model.
type ToolUse struct {
	ID    string
	Name  string
	Input json.RawMessage // raw JSON the model produced for input
}

// ToolResult carries the result of running one tool back to the model.
type ToolResult struct {
	ToolUseID string
	Content   string
	IsError   bool
}

// Response is the model's reply.
type Response struct {
	Text       string    // text content (may be empty if only tool_use was returned)
	ToolUses   []ToolUse // tool calls requested by the model
	StopReason string    // "end_turn" | "tool_use" | "max_tokens" | "stop_sequence" | ...
	Raw        any       // provider-native assistant turn; see Message.Raw
}
