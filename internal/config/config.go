package config

import (
	"encoding/json"
	"fmt"
	"os"
)

// LLMProvider represents which LLM provider to use
type LLMProvider string

const (
	ProviderNone      LLMProvider = ""
	ProviderVertexAI  LLMProvider = "vertex"
	ProviderAnthropic LLMProvider = "anthropic"
	ProviderOpenAI    LLMProvider = "openai"
)

// Config holds application configuration loaded from config.json
type Config struct {
	// Vertex AI (default provider)
	VertexProject   string `json:"vertex_project"`   // Google Cloud project ID
	VertexRegion    string `json:"vertex_region"`    // e.g., "us-east5" (Claude available in limited regions)
	CredentialsFile string `json:"credentials_file"` // Path to service account JSON key file (optional, uses ADC if not set)

	// Anthropic API (fallback 1)
	AnthropicAPIKey string `json:"anthropic_api_key"` // Anthropic API key (sk-ant-...)

	// OpenAI API (fallback 2)
	OpenAIAPIKey string `json:"openai_api_key"` // OpenAI API key (sk-...)

	// Model configuration
	Model       string `json:"model"`        // Model ID (format depends on provider)
	VertexModel string `json:"vertex_model"` // Override model for Vertex AI (e.g., "claude-opus-4-5@20251101")
	OpenAIModel string `json:"openai_model"` // Override model for OpenAI (e.g., "gpt-5.2")

	DefaultTemplate string `json:"default_template"`

	// Memory guardrails
	MaxUploadMB   int `json:"max_upload_mb"`   // Max total upload size per session (default: 100)
	MaxPagesTotal int `json:"max_pages_total"` // Max total pages across all documents (default: 500)

	// Debug/profiling
	EnableProfiling bool `json:"enable_profiling"` // Enable pprof endpoints at /debug/pprof (default: false)
}

// GetProvider returns the LLM provider to use based on cascading config
// Priority: Vertex AI -> Anthropic -> OpenAI -> None
func (c *Config) GetProvider() LLMProvider {
	if c.VertexProject != "" {
		return ProviderVertexAI
	}
	if c.AnthropicAPIKey != "" {
		return ProviderAnthropic
	}
	if c.OpenAIAPIKey != "" {
		return ProviderOpenAI
	}
	return ProviderNone
}

// GetModelForProvider returns the appropriate model ID for the given provider
func (c *Config) GetModelForProvider(provider LLMProvider) string {
	switch provider {
	case ProviderVertexAI:
		if c.VertexModel != "" {
			return c.VertexModel
		}
		// Convert Anthropic-style model ID to Vertex format if needed
		if c.Model != "" {
			return c.Model
		}
		return "claude-sonnet-4@20250514"
	case ProviderAnthropic:
		if c.Model != "" {
			return c.Model
		}
		return "claude-sonnet-4-20250514"
	case ProviderOpenAI:
		if c.OpenAIModel != "" {
			return c.OpenAIModel
		}
		return "gpt-4o"
	default:
		return c.Model
	}
}

// DefaultConfig returns configuration with sensible defaults
func DefaultConfig() *Config {
	return &Config{
		VertexRegion:    "us-east5", // Claude available in us-east5, europe-west1
		Model:           "claude-sonnet-4@20250514",
		DefaultTemplate: "revenue-asc606",
		MaxUploadMB:     100,
		MaxPagesTotal:   500,
	}
}

// ApplyDefaults fills in zero values with defaults
func (c *Config) ApplyDefaults() {
	defaults := DefaultConfig()
	if c.VertexRegion == "" {
		c.VertexRegion = defaults.VertexRegion
	}
	if c.DefaultTemplate == "" {
		c.DefaultTemplate = defaults.DefaultTemplate
	}
	if c.Model == "" {
		c.Model = defaults.Model
	}
	if c.MaxUploadMB == 0 {
		c.MaxUploadMB = defaults.MaxUploadMB
	}
	if c.MaxPagesTotal == 0 {
		c.MaxPagesTotal = defaults.MaxPagesTotal
	}
}

// Load reads and parses a config file from the given path
func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("failed to parse config file: %w", err)
	}

	return &cfg, nil
}
