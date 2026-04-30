package api

import (
	"log/slog"
	"net/http"

	"github.com/kkwalking/chat-compatiable/internal/config"
	"github.com/kkwalking/chat-compatiable/internal/provider"
	"github.com/kkwalking/chat-compatiable/internal/store"
)

type Server struct {
	cfg    config.Config
	router *provider.Router
	logger *slog.Logger
	store  *store.Memory
	mux    *http.ServeMux
}

func NewServer(cfg config.Config, router *provider.Router, logger *slog.Logger) http.Handler {
	s := &Server{
		cfg:    cfg,
		router: router,
		logger: logger,
		store:  store.NewMemory(),
		mux:    http.NewServeMux(),
	}
	s.routes()
	return s.withAccessLog(s.mux)
}

func (s *Server) routes() {
	s.mux.HandleFunc("GET /healthz", s.handleHealth)
	s.mux.HandleFunc("GET /v1/models", s.handleModels)
	s.mux.HandleFunc("POST /v1/responses", s.handleResponses)
	s.mux.HandleFunc("GET /v1/responses/{response_id}", s.handleGetResponse)
}

func (s *Server) withAccessLog(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s.logger.Info("request", "method", r.Method, "path", r.URL.Path)
		next.ServeHTTP(w, r)
	})
}

func (s *Server) handleHealth(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}
