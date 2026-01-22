package config

import (
	"testing"
)

func TestConfigHasRequiredFields(t *testing.T) {
	cfg := Config{
		APIKey:          "test-key",
		DefaultTemplate: "revenue-asc606",
		OutputFolder:    "./exports",
		Model:           "gemini-1.5-pro",
	}

	if cfg.APIKey != "test-key" {
		t.Errorf("expected APIKey 'test-key', got '%s'", cfg.APIKey)
	}
	if cfg.DefaultTemplate != "revenue-asc606" {
		t.Errorf("expected DefaultTemplate 'revenue-asc606', got '%s'", cfg.DefaultTemplate)
	}
	if cfg.OutputFolder != "./exports" {
		t.Errorf("expected OutputFolder './exports', got '%s'", cfg.OutputFolder)
	}
	if cfg.Model != "gemini-1.5-pro" {
		t.Errorf("expected Model 'gemini-1.5-pro', got '%s'", cfg.Model)
	}
}
