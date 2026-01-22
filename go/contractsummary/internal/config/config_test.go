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

func TestLoadConfig(t *testing.T) {
	cfg, err := Load("testdata/valid_config.json")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if cfg.APIKey != "test-api-key-12345" {
		t.Errorf("expected APIKey 'test-api-key-12345', got '%s'", cfg.APIKey)
	}
	if cfg.DefaultTemplate != "revenue-asc606" {
		t.Errorf("expected DefaultTemplate 'revenue-asc606', got '%s'", cfg.DefaultTemplate)
	}
}

func TestLoadConfigFileNotFound(t *testing.T) {
	_, err := Load("nonexistent.json")
	if err == nil {
		t.Error("expected error for nonexistent file, got nil")
	}
}

func TestLoadConfigInvalidJSON(t *testing.T) {
	_, err := Load("testdata/invalid_config.json")
	if err == nil {
		t.Error("expected error for invalid JSON, got nil")
	}
}
