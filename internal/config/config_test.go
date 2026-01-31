package config

import (
	"testing"
)

func TestConfigHasRequiredFields(t *testing.T) {
	cfg := Config{
		VertexProject:   "test-project",
		VertexRegion:    "us-east5",
		DefaultTemplate: "revenue-asc606",
		Model:           "claude-sonnet-4@20250514",
	}

	if cfg.VertexProject != "test-project" {
		t.Errorf("expected VertexProject 'test-project', got '%s'", cfg.VertexProject)
	}
	if cfg.DefaultTemplate != "revenue-asc606" {
		t.Errorf("expected DefaultTemplate 'revenue-asc606', got '%s'", cfg.DefaultTemplate)
	}
	if cfg.Model != "claude-sonnet-4@20250514" {
		t.Errorf("expected Model 'claude-sonnet-4@20250514', got '%s'", cfg.Model)
	}
}

func TestLoadConfig(t *testing.T) {
	cfg, err := Load("testdata/valid_config.json")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if cfg.VertexProject != "test-project" {
		t.Errorf("expected VertexProject 'test-project', got '%s'", cfg.VertexProject)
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
