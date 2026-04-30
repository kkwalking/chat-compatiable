package provider

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/kkwalking/chat-compatiable/internal/chatcompat"
	"github.com/kkwalking/chat-compatiable/internal/config"
)

type Client struct {
	provider config.Provider
	http     *http.Client
}

func NewClient(provider config.Provider) *Client {
	return &Client{
		provider: provider,
		http: &http.Client{
			Timeout: provider.Timeout(),
		},
	}
}

func (c *Client) CreateChatCompletion(ctx context.Context, req chatcompat.Request) (chatcompat.Response, error) {
	var body bytes.Buffer
	if err := json.NewEncoder(&body).Encode(req); err != nil {
		return chatcompat.Response{}, err
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, c.provider.BaseURL+"/v1/chat/completions", &body)
	if err != nil {
		return chatcompat.Response{}, err
	}
	httpReq.Header.Set("Content-Type", "application/json")
	if key := c.provider.APIKeyValue(); key != "" {
		httpReq.Header.Set("Authorization", "Bearer "+key)
	}
	for key, value := range c.provider.DefaultHeaders {
		httpReq.Header.Set(key, value)
	}

	resp, err := c.http.Do(httpReq)
	if err != nil {
		return chatcompat.Response{}, err
	}
	defer resp.Body.Close()

	data, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return chatcompat.Response{}, err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return chatcompat.Response{}, UpstreamError{
			StatusCode: resp.StatusCode,
			Body:       string(data),
		}
	}

	var chatResp chatcompat.Response
	if err := json.Unmarshal(data, &chatResp); err != nil {
		return chatcompat.Response{}, fmt.Errorf("decode upstream response: %w", err)
	}
	return chatResp, nil
}

func (c *Client) StreamChatCompletion(ctx context.Context, req chatcompat.Request) (*Stream, error) {
	var body bytes.Buffer
	if err := json.NewEncoder(&body).Encode(req); err != nil {
		return nil, err
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, c.provider.BaseURL+"/v1/chat/completions", &body)
	if err != nil {
		return nil, err
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Accept", "text/event-stream")
	if key := c.provider.APIKeyValue(); key != "" {
		httpReq.Header.Set("Authorization", "Bearer "+key)
	}
	for key, value := range c.provider.DefaultHeaders {
		httpReq.Header.Set(key, value)
	}

	resp, err := c.http.Do(httpReq)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		defer resp.Body.Close()
		data, _ := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
		return nil, UpstreamError{
			StatusCode: resp.StatusCode,
			Body:       string(data),
		}
	}
	return (&Stream{
		body:    resp.Body,
		scanner: bufio.NewScanner(resp.Body),
	}).withBuffer(), nil
}

type UpstreamError struct {
	StatusCode int
	Body       string
}

func (e UpstreamError) Error() string {
	return fmt.Sprintf("upstream returned status %d", e.StatusCode)
}

type Stream struct {
	body    io.ReadCloser
	scanner *bufio.Scanner
}

func (s *Stream) withBuffer() *Stream {
	s.scanner.Buffer(make([]byte, 0, 64*1024), 4*1024*1024)
	return s
}

func (s *Stream) Close() error {
	return s.body.Close()
}

func (s *Stream) Next() (chatcompat.StreamChunk, bool, error) {
	for s.scanner.Scan() {
		line := s.scanner.Text()
		if line == "" || len(line) < len("data:") || line[:len("data:")] != "data:" {
			continue
		}
		data := bytes.TrimSpace([]byte(line[len("data:"):]))
		if bytes.Equal(data, []byte("[DONE]")) {
			return chatcompat.StreamChunk{}, false, nil
		}
		var chunk chatcompat.StreamChunk
		if err := json.Unmarshal(data, &chunk); err != nil {
			return chatcompat.StreamChunk{}, false, fmt.Errorf("decode upstream stream chunk: %w", err)
		}
		return chunk, true, nil
	}
	if err := s.scanner.Err(); err != nil {
		return chatcompat.StreamChunk{}, false, err
	}
	return chatcompat.StreamChunk{}, false, nil
}
