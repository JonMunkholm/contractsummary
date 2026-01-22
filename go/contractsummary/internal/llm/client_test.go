package llm

import (
	"testing"
)

func TestAnalysisRequestStructure(t *testing.T) {
	req := AnalysisRequest{
		ContractText: "This is the contract text...",
		Prompt:       "Is there approval from all parties?",
		Guidance:     "Look for signature blocks",
		OutputType:   "yes_no_na",
	}

	if req.ContractText == "" {
		t.Error("ContractText should not be empty")
	}
	if req.OutputType != "yes_no_na" {
		t.Errorf("expected OutputType 'yes_no_na', got '%s'", req.OutputType)
	}
}

func TestAnalysisResponseStructure(t *testing.T) {
	resp := AnalysisResponse{
		Answer:     "Yes",
		Confidence: "high",
		Citation: &Citation{
			PageNumber: 5,
			Excerpt:    "Both parties hereby agree...",
		},
		Reasoning: "Found signature block on page 5",
	}

	if resp.Answer != "Yes" {
		t.Errorf("expected Answer 'Yes', got '%s'", resp.Answer)
	}
	if resp.Citation.PageNumber != 5 {
		t.Errorf("expected page 5, got %d", resp.Citation.PageNumber)
	}
}

func TestNewVertexClient(t *testing.T) {
	client := NewVertexClient("test-api-key", "gemini-1.5-pro")

	if client == nil {
		t.Error("expected non-nil client")
	}
	if client.model != "gemini-1.5-pro" {
		t.Errorf("expected model 'gemini-1.5-pro', got '%s'", client.model)
	}
}

func TestVertexClientImplementsInterface(t *testing.T) {
	var _ Client = (*VertexClient)(nil) // Compile-time check
}
