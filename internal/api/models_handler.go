package api

import (
	"net/http"
	"time"
)

type modelsResponse struct {
	Object string      `json:"object"`
	Data   []modelItem `json:"data"`
}

type modelItem struct {
	ID      string `json:"id"`
	Object  string `json:"object"`
	Created int64  `json:"created"`
	OwnedBy string `json:"owned_by"`
}

func (s *Server) handleModels(w http.ResponseWriter, _ *http.Request) {
	now := time.Now().Unix()
	data := make([]modelItem, 0, len(s.cfg.EnabledModels()))
	for _, model := range s.cfg.EnabledModels() {
		data = append(data, modelItem{
			ID:      model.PublicName,
			Object:  "model",
			Created: now,
			OwnedBy: "chat-compatiable",
		})
	}
	writeJSON(w, http.StatusOK, modelsResponse{
		Object: "list",
		Data:   data,
	})
}
