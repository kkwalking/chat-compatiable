package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/kkwalking/chat-compatiable/internal/chatcompat"
	"github.com/kkwalking/chat-compatiable/internal/config"
	"github.com/kkwalking/chat-compatiable/internal/provider"
	"github.com/kkwalking/chat-compatiable/internal/responses"
	"github.com/kkwalking/chat-compatiable/internal/store"
)

func (s *Server) handleResponseStream(w http.ResponseWriter, r *http.Request, client *provider.Client, chatReq chatcompat.Request, model config.Model) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		writeAPIError(w, http.StatusInternalServerError, "streaming is not supported by this server", "server_error", "", "streaming_not_supported")
		return
	}

	stream, err := client.StreamChatCompletion(r.Context(), chatReq)
	if err != nil {
		s.writeUpstreamError(w, err)
		return
	}
	defer stream.Close()

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.WriteHeader(http.StatusOK)

	responseID := convertID("resp")
	messageID := convertID("msg")
	createdAt := time.Now().Unix()
	writeSSE(w, flusher, "response.created", map[string]any{
		"type": "response.created",
		"response": map[string]any{
			"id":         responseID,
			"object":     "response",
			"created_at": createdAt,
			"status":     "in_progress",
			"model":      model.PublicName,
			"output":     []any{},
		},
	})
	writeSSE(w, flusher, "response.output_item.added", map[string]any{
		"type":         "response.output_item.added",
		"output_index": 0,
		"item": map[string]any{
			"id":      messageID,
			"type":    "message",
			"status":  "in_progress",
			"role":    "assistant",
			"content": []any{},
		},
	})
	writeSSE(w, flusher, "response.content_part.added", map[string]any{
		"type":          "response.content_part.added",
		"output_index":  0,
		"content_index": 0,
		"part": map[string]any{
			"type":        "output_text",
			"text":        "",
			"annotations": []any{},
		},
	})

	var fullText string
	for {
		chunk, ok, err := stream.Next()
		if err != nil {
			writeSSE(w, flusher, "error", map[string]any{
				"type":    "error",
				"message": err.Error(),
				"code":    "upstream_stream_error",
			})
			return
		}
		if !ok {
			break
		}
		for _, choice := range chunk.Choices {
			if choice.Delta.Content == "" {
				continue
			}
			fullText += choice.Delta.Content
			writeSSE(w, flusher, "response.output_text.delta", map[string]any{
				"type":          "response.output_text.delta",
				"output_index":  0,
				"content_index": 0,
				"delta":         choice.Delta.Content,
			})
		}
	}

	writeSSE(w, flusher, "response.output_text.done", map[string]any{
		"type":          "response.output_text.done",
		"output_index":  0,
		"content_index": 0,
		"text":          fullText,
	})
	writeSSE(w, flusher, "response.content_part.done", map[string]any{
		"type":          "response.content_part.done",
		"output_index":  0,
		"content_index": 0,
		"part": map[string]any{
			"type":        "output_text",
			"text":        fullText,
			"annotations": []any{},
		},
	})
	writeSSE(w, flusher, "response.output_item.done", map[string]any{
		"type":         "response.output_item.done",
		"output_index": 0,
		"item": map[string]any{
			"id":     messageID,
			"type":   "message",
			"status": "completed",
			"role":   "assistant",
			"content": []any{
				map[string]any{
					"type":        "output_text",
					"text":        fullText,
					"annotations": []any{},
				},
			},
		},
	})
	response := responses.Response{
		ID:        responseID,
		Object:    "response",
		CreatedAt: createdAt,
		Status:    "completed",
		Model:     model.PublicName,
		Output: []responses.OutputItem{
			{
				ID:     messageID,
				Type:   "message",
				Status: "completed",
				Role:   "assistant",
				Content: []responses.ContentPart{
					{
						Type:        "output_text",
						Text:        fullText,
						Annotations: []any{},
					},
				},
			},
		},
	}
	s.store.Save(store.Entry{
		Response: response,
		Messages: append(chatReq.Messages, chatcompat.Message{
			Role:    "assistant",
			Content: fullText,
		}),
	})
	writeSSE(w, flusher, "response.completed", map[string]any{
		"type":     "response.completed",
		"response": response,
	})
}

func writeSSE(w http.ResponseWriter, flusher http.Flusher, event string, value any) {
	data, err := json.Marshal(value)
	if err != nil {
		return
	}
	_, _ = fmt.Fprintf(w, "event: %s\n", event)
	_, _ = fmt.Fprintf(w, "data: %s\n\n", data)
	flusher.Flush()
}

func convertID(prefix string) string {
	return fmt.Sprintf("%s_%d", prefix, time.Now().UnixNano())
}
