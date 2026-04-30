package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"
)

type Config struct {
	Providers     []Provider    `json:"providers"`
	Models        []Model       `json:"models"`
	Compatibility Compatibility `json:"compatibility"`
}

type Provider struct {
	ID             string            `json:"id"`
	Name           string            `json:"name"`
	BaseURL        string            `json:"base_url"`
	APIKey         string            `json:"api_key,omitempty"`
	APIKeyEnv      string            `json:"api_key_env,omitempty"`
	DefaultHeaders map[string]string `json:"default_headers,omitempty"`
	TimeoutSeconds int               `json:"timeout_seconds"`
	SupportsStream bool              `json:"supports_stream"`
	SupportsTools  bool              `json:"supports_tools"`
	SupportsJSON   bool              `json:"supports_json_schema"`
}

type Model struct {
	PublicName    string       `json:"public_name"`
	ProviderID    string       `json:"provider_id"`
	UpstreamModel string       `json:"upstream_model"`
	Enabled       bool         `json:"enabled"`
	Capabilities  Capabilities `json:"capabilities"`
}

type Capabilities struct {
	Text       bool `json:"text"`
	Stream     bool `json:"stream"`
	Tools      bool `json:"tools"`
	JSONSchema bool `json:"json_schema"`
	Reasoning  bool `json:"reasoning"`
}

type Compatibility struct {
	UnsupportedToolPolicy       string `json:"unsupported_tool_policy"`
	UnsupportedJSONSchemaPolicy string `json:"unsupported_json_schema_policy"`
	InstructionsRole            string `json:"instructions_role"`
	StoreResponses              bool   `json:"store_responses"`
	ExposeUpstreamModelName     bool   `json:"expose_upstream_model_name"`
}

func Load(path string) (Config, error) {
	var cfg Config
	if path == "" {
		cfg = defaultConfig()
	} else {
		data, err := os.ReadFile(path)
		if err != nil {
			return Config{}, err
		}
		if err := json.Unmarshal(data, &cfg); err != nil {
			return Config{}, err
		}
	}
	cfg.applyDefaults()
	if err := cfg.Validate(); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

func defaultConfig() Config {
	return Config{
		Providers: []Provider{
			{
				ID:             "deepseek",
				Name:           "DeepSeek",
				BaseURL:        "https://api.deepseek.com",
				APIKeyEnv:      "DEEPSEEK_API_KEY",
				TimeoutSeconds: 120,
				SupportsStream: true,
				SupportsTools:  true,
			},
		},
		Models: []Model{
			{
				PublicName:    "codex-deepseek",
				ProviderID:    "deepseek",
				UpstreamModel: "deepseek-chat",
				Enabled:       true,
				Capabilities: Capabilities{
					Text:   true,
					Stream: true,
					Tools:  true,
				},
			},
		},
		Compatibility: Compatibility{
			UnsupportedToolPolicy:       "error",
			UnsupportedJSONSchemaPolicy: "error",
			InstructionsRole:            "system",
			StoreResponses:              false,
		},
	}
}

func (c *Config) applyDefaults() {
	if c.Compatibility.UnsupportedToolPolicy == "" {
		c.Compatibility.UnsupportedToolPolicy = "error"
	}
	if c.Compatibility.UnsupportedJSONSchemaPolicy == "" {
		c.Compatibility.UnsupportedJSONSchemaPolicy = "error"
	}
	if c.Compatibility.InstructionsRole == "" {
		c.Compatibility.InstructionsRole = "system"
	}
	for i := range c.Providers {
		if c.Providers[i].TimeoutSeconds == 0 {
			c.Providers[i].TimeoutSeconds = 120
		}
		c.Providers[i].BaseURL = strings.TrimRight(c.Providers[i].BaseURL, "/")
	}
}

func (c Config) Validate() error {
	if len(c.Providers) == 0 {
		return errors.New("at least one provider is required")
	}
	if len(c.Models) == 0 {
		return errors.New("at least one model is required")
	}

	providers := map[string]struct{}{}
	for _, p := range c.Providers {
		if p.ID == "" {
			return errors.New("provider id is required")
		}
		if p.BaseURL == "" {
			return fmt.Errorf("provider %q base_url is required", p.ID)
		}
		providers[p.ID] = struct{}{}
	}

	for _, m := range c.Models {
		if m.PublicName == "" {
			return errors.New("model public_name is required")
		}
		if m.ProviderID == "" {
			return fmt.Errorf("model %q provider_id is required", m.PublicName)
		}
		if m.UpstreamModel == "" {
			return fmt.Errorf("model %q upstream_model is required", m.PublicName)
		}
		if _, ok := providers[m.ProviderID]; !ok {
			return fmt.Errorf("model %q references unknown provider %q", m.PublicName, m.ProviderID)
		}
	}
	return nil
}

func (p Provider) APIKeyValue() string {
	if p.APIKey != "" {
		return p.APIKey
	}
	if p.APIKeyEnv != "" {
		return os.Getenv(p.APIKeyEnv)
	}
	return ""
}

func (p Provider) Timeout() time.Duration {
	return time.Duration(p.TimeoutSeconds) * time.Second
}

func (c Config) EnabledModels() []Model {
	models := make([]Model, 0, len(c.Models))
	for _, model := range c.Models {
		if model.Enabled {
			models = append(models, model)
		}
	}
	return models
}
