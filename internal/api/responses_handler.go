package api

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

	"github.com/kkwalking/chat-compatiable/internal/convert"
	"github.com/kkwalking/chat-compatiable/internal/provider"
	"github.com/kkwalking/chat-compatiable/internal/responses"
)

func (s *Server) handleResponses(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()

	var req responses.Request
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeAPIError(w, http.StatusBadRequest, "Invalid JSON request body", "invalid_request_error", "", "invalid_json")
		return
	}
	if req.Model == "" {
		writeAPIError(w, http.StatusBadRequest, "model is required", "invalid_request_error", "model", "missing_required_parameter")
		return
	}
	if req.PreviousResponse != "" {
		writeAPIError(w, http.StatusBadRequest, "previous_response_id is not supported yet", "invalid_request_error", "previous_response_id", "unsupported_parameter")
		return
	}

	upstream, model, err := s.router.Resolve(req.Model)
	if err != nil {
		writeAPIError(w, http.StatusNotFound, err.Error(), "invalid_request_error", "model", "model_not_found")
		return
	}
	if req.Stream && (!upstream.SupportsStream || !model.Capabilities.Stream) {
		writeAPIError(w, http.StatusBadRequest, "configured model does not support streaming", "invalid_request_error", "stream", "unsupported_parameter")
		return
	}

	chatReq, err := convert.ResponsesToChat(req, s.cfg, upstream, model)
	if err != nil {
		writeAPIError(w, http.StatusBadRequest, err.Error(), "invalid_request_error", "", "conversion_error")
		return
	}

	client := provider.NewClient(upstream)
	if req.Stream {
		s.handleResponseStream(w, r, client, chatReq, model)
		return
	}

	chatResp, err := client.CreateChatCompletion(r.Context(), chatReq)
	if err != nil {
		s.writeUpstreamError(w, err)
		return
	}

	resp := convert.ChatToResponses(chatResp, model, s.cfg.Compatibility.ExposeUpstreamModelName)
	writeJSON(w, http.StatusOK, resp)
}

func (s *Server) writeUpstreamError(w http.ResponseWriter, err error) {
	var upstreamErr provider.UpstreamError
	if errors.As(err, &upstreamErr) {
		status := http.StatusBadGateway
		errType := "server_error"
		code := "upstream_error"
		switch upstreamErr.StatusCode {
		case http.StatusUnauthorized, http.StatusForbidden:
			status = http.StatusUnauthorized
			errType = "authentication_error"
			code = "upstream_authentication_error"
		case http.StatusTooManyRequests:
			status = http.StatusTooManyRequests
			errType = "rate_limit_error"
			code = "upstream_rate_limit"
		}
		writeAPIError(w, status, fmt.Sprintf("Upstream provider error: %s", truncate(upstreamErr.Body, 512)), errType, "", code)
		return
	}
	writeAPIError(w, http.StatusBadGateway, err.Error(), "server_error", "", "upstream_error")
}

func truncate(value string, limit int) string {
	if len(value) <= limit {
		return value
	}
	return value[:limit]
}
