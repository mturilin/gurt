// What: Tests for the Gemini provider's translation functions.
// Why: Gemini differs from the other providers in exactly the places
//      that break tool use: the model's own turn must be replayed as-is
//      (thought signatures), function responses are matched by name, and
//      call IDs are often absent.
// Design notes: Pure-function tests on toGeminiContents and
//      fromGeminiResponse; no network.

package llm

import (
	"encoding/json"
	"testing"

	"google.golang.org/genai"
)

func TestFromGeminiResponse_ToolCallsAndThoughts(t *testing.T) {
	content := &genai.Content{Role: genai.RoleModel, Parts: []*genai.Part{
		{Text: "thinking...", Thought: true},
		{Text: "Let me check."},
		{FunctionCall: &genai.FunctionCall{Name: "load_man_page", Args: map[string]any{"cmd": "ls"}}, ThoughtSignature: []byte("sig")},
		{FunctionCall: &genai.FunctionCall{Name: "load_man_page", Args: map[string]any{"cmd": "find"}}},
	}}
	resp, err := fromGeminiResponse(&genai.GenerateContentResponse{
		Candidates: []*genai.Candidate{{Content: content, FinishReason: genai.FinishReasonStop}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if resp.Text != "Let me check." {
		t.Errorf("text = %q (thought parts must be skipped)", resp.Text)
	}
	if resp.StopReason != "tool_use" {
		t.Errorf("stop = %q, want tool_use", resp.StopReason)
	}
	if len(resp.ToolUses) != 2 || resp.ToolUses[0].ID != "call_0" || resp.ToolUses[1].ID != "call_1" {
		t.Fatalf("tool uses = %+v, want synthetic IDs call_0, call_1", resp.ToolUses)
	}
	if string(resp.ToolUses[0].Input) != `{"cmd":"ls"}` {
		t.Errorf("input = %s", resp.ToolUses[0].Input)
	}
	if resp.Raw != content {
		t.Error("Raw must be the model's own content, for replay")
	}
}

func TestFromGeminiResponse_StopReasons(t *testing.T) {
	for fr, want := range map[genai.FinishReason]string{
		genai.FinishReasonStop:      "end_turn",
		genai.FinishReasonMaxTokens: "max_tokens",
		genai.FinishReasonSafety:    string(genai.FinishReasonSafety),
	} {
		resp, err := fromGeminiResponse(&genai.GenerateContentResponse{Candidates: []*genai.Candidate{{
			Content:      &genai.Content{Role: genai.RoleModel, Parts: []*genai.Part{{Text: "x"}}},
			FinishReason: fr,
		}}})
		if err != nil {
			t.Fatal(err)
		}
		if resp.StopReason != want {
			t.Errorf("%s: got %q, want %q", fr, resp.StopReason, want)
		}
	}
}

func TestFromGeminiResponse_Blocked(t *testing.T) {
	_, err := fromGeminiResponse(&genai.GenerateContentResponse{
		PromptFeedback: &genai.GenerateContentResponsePromptFeedback{BlockReason: genai.BlockedReasonSafety},
	})
	if err == nil {
		t.Fatal("want an error when the prompt is blocked")
	}
}

func TestToGeminiContents_ReplaysRawAndNamesResults(t *testing.T) {
	raw := &genai.Content{Role: genai.RoleModel, Parts: []*genai.Part{
		{FunctionCall: &genai.FunctionCall{Name: "load_man_page", Args: map[string]any{"cmd": "ls"}}, ThoughtSignature: []byte("sig")},
	}}
	out, err := toGeminiContents([]Message{
		{Role: RoleUser, Text: "q"},
		{Role: RoleAssistant, ToolUses: []ToolUse{{ID: "call_0", Name: "load_man_page", Input: json.RawMessage(`{"cmd":"ls"}`)}}, Raw: raw},
		{Role: RoleUser, ToolResults: []ToolResult{{ToolUseID: "call_0", Content: "no such page", IsError: true}}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(out) != 3 {
		t.Fatalf("got %d contents, want 3", len(out))
	}
	if out[1] != raw {
		t.Error("assistant turn with Raw must be replayed verbatim (thought signature)")
	}
	fr := out[2].Parts[0].FunctionResponse
	if fr == nil || fr.Name != "load_man_page" || fr.Response["error"] != "no such page" {
		t.Errorf("function response = %+v", fr)
	}
	if out[2].Role != genai.RoleUser {
		t.Errorf("tool results role = %q, want user", out[2].Role)
	}
}

func TestToGeminiContents_RebuildsWithoutRaw(t *testing.T) {
	out, err := toGeminiContents([]Message{
		{Role: RoleAssistant, Text: "hi", ToolUses: []ToolUse{{ID: "a", Name: "f", Input: json.RawMessage(`{"x":1}`)}}},
	})
	if err != nil {
		t.Fatal(err)
	}
	parts := out[0].Parts
	if out[0].Role != genai.RoleModel || len(parts) != 2 || parts[0].Text != "hi" ||
		parts[1].FunctionCall == nil || parts[1].FunctionCall.Args["x"] != float64(1) {
		t.Errorf("rebuilt content = %+v", out[0])
	}
}

func TestToGeminiContents_UnmatchedResult(t *testing.T) {
	_, err := toGeminiContents([]Message{
		{Role: RoleUser, ToolResults: []ToolResult{{ToolUseID: "nope", Content: "x"}}},
	})
	if err == nil {
		t.Fatal("want an error for a result with no matching call")
	}
}
