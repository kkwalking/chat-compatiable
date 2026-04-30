package convert

import (
	"fmt"
	"time"

	"github.com/kkwalking/chat-compatiable/internal/chatcompat"
	"github.com/kkwalking/chat-compatiable/internal/config"
	"github.com/kkwalking/chat-compatiable/internal/responses"
)

func ChatToResponses(chatResp chatcompat.Response, model config.Model, exposeUpstreamModel bool) responses.Response {
	output := make([]responses.OutputItem, 0, len(chatResp.Choices))
	for _, choice := range chatResp.Choices {
		msg := choice.Message
		if len(msg.ToolCalls) > 0 {
			for _, call := range msg.ToolCalls {
				output = append(output, responses.OutputItem{
					ID:        makeID("fc"),
					Type:      "function_call",
					Status:    "completed",
					CallID:    call.ID,
					Name:      call.Function.Name,
					Arguments: call.Function.Arguments,
				})
			}
			continue
		}

		output = append(output, responses.OutputItem{
			ID:     makeID("msg"),
			Type:   "message",
			Status: "completed",
			Role:   "assistant",
			Content: []responses.ContentPart{
				{
					Type:        "output_text",
					Text:        stringifyContent(msg.Content),
					Annotations: []any{},
				},
			},
		})
	}

	modelName := model.PublicName
	if exposeUpstreamModel {
		modelName = chatResp.Model
	}

	resp := responses.Response{
		ID:        makeID("resp"),
		Object:    "response",
		CreatedAt: createdAt(chatResp.Created),
		Status:    "completed",
		Model:     modelName,
		Output:    output,
	}
	if chatResp.Usage != nil {
		resp.Usage = &responses.Usage{
			InputTokens:  chatResp.Usage.PromptTokens,
			OutputTokens: chatResp.Usage.CompletionTokens,
			TotalTokens:  chatResp.Usage.TotalTokens,
		}
	}
	return resp
}

func stringifyContent(content any) string {
	switch value := content.(type) {
	case nil:
		return ""
	case string:
		return value
	default:
		return fmt.Sprint(value)
	}
}

func createdAt(value int64) int64 {
	if value > 0 {
		return value
	}
	return time.Now().Unix()
}

func makeID(prefix string) string {
	return fmt.Sprintf("%s_%d", prefix, time.Now().UnixNano())
}
