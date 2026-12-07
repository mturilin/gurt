// What: Google Gemini implementation of llm.Provider (Gemini API),
//       including tool use.
// Why: Gemini has its own request format; its OpenAI-compatible
//      endpoint drops Gemini-specific behaviour (thought signatures),
//      so gurt talks to it natively through the official genai SDK.
// Design notes: The model's own Content is returned as Response.Raw and
//      replayed verbatim on the next round (Message.Raw). Gemini 3+
//      models attach thought signatures to function-call parts and
//      reject a follow-up turn that drops them, so rebuilding the turn
//      from Text/ToolUses is only the fallback. Function responses need
//      the function's name, which gurt's ToolResult does not carry: it
//      is looked up from the assistant turn that made the call.
// Gotchas: The Gemini API often leaves FunctionCall.ID empty. gurt then
//      assigns "call_<n>" IDs so the tool loop can pair results with
//      calls; those IDs are not sent back (the replayed Raw content has
//      none, and responses are matched by name and order). Thought parts
//      are skipped when collecting the reply text.

package llm

import (
	"context"
	"encoding/json"
	"fmt"

	"google.golang.org/genai"
)

type Gemini struct {
	client *genai.Client
}

// NewGemini returns a Gemini API provider. apiKey "" lets the SDK read
// GOOGLE_API_KEY / GEMINI_API_KEY itself. baseURL "" keeps the default.
func NewGemini(ctx context.Context, apiKey, baseURL string) (*Gemini, error) {
	cc := &genai.ClientConfig{APIKey: apiKey, Backend: genai.BackendGeminiAPI}
	if baseURL != "" {
		cc.HTTPOptions.BaseURL = baseURL
	}
	c, err := genai.NewClient(ctx, cc)
	if err != nil {
		return nil, fmt.Errorf("gemini client: %w", err)
	}
	return &Gemini{client: c}, nil
}

func (g *Gemini) Complete(ctx context.Context, req Request) (Response, error) {
	contents, err := toGeminiContents(req.Messages)
	if err != nil {
		return Response{}, err
	}
	cfg := &genai.GenerateContentConfig{}
	if req.System != "" {
		cfg.SystemInstruction = genai.NewContentFromText(req.System, genai.RoleUser)
	}
	if req.MaxTokens > 0 {
		cfg.MaxOutputTokens = int32(req.MaxTokens)
	}
	if req.Temperature > 0 {
		t := float32(req.Temperature)
		cfg.Temperature = &t
	}
	if len(req.Tools) > 0 {
		cfg.Tools = toGeminiTools(req.Tools)
	}

	resp, err := g.client.Models.GenerateContent(ctx, req.Model, contents, cfg)
	if err != nil {
		return Response{}, fmt.Errorf("gemini call: %w", err)
	}
	return fromGeminiResponse(resp)
}

func toGeminiContents(in []Message) ([]*genai.Content, error) {
	out := make([]*genai.Content, 0, len(in))
	names := map[string]string{} // tool-use ID -> function name
	for _, m := range in {
		for _, tu := range m.ToolUses {
			names[tu.ID] = tu.Name
		}
		switch m.Role {
		case RoleAssistant:
			if raw, ok := m.Raw.(*genai.Content); ok && raw != nil {
				out = append(out, raw)
				continue
			}
			var parts []*genai.Part
			if m.Text != "" {
				parts = append(parts, genai.NewPartFromText(m.Text))
			}
			for _, tu := range m.ToolUses {
				args := map[string]any{}
				if len(tu.Input) > 0 {
					if err := json.Unmarshal(tu.Input, &args); err != nil {
						return nil, fmt.Errorf("gemini: tool %s input: %w", tu.Name, err)
					}
				}
				parts = append(parts, genai.NewPartFromFunctionCall(tu.Name, args))
			}
			if len(parts) == 0 {
				return nil, fmt.Errorf("gemini: assistant message is empty")
			}
			out = append(out, genai.NewContentFromParts(parts, genai.RoleModel))
		case RoleUser:
			var parts []*genai.Part
			for _, tr := range m.ToolResults {
				name, ok := names[tr.ToolUseID]
				if !ok {
					return nil, fmt.Errorf("gemini: tool result %q has no matching call", tr.ToolUseID)
				}
				key := "output"
				if tr.IsError {
					key = "error"
				}
				parts = append(parts, genai.NewPartFromFunctionResponse(name, map[string]any{key: tr.Content}))
			}
			if m.Text != "" {
				parts = append(parts, genai.NewPartFromText(m.Text))
			}
			if len(parts) == 0 {
				return nil, fmt.Errorf("gemini: user message is empty")
			}
			out = append(out, genai.NewContentFromParts(parts, genai.RoleUser))
		default:
			return nil, fmt.Errorf("gemini: unsupported role %q", m.Role)
		}
	}
	return out, nil
}

func toGeminiTools(in []Tool) []*genai.Tool {
	decls := make([]*genai.FunctionDeclaration, 0, len(in))
	for _, t := range in {
		decls = append(decls, &genai.FunctionDeclaration{
			Name:                 t.Name,
			Description:          t.Description,
			ParametersJsonSchema: t.InputSchema,
		})
	}
	return []*genai.Tool{{FunctionDeclarations: decls}}
}

func fromGeminiResponse(r *genai.GenerateContentResponse) (Response, error) {
	if len(r.Candidates) == 0 || r.Candidates[0].Content == nil {
		reason := "no candidates"
		if r.PromptFeedback != nil && r.PromptFeedback.BlockReason != "" {
			reason = "prompt blocked: " + string(r.PromptFeedback.BlockReason)
		}
		return Response{}, fmt.Errorf("gemini: %s", reason)
	}
	cand := r.Candidates[0]
	var text string
	var uses []ToolUse
	for _, p := range cand.Content.Parts {
		switch {
		case p.FunctionCall != nil:
			input, err := json.Marshal(p.FunctionCall.Args)
			if err != nil {
				return Response{}, fmt.Errorf("gemini: tool %s args: %w", p.FunctionCall.Name, err)
			}
			id := p.FunctionCall.ID
			if id == "" {
				id = fmt.Sprintf("call_%d", len(uses))
			}
			uses = append(uses, ToolUse{ID: id, Name: p.FunctionCall.Name, Input: input})
		case p.Text != "" && !p.Thought:
			text += p.Text
		}
	}
	return Response{
		Text:       text,
		ToolUses:   uses,
		StopReason: geminiStopReason(cand.FinishReason, len(uses) > 0),
		Raw:        cand.Content,
	}, nil
}

func geminiStopReason(fr genai.FinishReason, hasTools bool) string {
	switch {
	case hasTools:
		return "tool_use"
	case fr == genai.FinishReasonStop:
		return "end_turn"
	case fr == genai.FinishReasonMaxTokens:
		return "max_tokens"
	}
	return string(fr)
}
