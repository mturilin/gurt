// What: Anthropic implementation of llm.Provider, including tool use.
// Why: First concrete backend; users with ANTHROPIC_API_KEY get a
//      working `gurt ask`/`man`/(later) interactive/`do` without extra
//      setup.
// Design notes: Translates gurt's neutral Message/Tool types to the
//      official SDK's content-block model. Assistant turns that contain
//      tool_uses serialize as a text block (optional) + tool_use blocks
//      in one anthropic.MessageParam. User turns with tool_results
//      serialize as tool_result blocks under a user message.
// Gotchas: Model strings are not validated against ModelClaude* constants
//      so users can opt into new models via config without a gurt rebuild.
//      Tool input arrives as json.RawMessage from the SDK (a json.RawMessage
//      is already valid JSON bytes) — we pass it through unchanged.

package llm

import (
	"context"
	"encoding/json"
	"fmt"
	"os"

	"github.com/anthropics/anthropic-sdk-go"
	"github.com/anthropics/anthropic-sdk-go/option"
)

type Anthropic struct {
	client anthropic.Client
}

// NewAnthropic returns an Anthropic provider. When envKey names a
// non-default environment variable, its value is passed explicitly to
// the SDK; otherwise the SDK reads ANTHROPIC_API_KEY itself.
func NewAnthropic(envKey string) (*Anthropic, error) {
	var opts []option.RequestOption
	if envKey != "" && envKey != "ANTHROPIC_API_KEY" {
		if v := os.Getenv(envKey); v != "" {
			opts = append(opts, option.WithAPIKey(v))
		}
	}
	return &Anthropic{client: anthropic.NewClient(opts...)}, nil
}

func (a *Anthropic) Complete(ctx context.Context, req Request) (Response, error) {
	msgs, err := toMessageParams(req.Messages)
	if err != nil {
		return Response{}, err
	}

	params := anthropic.MessageNewParams{
		Model:     anthropic.Model(req.Model),
		MaxTokens: int64(req.MaxTokens),
		Messages:  msgs,
	}
	if req.System != "" {
		params.System = []anthropic.TextBlockParam{{Text: req.System}}
	}
	if req.Temperature > 0 {
		params.Temperature = anthropic.Float(req.Temperature)
	}
	if len(req.Tools) > 0 {
		params.Tools = toToolParams(req.Tools)
	}

	resp, err := a.client.Messages.New(ctx, params)
	if err != nil {
		return Response{}, fmt.Errorf("anthropic call: %w", err)
	}
	return fromMessage(resp), nil
}

func toMessageParams(in []Message) ([]anthropic.MessageParam, error) {
	out := make([]anthropic.MessageParam, 0, len(in))
	for _, m := range in {
		blocks := make([]anthropic.ContentBlockParamUnion, 0, 2)
		if m.Text != "" {
			blocks = append(blocks, anthropic.NewTextBlock(m.Text))
		}
		for _, tu := range m.ToolUses {
			// The SDK accepts `input any` and json-marshals it. Passing a
			// json.RawMessage preserves the exact bytes the model produced.
			blocks = append(blocks, anthropic.NewToolUseBlock(tu.ID, tu.Input, tu.Name))
		}
		for _, tr := range m.ToolResults {
			blocks = append(blocks, anthropic.NewToolResultBlock(tr.ToolUseID, tr.Content, tr.IsError))
		}
		if len(blocks) == 0 {
			return nil, fmt.Errorf("anthropic: message with role %q is empty", m.Role)
		}
		switch m.Role {
		case RoleUser:
			out = append(out, anthropic.NewUserMessage(blocks...))
		case RoleAssistant:
			out = append(out, anthropic.NewAssistantMessage(blocks...))
		default:
			return nil, fmt.Errorf("anthropic: unsupported role %q", m.Role)
		}
	}
	return out, nil
}

func toToolParams(in []Tool) []anthropic.ToolUnionParam {
	out := make([]anthropic.ToolUnionParam, 0, len(in))
	for _, t := range in {
		tp := &anthropic.ToolParam{
			Name:        t.Name,
			Description: anthropic.String(t.Description),
			InputSchema: anthropic.ToolInputSchemaParam{
				Properties: t.InputSchema["properties"],
				Required:   stringSlice(t.InputSchema["required"]),
			},
		}
		out = append(out, anthropic.ToolUnionParam{OfTool: tp})
	}
	return out
}

// stringSlice converts an interface{} that we expect to be a []string
// or []any into a []string. Returns nil for nil input.
func stringSlice(v any) []string {
	switch s := v.(type) {
	case []string:
		return s
	case []any:
		out := make([]string, 0, len(s))
		for _, e := range s {
			if str, ok := e.(string); ok {
				out = append(out, str)
			}
		}
		return out
	}
	return nil
}

func fromMessage(m *anthropic.Message) Response {
	var text string
	var tools []ToolUse
	for _, block := range m.Content {
		switch block.Type {
		case "text":
			text += block.Text
		case "tool_use":
			tools = append(tools, ToolUse{
				ID:    block.ID,
				Name:  block.Name,
				Input: json.RawMessage(block.Input),
			})
		}
	}
	return Response{
		Text:       text,
		ToolUses:   tools,
		StopReason: string(m.StopReason),
	}
}
