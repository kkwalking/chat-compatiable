package convert

import (
	"encoding/json"
	"testing"

	"github.com/kkwalking/chat-compatiable/internal/config"
	"github.com/kkwalking/chat-compatiable/internal/responses"
)

func TestResponsesToChatStringInput(t *testing.T) {
	cfg, provider, model := testConfig()
	req := responses.Request{
		Model:        "codex-deepseek",
		Input:        json.RawMessage(`"Hello"`),
		Instructions: "You are helpful.",
	}

	chatReq, err := ResponsesToChat(req, cfg, provider, model)
	if err != nil {
		t.Fatalf("ResponsesToChat returned error: %v", err)
	}

	if chatReq.Model != "deepseek-chat" {
		t.Fatalf("model = %q, want deepseek-chat", chatReq.Model)
	}
	if len(chatReq.Messages) != 2 {
		t.Fatalf("messages length = %d, want 2", len(chatReq.Messages))
	}
	if chatReq.Messages[0].Role != "system" || chatReq.Messages[0].Content != "You are helpful." {
		t.Fatalf("unexpected instructions message: %#v", chatReq.Messages[0])
	}
	if chatReq.Messages[1].Role != "user" || chatReq.Messages[1].Content != "Hello" {
		t.Fatalf("unexpected user message: %#v", chatReq.Messages[1])
	}
}

func TestResponsesToChatMessageItems(t *testing.T) {
	cfg, provider, model := testConfig()
	req := responses.Request{
		Model: "codex-deepseek",
		Input: json.RawMessage(`[
			{"type":"message","role":"developer","content":"Prefer concise answers."},
			{"type":"message","role":"user","content":[{"type":"input_text","text":"Hi"}]},
			{"type":"function_call_output","call_id":"call_1","output":"sunny"}
		]`),
	}

	chatReq, err := ResponsesToChat(req, cfg, provider, model)
	if err != nil {
		t.Fatalf("ResponsesToChat returned error: %v", err)
	}

	if got := chatReq.Messages[0].Role; got != "system" {
		t.Fatalf("developer role normalized to %q, want system", got)
	}
	if got := chatReq.Messages[1].Content; got != "Hi" {
		t.Fatalf("content = %q, want Hi", got)
	}
	if got := chatReq.Messages[2].ToolCallID; got != "call_1" {
		t.Fatalf("tool_call_id = %q, want call_1", got)
	}
}

func TestResponsesToChatTools(t *testing.T) {
	cfg, provider, model := testConfig()
	req := responses.Request{
		Model: "codex-deepseek",
		Input: json.RawMessage(`"Weather?"`),
		Tools: []responses.Tool{
			{
				Type:        "function",
				Name:        "get_weather",
				Description: "Get weather",
				Parameters:  json.RawMessage(`{"type":"object"}`),
			},
		},
	}

	chatReq, err := ResponsesToChat(req, cfg, provider, model)
	if err != nil {
		t.Fatalf("ResponsesToChat returned error: %v", err)
	}
	if len(chatReq.Tools) != 1 {
		t.Fatalf("tools length = %d, want 1", len(chatReq.Tools))
	}
	if got := chatReq.Tools[0].Function.Name; got != "get_weather" {
		t.Fatalf("tool name = %q, want get_weather", got)
	}
}

func TestResponsesToChatRejectsUnsupportedTool(t *testing.T) {
	cfg, provider, model := testConfig()
	req := responses.Request{
		Model: "codex-deepseek",
		Input: json.RawMessage(`"Search"`),
		Tools: []responses.Tool{{Type: "web_search"}},
	}

	_, err := ResponsesToChat(req, cfg, provider, model)
	if err == nil {
		t.Fatal("expected unsupported tool error")
	}
}

func testConfig() (config.Config, config.Provider, config.Model) {
	provider := config.Provider{
		ID:             "deepseek",
		BaseURL:        "https://api.deepseek.com",
		SupportsStream: true,
		SupportsTools:  true,
	}
	model := config.Model{
		PublicName:    "codex-deepseek",
		ProviderID:    "deepseek",
		UpstreamModel: "deepseek-chat",
		Enabled:       true,
		Capabilities: config.Capabilities{
			Text:   true,
			Stream: true,
			Tools:  true,
		},
	}
	cfg := config.Config{
		Providers: []config.Provider{provider},
		Models:    []config.Model{model},
		Compatibility: config.Compatibility{
			InstructionsRole: "system",
		},
	}
	return cfg, provider, model
}
