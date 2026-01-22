package template

import (
	"encoding/json"
	"fmt"
	"os"
)

// Load reads and parses a template file from the given path
func Load(path string) (*Template, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read template file: %w", err)
	}

	var tmpl Template
	if err := json.Unmarshal(data, &tmpl); err != nil {
		return nil, fmt.Errorf("failed to parse template file: %w", err)
	}

	return &tmpl, nil
}
