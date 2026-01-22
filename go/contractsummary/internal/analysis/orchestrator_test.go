package analysis

import (
	"context"
	"testing"

	"github.com/jonmunkholm/contractsummary/internal/agreement"
	"github.com/jonmunkholm/contractsummary/internal/llm"
	"github.com/jonmunkholm/contractsummary/internal/template"
)

// mockLLMClient for testing
type mockLLMClient struct {
	responses map[string]*llm.AnalysisResponse
}

func (m *mockLLMClient) Analyze(ctx context.Context, req llm.AnalysisRequest) (*llm.AnalysisResponse, error) {
	if resp, ok := m.responses[req.Prompt]; ok {
		return resp, nil
	}
	return &llm.AnalysisResponse{
		Answer:     "Test answer",
		Confidence: "high",
		Reasoning:  "Mock response",
	}, nil
}

func TestOrchestratorAnalyze(t *testing.T) {
	mockClient := &mockLLMClient{
		responses: map[string]*llm.AnalysisResponse{},
	}

	orch := New(mockClient)

	tmpl := &template.Template{
		Name: "Test Template",
		Sections: []template.Section{
			{
				ID:    "section1",
				Title: "Test Section",
				Items: []template.ChecklistItem{
					{
						ID:         "item1",
						Prompt:     "Test prompt?",
						Guidance:   "Test guidance",
						OutputType: "yes_no_na",
						Required:   true,
					},
				},
			},
		},
	}

	agr := &agreement.Agreement{
		ID:   "test-agreement",
		Name: "Test Agreement",
		Documents: []agreement.Document{
			{
				ID:            "doc1",
				Filename:      "test.pdf",
				ExtractedText: "This is the contract text.",
				PageCount:     5,
			},
		},
	}

	result, err := orch.Analyze(context.Background(), agr, tmpl, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if result.TemplateUsed != "Test Template" {
		t.Errorf("expected template 'Test Template', got '%s'", result.TemplateUsed)
	}
	if len(result.Sections) != 1 {
		t.Errorf("expected 1 section, got %d", len(result.Sections))
	}
	if len(result.Sections[0].Items) != 1 {
		t.Errorf("expected 1 item, got %d", len(result.Sections[0].Items))
	}
	if result.Sections[0].Items[0].LLMAnswer != "Test answer" {
		t.Errorf("expected answer 'Test answer', got '%s'", result.Sections[0].Items[0].LLMAnswer)
	}
}

func TestOrchestratorProgressCallback(t *testing.T) {
	mockClient := &mockLLMClient{}
	orch := New(mockClient)

	tmpl := &template.Template{
		Name: "Test",
		Sections: []template.Section{
			{
				ID:    "s1",
				Title: "Section 1",
				Items: []template.ChecklistItem{
					{ID: "i1", Prompt: "Q1?", OutputType: "yes_no_na"},
					{ID: "i2", Prompt: "Q2?", OutputType: "yes_no_na"},
				},
			},
		},
	}

	agr := &agreement.Agreement{
		ID: "test",
		Documents: []agreement.Document{
			{ID: "d1", ExtractedText: "Contract text"},
		},
	}

	progressCalls := 0
	progress := func(current, total int, message string) {
		progressCalls++
	}

	_, err := orch.Analyze(context.Background(), agr, tmpl, progress)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if progressCalls != 2 {
		t.Errorf("expected 2 progress calls, got %d", progressCalls)
	}
}
