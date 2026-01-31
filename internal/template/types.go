package template

// Template defines the structure of a checklist template
type Template struct {
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Version     string    `json:"version"`
	Sections    []Section `json:"sections"`
}

// Section represents a group of related checklist items
type Section struct {
	ID    string          `json:"id"`
	Title string          `json:"title"`
	Items []ChecklistItem `json:"items"`
}

// ChecklistItem represents a single item to check in a contract
type ChecklistItem struct {
	ID         string `json:"id"`
	Prompt     string `json:"prompt"`
	Guidance   string `json:"guidance"`
	OutputType string `json:"output_type"`
	Required   bool   `json:"required"`
}
