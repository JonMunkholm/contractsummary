package config

import (
	"encoding/json"
	"fmt"
	"os"
)

// Config holds application configuration loaded from config.json
type Config struct {
	APIKey          string `json:"api_key"`
	DefaultTemplate string `json:"default_template"`
	OutputFolder    string `json:"output_folder"`
	Model           string `json:"model"`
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
