package convert

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/kkwalking/chat-compatiable/internal/chatcompat"
	"github.com/kkwalking/chat-compatiable/internal/config"
	"github.com/kkwalking/chat-compatiable/internal/responses"
)

type RequestContext struct {
	PublicModel string
	Provider    config.Provider
	Model       config.Model
}

func ResponsesToChat(req responses.Request, cfg config.Config, provider config.Provider, model config.Model) (chatcompat.Request, error) {
	messages, err := inputToMessages(req.Input)
	if err != nil {
		return chatcompat.Request{}, err
	}
	if req.Instructions != "" {
		role := cfg.Compatibility.InstructionsRole
		if role == "" || role == "developer" {
			role = "system"
		}
		messages = append([]chatcompat.Message{{Role: role, Content: req.Instructions}}, messages...)
	}
	if len(messages) == 0 {
		return chatcompat.Request{}, errors.New("input is required")
	}

	tools, err := toolsToChat(req.Tools)
	if err != nil {
		return chatcompat.Request{}, err
	}
	if len(tools) > 0 && (!provider.SupportsTools || !model.Capabilities.Tools) {
		return chatcompat.Request{}, errors.New("configured model does not support tools")
	}

	chatReq := chatcompat.Request{
		Model:             model.UpstreamModel,
		Messages:          messages,
		Stream:            req.Stream,
		MaxTokens:         req.MaxOutputTokens,
		Temperature:       req.Temperature,
		TopP:              req.TopP,
		Tools:             tools,
		ToolChoice:        req.ToolChoice,
		ParallelToolCalls: req.ParallelToolCalls,
	}

	if req.Text != nil && len(req.Text.Format) > 0 && !isJSONNull(req.Text.Format) {
		if !provider.SupportsJSON || !model.Capabilities.JSONSchema {
			return chatcompat.Request{}, errors.New("configured model does not support structured output")
		}
		var format any
		if err := json.Unmarshal(req.Text.Format, &format); err != nil {
			return chatcompat.Request{}, fmt.Errorf("invalid text.format: %w", err)
		}
		chatReq.ResponseFormat = format
	}

	return chatReq, nil
}

func inputToMessages(raw json.RawMessage) ([]chatcompat.Message, error) {
	if len(raw) == 0 || isJSONNull(raw) {
		return nil, errors.New("input is required")
	}

	var text string
	if err := json.Unmarshal(raw, &text); err == nil {
		return []chatcompat.Message{{Role: "user", Content: text}}, nil
	}

	var items []inputItem
	if err := json.Unmarshal(raw, &items); err != nil {
		return nil, fmt.Errorf("input must be a string or array: %w", err)
	}

	messages := make([]chatcompat.Message, 0, len(items))
	for _, item := range items {
		switch item.Type {
		case "message", "":
			role := item.Role
			if role == "" {
				role = "user"
			}
			content, err := contentToString(item.Content)
			if err != nil {
				return nil, err
			}
			messages = append(messages, chatcompat.Message{Role: normalizeRole(role), Content: content})
		case "function_call_output":
			if item.CallID == "" {
				return nil, errors.New("function_call_output.call_id is required")
			}
			messages = append(messages, chatcompat.Message{
				Role:       "tool",
				ToolCallID: item.CallID,
				Content:    item.Output,
			})
		default:
			return nil, fmt.Errorf("unsupported input item type: %s", item.Type)
		}
	}
	return messages, nil
}

type inputItem struct {
	Type    string          `json:"type"`
	Role    string          `json:"role,omitempty"`
	Content json.RawMessage `json:"content,omitempty"`
	CallID  string          `json:"call_id,omitempty"`
	Output  string          `json:"output,omitempty"`
}

type contentPart struct {
	Type string `json:"type"`
	Text string `json:"text,omitempty"`
}

func contentToString(raw json.RawMessage) (string, error) {
	if len(raw) == 0 || isJSONNull(raw) {
		return "", nil
	}
	var text string
	if err := json.Unmarshal(raw, &text); err == nil {
		return text, nil
	}
	var parts []contentPart
	if err := json.Unmarshal(raw, &parts); err != nil {
		return "", fmt.Errorf("message content must be string or content array: %w", err)
	}
	var buf bytes.Buffer
	for _, part := range parts {
		switch part.Type {
		case "input_text", "output_text", "text":
			buf.WriteString(part.Text)
		default:
			return "", fmt.Errorf("unsupported content part type: %s", part.Type)
		}
	}
	return buf.String(), nil
}

func toolsToChat(tools []responses.Tool) ([]chatcompat.Tool, error) {
	chatTools := make([]chatcompat.Tool, 0, len(tools))
	for _, tool := range tools {
		if tool.Type != "function" {
			return nil, fmt.Errorf("unsupported tool type: %s", tool.Type)
		}
		if tool.Name == "" {
			return nil, errors.New("function tool name is required")
		}
		chatTools = append(chatTools, chatcompat.Tool{
			Type: "function",
			Function: chatcompat.FunctionTool{
				Name:        tool.Name,
				Description: tool.Description,
				Parameters:  tool.Parameters,
			},
		})
	}
	return chatTools, nil
}

func normalizeRole(role string) string {
	if role == "developer" {
		return "system"
	}
	return role
}

func isJSONNull(raw json.RawMessage) bool {
	return bytes.Equal(bytes.TrimSpace(raw), []byte("null"))
}
