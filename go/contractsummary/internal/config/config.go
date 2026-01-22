package config

// Config holds application configuration loaded from config.json
type Config struct {
	APIKey          string `json:"api_key"`
	DefaultTemplate string `json:"default_template"`
	OutputFolder    string `json:"output_folder"`
	Model           string `json:"model"`
}
