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

func (m *mockLLMClient) AnalyzeWithPDF(ctx context.Context, req llm.PDFAnalysisRequest) (*llm.AnalysisResponse, error) {
	if resp, ok := m.responses[req.Prompt]; ok {
		return resp, nil
	}
	return &llm.AnalysisResponse{
		Answer:     "Test answer",
		Confidence: "high",
		Reasoning:  "Mock response from PDF analysis",
		Citation: &llm.Citation{
			DocumentName: "test.pdf",
			PageNumber:   1,
			Excerpt:      "Test excerpt",
		},
	}, nil
}

func (m *mockLLMClient) AnalyzeBatchWithPDF(ctx context.Context, req llm.BatchPDFAnalysisRequest) (*llm.BatchPDFAnalysisResponse, error) {
	items := make([]llm.BatchItemResponse, len(req.Items))
	for i, item := range req.Items {
		items[i] = llm.BatchItemResponse{
			ID:         item.ID,
			Answer:     "Test answer",
			Confidence: "high",
			Reasoning:  "Mock batch response",
			Citation: &llm.Citation{
				DocumentName: "test.pdf",
				PageNumber:   1,
				Excerpt:      "Test excerpt",
			},
		}
	}
	return &llm.BatchPDFAnalysisResponse{Items: items}, nil
}

func (m *mockLLMClient) ProviderName() string {
	return "Mock LLM"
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
				RawPDF:        []byte("fake pdf data"),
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
			{ID: "d1", Filename: "test.pdf", ExtractedText: "Contract text", RawPDF: []byte("fake")},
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

	// With batch mode enabled, progress is reported per-section (1 section = 1 call)
	if progressCalls != 1 {
		t.Errorf("expected 1 progress call (batch mode), got %d", progressCalls)
	}
}

func TestOrchestratorSequentialProgressCallback(t *testing.T) {
	mockClient := &mockLLMClient{}
	// Use sequential mode (batching disabled)
	config := DefaultOrchestratorConfig()
	config.UseBatching = false
	orch := NewWithConfig(mockClient, config)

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
			{ID: "d1", Filename: "test.pdf", ExtractedText: "Contract text", RawPDF: []byte("fake")},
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

	// With sequential mode, progress is reported per-item (2 items = 2 calls)
	if progressCalls != 2 {
		t.Errorf("expected 2 progress calls (sequential mode), got %d", progressCalls)
	}
}
