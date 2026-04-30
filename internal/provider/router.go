package provider

import (
	"fmt"

	"github.com/kkwalking/chat-compatiable/internal/config"
)

type Router struct {
	cfg       config.Config
	providers map[string]config.Provider
	models    map[string]config.Model
}

func NewRouter(cfg config.Config) *Router {
	providers := make(map[string]config.Provider, len(cfg.Providers))
	for _, provider := range cfg.Providers {
		providers[provider.ID] = provider
	}
	models := make(map[string]config.Model, len(cfg.Models))
	for _, model := range cfg.Models {
		if model.Enabled {
			models[model.PublicName] = model
		}
	}
	return &Router{cfg: cfg, providers: providers, models: models}
}

func (r *Router) Resolve(modelName string) (config.Provider, config.Model, error) {
	model, ok := r.models[modelName]
	if !ok {
		return config.Provider{}, config.Model{}, fmt.Errorf("unknown model: %s", modelName)
	}
	provider, ok := r.providers[model.ProviderID]
	if !ok {
		return config.Provider{}, config.Model{}, fmt.Errorf("unknown provider: %s", model.ProviderID)
	}
	return provider, model, nil
}
