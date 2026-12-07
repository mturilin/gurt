// What: Tests for the OpenAI-compatible provider: a full tool-use round
//       trip against a fake Chat Completions server, and the request
//       fields that differ between OpenAI and the other providers.
// Why: The translation between gurt's neutral types and the Chat
//      Completions format is where tool calls silently break (lost IDs,
//      wrong message order, wrong token field).
// Design notes: httptest stands in for the API; each test inspects the
//      JSON body the SDK sent. The fake is a loopback http:// URL, which
//      also exercises the WithUnsafeAllowHTTP path that Ollama uses.
// Gotchas: The SDK retries on 5xx; the fake only ever returns 200.

package llm

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

// fakeChat serves one canned completion and records the request body.
func fakeChat(t *testing.T, reply string, got *map[string]any) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/chat/completions" {
			t.Errorf("path = %s, want /chat/completions", r.URL.Path)
		}
		if r.Header.Get("Authorization") != "Bearer test-key" {
			t.Errorf("Authorization = %q", r.Header.Get("Authorization"))
		}
		b, _ := io.ReadAll(r.Body)
		if err := json.Unmarshal(b, got); err != nil {
			t.Fatalf("request body: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, reply)
	}))
	t.Cleanup(srv.Close)
	return srv
}

func TestOpenAICompatible_ToolRoundTrip(t *testing.T) {
	var body map[string]any
	srv := fakeChat(t, `{"id":"x","object":"chat.completion","created":1,"model":"m",
		"choices":[{"index":0,"finish_reason":"tool_calls","message":{"role":"assistant","content":"",
		"tool_calls":[{"id":"call_9","type":"function","function":{"name":"load_man_page","arguments":""}}]}}]}`, &body)

	p := NewOpenAICompatible("groq", "test-key", srv.URL)
	resp, err := p.Complete(context.Background(), Request{
		Model:     "m",
		System:    "sys",
		MaxTokens: 100,
		Tools:     []Tool{{Name: "load_man_page", Description: "d", InputSchema: map[string]any{"type": "object"}}},
		Messages: []Message{
			{Role: RoleUser, Text: "q"},
			{Role: RoleAssistant, ToolUses: []ToolUse{{ID: "call_1", Name: "load_man_page", Input: json.RawMessage(`{"cmd":"ls"}`)}}},
			{Role: RoleUser, ToolResults: []ToolResult{{ToolUseID: "call_1", Content: "boom", IsError: true}}},
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	if resp.StopReason != "tool_use" || len(resp.ToolUses) != 1 {
		t.Fatalf("resp = %+v, want one tool use", resp)
	}
	if u := resp.ToolUses[0]; u.ID != "call_9" || u.Name != "load_man_page" || string(u.Input) != "{}" {
		t.Errorf("tool use = %+v (empty arguments must become {})", u)
	}

	if _, ok := body["max_tokens"]; !ok {
		t.Error("non-OpenAI provider must send max_tokens")
	}
	if _, ok := body["temperature"]; ok {
		t.Error("temperature sent although unset")
	}
	msgs := body["messages"].([]any)
	roles := []string{}
	for _, m := range msgs {
		roles = append(roles, m.(map[string]any)["role"].(string))
	}
	want := []string{"system", "user", "assistant", "tool"}
	if len(roles) != len(want) {
		t.Fatalf("roles = %v, want %v", roles, want)
	}
	for i := range want {
		if roles[i] != want[i] {
			t.Fatalf("roles = %v, want %v", roles, want)
		}
	}
	tool := msgs[3].(map[string]any)
	if tool["tool_call_id"] != "call_1" || tool["content"] != "error: boom" {
		t.Errorf("tool message = %v", tool)
	}
	call := msgs[2].(map[string]any)["tool_calls"].([]any)[0].(map[string]any)
	if call["id"] != "call_1" || call["function"].(map[string]any)["arguments"] != `{"cmd":"ls"}` {
		t.Errorf("assistant tool call = %v", call)
	}
}

func TestOpenAICompatible_OpenAIUsesMaxCompletionTokens(t *testing.T) {
	var body map[string]any
	srv := fakeChat(t, `{"id":"x","object":"chat.completion","created":1,"model":"m",
		"choices":[{"index":0,"finish_reason":"length","message":{"role":"assistant","content":"partial"}}]}`, &body)

	p := NewOpenAICompatible("openai", "test-key", srv.URL)
	resp, err := p.Complete(context.Background(), Request{
		Model: "m", MaxTokens: 50,
		Messages: []Message{{Role: RoleUser, Text: "q"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if resp.Text != "partial" || resp.StopReason != "max_tokens" {
		t.Errorf("resp = %+v", resp)
	}
	if _, ok := body["max_completion_tokens"]; !ok {
		t.Error("openai must send max_completion_tokens")
	}
	if _, ok := body["max_tokens"]; ok {
		t.Error("openai must not send max_tokens")
	}
}

func TestOpenAICompatible_Refusal(t *testing.T) {
	var body map[string]any
	srv := fakeChat(t, `{"id":"x","object":"chat.completion","created":1,"model":"m",
		"choices":[{"index":0,"finish_reason":"stop","message":{"role":"assistant","content":"","refusal":"no"}}]}`, &body)
	_, err := NewOpenAICompatible("openai", "test-key", srv.URL).Complete(context.Background(), Request{
		Model: "m", Messages: []Message{{Role: RoleUser, Text: "q"}},
	})
	if err == nil {
		t.Fatal("want an error for a refusal")
	}
}
