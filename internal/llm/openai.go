// What: OpenAI-compatible implementation of llm.Provider (Chat
//       Completions), including tool use. One implementation serves
//       OpenAI, Groq, OpenRouter, Ollama, DeepSeek and Mistral, which all
//       speak the same request format at different base URLs.
// Why: Most providers expose the OpenAI Chat Completions shape, so one
//      translation layer covers six of gurt's eight declared providers.
// Design notes: Uses the official openai-go SDK pointed at each
//      provider's base URL. Tool results become one `tool` message per
//      result, as the format requires. Stop reasons are mapped onto
//      Anthropic's names (see llm.go). The token limit goes out as
//      max_completion_tokens for OpenAI itself and as max_tokens for the
//      others, which do not all accept the newer field.
// Gotchas: The SDK refuses plain-HTTP base URLs unless the host is
//      loopback and WithUnsafeAllowHTTP is set; that is what a local
//      Ollama needs, so http:// base URLs get the option. Tool-call
//      arguments arrive as a JSON string; an empty string is replaced
//      with "{}" so downstream json.Unmarshal never sees empty input.

package llm

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/openai/openai-go/v4"
	"github.com/openai/openai-go/v4/option"
	"github.com/openai/openai-go/v4/shared"
)

type OpenAICompatible struct {
	name   string // provider name, for error messages and token-field choice
	client openai.Client
}

// NewOpenAICompatible returns a provider for any OpenAI-compatible API.
// baseURL "" keeps the SDK default (api.openai.com). apiKey may be any
// non-empty placeholder for servers that need none (Ollama).
func NewOpenAICompatible(name, apiKey, baseURL string) *OpenAICompatible {
	opts := []option.RequestOption{option.WithAPIKey(apiKey)}
	if baseURL != "" {
		opts = append(opts, option.WithBaseURL(baseURL))
		if strings.HasPrefix(baseURL, "http://") {
			opts = append(opts, option.WithUnsafeAllowHTTP())
		}
	}
	return &OpenAICompatible{name: name, client: openai.NewClient(opts...)}
}

func (o *OpenAICompatible) Complete(ctx context.Context, req Request) (Response, error) {
	msgs, err := toOpenAIMessages(req.System, req.Messages)
	if err != nil {
		return Response{}, err
	}
	params := openai.ChatCompletionNewParams{
		Model:    shared.ChatModel(req.Model),
		Messages: msgs,
	}
	if req.MaxTokens > 0 {
		if o.name == "openai" {
			params.MaxCompletionTokens = openai.Int(int64(req.MaxTokens))
		} else {
			params.MaxTokens = openai.Int(int64(req.MaxTokens))
		}
	}
	if req.Temperature > 0 {
		params.Temperature = openai.Float(req.Temperature)
	}
	if len(req.Tools) > 0 {
		params.Tools = toOpenAITools(req.Tools)
	}

	resp, err := o.client.Chat.Completions.New(ctx, params)
	if err != nil {
		return Response{}, fmt.Errorf("%s call: %w", o.name, err)
	}
	return fromOpenAICompletion(o.name, resp)
}

func toOpenAIMessages(system string, in []Message) ([]openai.ChatCompletionMessageParamUnion, error) {
	out := make([]openai.ChatCompletionMessageParamUnion, 0, len(in)+1)
	if system != "" {
		out = append(out, openai.SystemMessage(system))
	}
	for _, m := range in {
		switch m.Role {
		case RoleUser:
			for _, tr := range m.ToolResults {
				content := tr.Content
				if tr.IsError {
					content = "error: " + content
				}
				out = append(out, openai.ToolMessage(content, tr.ToolUseID))
			}
			if m.Text != "" {
				out = append(out, openai.UserMessage(m.Text))
			}
			if m.Text == "" && len(m.ToolResults) == 0 {
				return nil, fmt.Errorf("openai: user message is empty")
			}
		case RoleAssistant:
			am := openai.ChatCompletionAssistantMessageParam{}
			if m.Text != "" {
				am.Content.OfString = openai.String(m.Text)
			}
			for _, tu := range m.ToolUses {
				args := string(tu.Input)
				if args == "" {
					args = "{}"
				}
				am.ToolCalls = append(am.ToolCalls, openai.ChatCompletionMessageToolCallUnionParam{
					OfFunction: &openai.ChatCompletionMessageFunctionToolCallParam{
						ID: tu.ID,
						Function: openai.ChatCompletionMessageFunctionToolCallFunctionParam{
							Name:      tu.Name,
							Arguments: args,
						},
					},
				})
			}
			out = append(out, openai.ChatCompletionMessageParamUnion{OfAssistant: &am})
		default:
			return nil, fmt.Errorf("openai: unsupported role %q", m.Role)
		}
	}
	return out, nil
}

func toOpenAITools(in []Tool) []openai.ChatCompletionToolUnionParam {
	out := make([]openai.ChatCompletionToolUnionParam, 0, len(in))
	for _, t := range in {
		out = append(out, openai.ChatCompletionFunctionTool(shared.FunctionDefinitionParam{
			Name:        t.Name,
			Description: openai.String(t.Description),
			Parameters:  shared.FunctionParameters(t.InputSchema),
		}))
	}
	return out
}

func fromOpenAICompletion(name string, c *openai.ChatCompletion) (Response, error) {
	if len(c.Choices) == 0 {
		return Response{}, fmt.Errorf("%s: response has no choices", name)
	}
	ch := c.Choices[0]
	if ch.Message.Content == "" && len(ch.Message.ToolCalls) == 0 && ch.Message.Refusal != "" {
		return Response{}, fmt.Errorf("%s refused: %s", name, ch.Message.Refusal)
	}
	var uses []ToolUse
	for _, tc := range ch.Message.ToolCalls {
		args := tc.Function.Arguments
		if args == "" {
			args = "{}"
		}
		uses = append(uses, ToolUse{ID: tc.ID, Name: tc.Function.Name, Input: json.RawMessage(args)})
	}
	return Response{
		Text:       ch.Message.Content,
		ToolUses:   uses,
		StopReason: openAIStopReason(ch.FinishReason, len(uses) > 0),
	}, nil
}

func openAIStopReason(finish string, hasTools bool) string {
	switch {
	case hasTools || finish == "tool_calls":
		return "tool_use"
	case finish == "stop":
		return "end_turn"
	case finish == "length":
		return "max_tokens"
	}
	return finish
}
