package api

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/kkwalking/chat-compatiable/internal/chatcompat"
	"github.com/kkwalking/chat-compatiable/internal/config"
	"github.com/kkwalking/chat-compatiable/internal/provider"
)

func TestHandleResponses(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/chat/completions" {
			t.Fatalf("unexpected upstream path: %s", r.URL.Path)
		}
		var req chatcompat.Request
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Fatalf("decode upstream request: %v", err)
		}
		if req.Model != "deepseek-chat" {
			t.Fatalf("upstream model = %q, want deepseek-chat", req.Model)
		}
		if len(req.Messages) != 2 || req.Messages[0].Role != "system" || req.Messages[1].Role != "user" {
			t.Fatalf("unexpected upstream messages: %#v", req.Messages)
		}
		writeJSON(w, http.StatusOK, chatcompat.Response{
			ID:      "chatcmpl_test",
			Object:  "chat.completion",
			Created: 123,
			Model:   "deepseek-chat",
			Choices: []chatcompat.Choice{
				{
					Index:   0,
					Message: chatcompat.Message{Role: "assistant", Content: "Hello from upstream"},
				},
			},
			Usage: &chatcompat.Usage{PromptTokens: 2, CompletionTokens: 3, TotalTokens: 5},
		})
	}))
	defer upstream.Close()

	cfg := testServerConfig(upstream.URL)
	handler := NewServer(cfg, provider.NewRouter(cfg), slog.Default())

	req := httptest.NewRequest(http.MethodPost, "/v1/responses", strings.NewReader(`{
		"model": "codex-deepseek",
		"instructions": "You are helpful.",
		"input": "Hello"
	}`))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}
	var body struct {
		ID     string `json:"id"`
		Object string `json:"object"`
		Status string `json:"status"`
		Model  string `json:"model"`
		Output []struct {
			Type    string `json:"type"`
			Content []struct {
				Type string `json:"type"`
				Text string `json:"text"`
			} `json:"content"`
		} `json:"output"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if body.Object != "response" || body.Status != "completed" || body.Model != "codex-deepseek" {
		t.Fatalf("unexpected response metadata: %#v", body)
	}
	if got := body.Output[0].Content[0].Text; got != "Hello from upstream" {
		t.Fatalf("output text = %q, want Hello from upstream", got)
	}

	getReq := httptest.NewRequest(http.MethodGet, "/v1/responses/"+body.ID, nil)
	getRec := httptest.NewRecorder()
	handler.ServeHTTP(getRec, getReq)
	if getRec.Code != http.StatusOK {
		t.Fatalf("get response status = %d, body = %s", getRec.Code, getRec.Body.String())
	}
}

func TestHandleResponsesWithPreviousResponseID(t *testing.T) {
	var calls int
	var secondMessages []chatcompat.Message
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		var req chatcompat.Request
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Fatalf("decode upstream request: %v", err)
		}
		if calls == 2 {
			secondMessages = append([]chatcompat.Message(nil), req.Messages...)
		}
		writeJSON(w, http.StatusOK, chatcompat.Response{
			ID:      "chatcmpl_test",
			Object:  "chat.completion",
			Created: 123,
			Model:   "deepseek-chat",
			Choices: []chatcompat.Choice{
				{
					Index:   0,
					Message: chatcompat.Message{Role: "assistant", Content: "answer"},
				},
			},
		})
	}))
	defer upstream.Close()

	cfg := testServerConfig(upstream.URL)
	handler := NewServer(cfg, provider.NewRouter(cfg), slog.Default())

	firstID := createTestResponse(t, handler, `{"model":"codex-deepseek","input":"first"}`)
	_ = createTestResponse(t, handler, `{"model":"codex-deepseek","previous_response_id":"`+firstID+`","input":"second"}`)

	if calls != 2 {
		t.Fatalf("upstream calls = %d, want 2", calls)
	}
	if len(secondMessages) != 3 {
		t.Fatalf("second request messages length = %d, want 3: %#v", len(secondMessages), secondMessages)
	}
	if secondMessages[0].Role != "user" || secondMessages[0].Content != "first" {
		t.Fatalf("missing previous user message: %#v", secondMessages)
	}
	if secondMessages[1].Role != "assistant" || secondMessages[1].Content != "answer" {
		t.Fatalf("missing previous assistant message: %#v", secondMessages)
	}
	if secondMessages[2].Role != "user" || secondMessages[2].Content != "second" {
		t.Fatalf("missing current user message: %#v", secondMessages)
	}
}

func createTestResponse(t *testing.T, handler http.Handler, body string) string {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, "/v1/responses", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}
	var parsed struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &parsed); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if parsed.ID == "" {
		t.Fatal("response id is empty")
	}
	return parsed.ID
}

func testServerConfig(baseURL string) config.Config {
	return config.Config{
		Providers: []config.Provider{
			{
				ID:             "deepseek",
				BaseURL:        baseURL,
				TimeoutSeconds: 10,
				SupportsStream: true,
				SupportsTools:  true,
			},
		},
		Models: []config.Model{
			{
				PublicName:    "codex-deepseek",
				ProviderID:    "deepseek",
				UpstreamModel: "deepseek-chat",
				Enabled:       true,
				Capabilities: config.Capabilities{
					Text:   true,
					Stream: true,
					Tools:  true,
				},
			},
		},
		Compatibility: config.Compatibility{
			InstructionsRole: "system",
		},
	}
}
