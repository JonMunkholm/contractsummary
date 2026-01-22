package llm

import "context"

// AnalysisRequest represents a single checklist item to analyze
type AnalysisRequest struct {
	ContractText string `json:"contract_text"`
	Prompt       string `json:"prompt"`
	Guidance     string `json:"guidance"`
	OutputType   string `json:"output_type"` // "yes_no_na" or "text_extraction"
}

// AnalysisResponse contains the LLM's analysis for one checklist item
type AnalysisResponse struct {
	Answer     string    `json:"answer"`
	Confidence string    `json:"confidence"` // "high", "medium", "low"
	Citation   *Citation `json:"citation,omitempty"`
	Reasoning  string    `json:"reasoning"`
}

// Citation links an answer to its source in the document
type Citation struct {
	PageNumber int    `json:"page_number"`
	Excerpt    string `json:"excerpt"`
}

// Client defines the interface for LLM providers
type Client interface {
	Analyze(ctx context.Context, req AnalysisRequest) (*AnalysisResponse, error)
}
