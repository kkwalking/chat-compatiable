package convert

import (
	"testing"

	"github.com/kkwalking/chat-compatiable/internal/chatcompat"
	"github.com/kkwalking/chat-compatiable/internal/config"
)

func TestChatToResponsesText(t *testing.T) {
	model := config.Model{PublicName: "codex-deepseek"}
	chatResp := chatcompat.Response{
		Created: 123,
		Model:   "deepseek-chat",
		Choices: []chatcompat.Choice{
			{
				Message: chatcompat.Message{Role: "assistant", Content: "Hello"},
			},
		},
		Usage: &chatcompat.Usage{PromptTokens: 1, CompletionTokens: 2, TotalTokens: 3},
	}

	resp := ChatToResponses(chatResp, model, false)
	if resp.Object != "response" || resp.Status != "completed" {
		t.Fatalf("unexpected response metadata: %#v", resp)
	}
	if resp.Model != "codex-deepseek" {
		t.Fatalf("model = %q, want codex-deepseek", resp.Model)
	}
	if got := resp.Output[0].Content[0].Text; got != "Hello" {
		t.Fatalf("output text = %q, want Hello", got)
	}
	if resp.Usage == nil || resp.Usage.TotalTokens != 3 {
		t.Fatalf("unexpected usage: %#v", resp.Usage)
	}
}

func TestChatToResponsesToolCall(t *testing.T) {
	model := config.Model{PublicName: "codex-deepseek"}
	chatResp := chatcompat.Response{
		Choices: []chatcompat.Choice{
			{
				Message: chatcompat.Message{
					ToolCalls: []chatcompat.ToolCall{
						{
							ID:   "call_1",
							Type: "function",
							Function: chatcompat.ToolCallFunction{
								Name:      "get_weather",
								Arguments: `{"location":"Shanghai"}`,
							},
						},
					},
				},
			},
		},
	}

	resp := ChatToResponses(chatResp, model, false)
	if len(resp.Output) != 1 {
		t.Fatalf("output length = %d, want 1", len(resp.Output))
	}
	item := resp.Output[0]
	if item.Type != "function_call" || item.CallID != "call_1" || item.Name != "get_weather" {
		t.Fatalf("unexpected function_call item: %#v", item)
	}
}
