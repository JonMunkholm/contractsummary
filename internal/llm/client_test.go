package llm

import (
	"strings"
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

func TestPDFAnalysisRequestStructure(t *testing.T) {
	req := PDFAnalysisRequest{
		PDFDocuments: []PDFDocument{
			{Name: "contract.pdf", Data: []byte("fake pdf data")},
		},
		Prompt:     "Is there approval from all parties?",
		Guidance:   "Look for signature blocks",
		OutputType: "yes_no_na",
	}

	if len(req.PDFDocuments) != 1 {
		t.Error("expected 1 PDF document")
	}
	if req.PDFDocuments[0].Name != "contract.pdf" {
		t.Errorf("expected name 'contract.pdf', got '%s'", req.PDFDocuments[0].Name)
	}
}

func TestAnalysisResponseStructure(t *testing.T) {
	resp := AnalysisResponse{
		Answer:     "Yes",
		Confidence: "high",
		Citation: &Citation{
			DocumentName: "contract.pdf",
			PageNumber:   5,
			Excerpt:      "Both parties hereby agree...",
		},
		Reasoning: "Found signature block on page 5",
	}

	if resp.Answer != "Yes" {
		t.Errorf("expected Answer 'Yes', got '%s'", resp.Answer)
	}
	if resp.Citation.PageNumber != 5 {
		t.Errorf("expected page 5, got %d", resp.Citation.PageNumber)
	}
	if resp.Citation.DocumentName != "contract.pdf" {
		t.Errorf("expected document 'contract.pdf', got '%s'", resp.Citation.DocumentName)
	}
}

func TestClaudeClientImplementsInterface(t *testing.T) {
	var _ Client = (*ClaudeClient)(nil) // Compile-time check
}

func TestBuildTextPrompt(t *testing.T) {
	req := AnalysisRequest{
		ContractText: "Sample contract text",
		Prompt:       "What are the payment terms?",
		Guidance:     "Look for payment section",
		OutputType:   "text_extraction",
	}

	prompt := buildTextPrompt(req)

	if prompt == "" {
		t.Error("expected non-empty prompt")
	}

	// Verify prompt contains key elements
	if !strings.Contains(prompt, req.ContractText) {
		t.Error("prompt should contain contract text")
	}
	if !strings.Contains(prompt, req.Prompt) {
		t.Error("prompt should contain question")
	}
	if !strings.Contains(prompt, req.Guidance) {
		t.Error("prompt should contain guidance")
	}
	if !strings.Contains(prompt, req.OutputType) {
		t.Error("prompt should contain output type")
	}
}

func TestBuildPDFPrompt(t *testing.T) {
	docs := []PDFDocument{
		{Name: "contract.pdf", Hash: "abc123def4567890"},
		{Name: "amendment.pdf", Hash: "987654321fedcba0"},
	}
	prompt := buildPDFPrompt("What are the payment terms?", "Look for payment section", "text_extraction", docs)

	if prompt == "" {
		t.Error("expected non-empty prompt")
	}

	// Verify prompt contains document names
	if !strings.Contains(prompt, "contract.pdf") {
		t.Error("prompt should contain document name")
	}
	if !strings.Contains(prompt, "amendment.pdf") {
		t.Error("prompt should contain second document name")
	}
	if !strings.Contains(prompt, "document_name") {
		t.Error("prompt should request document_name in citation")
	}
}

func TestBatchPDFAnalysisRequestStructure(t *testing.T) {
	req := BatchPDFAnalysisRequest{
		PDFDocuments: []PDFDocument{
			{Name: "contract.pdf", Data: []byte("fake pdf data")},
		},
		Items: []BatchItem{
			{ID: "1.1", Prompt: "Question 1?", Guidance: "Guidance 1", OutputType: "yes_no_na"},
			{ID: "1.2", Prompt: "Question 2?", Guidance: "Guidance 2", OutputType: "text_extraction"},
		},
		SectionTitle: "Test Section",
	}

	if len(req.Items) != 2 {
		t.Errorf("expected 2 items, got %d", len(req.Items))
	}
	if req.SectionTitle != "Test Section" {
		t.Errorf("expected section title 'Test Section', got '%s'", req.SectionTitle)
	}
}

func TestBuildBatchPDFPrompt(t *testing.T) {
	items := []BatchItem{
		{ID: "1.1", Prompt: "Is there approval?", Guidance: "Look for signatures", OutputType: "yes_no_na"},
		{ID: "1.2", Prompt: "What is the price?", Guidance: "Find pricing section", OutputType: "text_extraction"},
	}
	docs := []PDFDocument{{Name: "contract.pdf", Hash: "abc123def4567890"}}
	prompt := buildBatchPDFPrompt(items, "Contract Identification", docs)

	if prompt == "" {
		t.Error("expected non-empty prompt")
	}

	// Verify prompt contains all item IDs
	if !strings.Contains(prompt, "1.1") {
		t.Error("prompt should contain item ID 1.1")
	}
	if !strings.Contains(prompt, "1.2") {
		t.Error("prompt should contain item ID 1.2")
	}

	// Verify prompt contains section title
	if !strings.Contains(prompt, "Contract Identification") {
		t.Error("prompt should contain section title")
	}

	// Verify prompt contains JSON format instruction
	if !strings.Contains(prompt, "items") {
		t.Error("prompt should instruct to return items array")
	}
}
