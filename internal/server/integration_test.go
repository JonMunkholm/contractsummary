package server

import (
	"bytes"
	"context"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/jonmunkholm/contractsummary/internal/agreement"
	"github.com/jonmunkholm/contractsummary/internal/analysis"
	"github.com/jonmunkholm/contractsummary/internal/llm"
	"github.com/jonmunkholm/contractsummary/internal/template"
)

// mockLLMClient is a test double for the LLM client
type mockLLMClient struct {
	response *llm.AnalysisResponse
	err      error
}

func (m *mockLLMClient) Analyze(ctx context.Context, req llm.AnalysisRequest) (*llm.AnalysisResponse, error) {
	if m.err != nil {
		return nil, m.err
	}
	return m.response, nil
}

func (m *mockLLMClient) AnalyzeWithPDF(ctx context.Context, req llm.PDFAnalysisRequest) (*llm.AnalysisResponse, error) {
	if m.err != nil {
		return nil, m.err
	}
	return m.response, nil
}

func (m *mockLLMClient) AnalyzeBatchWithPDF(ctx context.Context, req llm.BatchPDFAnalysisRequest) (*llm.BatchPDFAnalysisResponse, error) {
	if m.err != nil {
		return nil, m.err
	}
	items := make([]llm.BatchItemResponse, len(req.Items))
	for i, item := range req.Items {
		items[i] = llm.BatchItemResponse{
			ID:         item.ID,
			Answer:     m.response.Answer,
			Confidence: m.response.Confidence,
			Reasoning:  m.response.Reasoning,
			Citation:   m.response.Citation,
		}
	}
	return &llm.BatchPDFAnalysisResponse{Items: items}, nil
}

func (m *mockLLMClient) ProviderName() string {
	return "Mock LLM"
}

func createTestTemplate() *template.Template {
	return &template.Template{
		Name:        "Test Template",
		Description: "Template for integration testing",
		Version:     "1.0",
		Sections: []template.Section{
			{
				ID:    "test_section",
				Title: "Test Section",
				Items: []template.ChecklistItem{
					{
						ID:         "test_item_1",
						Prompt:     "Is there a test clause?",
						Guidance:   "Look for test clauses",
						OutputType: "yes_no_na",
						Required:   true,
					},
					{
						ID:         "test_item_2",
						Prompt:     "What is the test value?",
						Guidance:   "Extract the test value",
						OutputType: "text_extraction",
						Required:   true,
					},
				},
			},
		},
	}
}

func TestAnalyzeEndpoint_NoOrchestrator(t *testing.T) {
	srv := New(":8080", nil)

	req := httptest.NewRequest("POST", "/api/analyze", nil)
	w := httptest.NewRecorder()

	srv.router.ServeHTTP(w, req)

	if w.Code != http.StatusServiceUnavailable {
		t.Errorf("expected status 503, got %d", w.Code)
	}

	var resp AnalyzeResponse
	json.NewDecoder(w.Body).Decode(&resp)

	if resp.Success {
		t.Error("expected success=false")
	}
	if resp.Message != "Analysis not available - no LLM provider configured (check config.json)" {
		t.Errorf("unexpected message: %s", resp.Message)
	}
}

func TestAnalyzeEndpoint_NoTemplate(t *testing.T) {
	srv := New(":8080", nil)

	// Set orchestrator but no template
	mockClient := &mockLLMClient{
		response: &llm.AnalysisResponse{
			Answer:     "Yes",
			Confidence: "high",
		},
	}
	srv.SetOrchestrator(analysis.New(mockClient))

	req := httptest.NewRequest("POST", "/api/analyze", nil)
	w := httptest.NewRecorder()

	srv.router.ServeHTTP(w, req)

	if w.Code != http.StatusServiceUnavailable {
		t.Errorf("expected status 503, got %d", w.Code)
	}

	var resp AnalyzeResponse
	json.NewDecoder(w.Body).Decode(&resp)

	if resp.Success {
		t.Error("expected success=false")
	}
	if resp.Message != "Analysis not available - no template loaded" {
		t.Errorf("unexpected message: %s", resp.Message)
	}
}

func TestAnalyzeEndpoint_NoDocuments(t *testing.T) {
	srv := New(":8080", nil)

	// Set orchestrator and template but no documents
	mockClient := &mockLLMClient{
		response: &llm.AnalysisResponse{
			Answer:     "Yes",
			Confidence: "high",
		},
	}
	srv.SetOrchestrator(analysis.New(mockClient))
	srv.SetTemplate(createTestTemplate())

	req := httptest.NewRequest("POST", "/api/analyze", nil)
	w := httptest.NewRecorder()

	srv.router.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected status 400, got %d", w.Code)
	}

	var resp AnalyzeResponse
	json.NewDecoder(w.Body).Decode(&resp)

	if resp.Success {
		t.Error("expected success=false")
	}
	if resp.Message != "No documents uploaded - please upload PDFs first" {
		t.Errorf("unexpected message: %s", resp.Message)
	}
}

func TestAnalyzeEndpoint_FullWorkflow(t *testing.T) {
	srv := New(":8080", nil)

	// Set up mock LLM client that returns predictable responses
	callCount := 0
	mockClient := &mockLLMClient{
		response: &llm.AnalysisResponse{
			Answer:     "Yes, test clause found",
			Confidence: "high",
			Citation: &llm.Citation{
				PageNumber: 1,
				Excerpt:    "This is the test clause.",
			},
			Reasoning: "Found explicit test clause in section 1",
		},
	}

	// Wrap to track calls
	originalAnalyze := mockClient.Analyze
	_ = originalAnalyze // suppress unused warning

	srv.SetOrchestrator(analysis.New(mockClient))
	srv.SetTemplate(createTestTemplate())

	// Manually add a document (simulating upload)
	srv.AddDocument(agreement.Document{
		ID:            "doc-1",
		Filename:      "test-contract.pdf",
		Type:          agreement.DocTypeOther,
		ExtractedText: "This is test contract text with a test clause.",
		PageCount:     1,
	})

	// Call analyze endpoint
	req := httptest.NewRequest("POST", "/api/analyze", nil)
	w := httptest.NewRecorder()

	srv.router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", w.Code)
		t.Logf("Response body: %s", w.Body.String())
	}

	var resp AnalyzeResponse
	if err := json.NewDecoder(w.Body).Decode(&resp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if !resp.Success {
		t.Errorf("expected success=true, got message: %s", resp.Message)
	}

	if resp.Analysis == nil {
		t.Fatal("expected analysis result, got nil")
	}

	// Verify analysis structure
	if resp.Analysis.TemplateUsed != "Test Template" {
		t.Errorf("expected template 'Test Template', got '%s'", resp.Analysis.TemplateUsed)
	}

	if len(resp.Analysis.Sections) != 1 {
		t.Fatalf("expected 1 section, got %d", len(resp.Analysis.Sections))
	}

	section := resp.Analysis.Sections[0]
	if section.ID != "test_section" {
		t.Errorf("expected section ID 'test_section', got '%s'", section.ID)
	}

	if len(section.Items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(section.Items))
	}

	// Verify first item
	item := section.Items[0]
	if item.ID != "test_item_1" {
		t.Errorf("expected item ID 'test_item_1', got '%s'", item.ID)
	}
	if item.LLMAnswer != "Yes, test clause found" {
		t.Errorf("unexpected answer: %s", item.LLMAnswer)
	}
	if item.LLMConfidence != "high" {
		t.Errorf("expected confidence 'high', got '%s'", item.LLMConfidence)
	}

	_ = callCount // silence warning
}

func TestStatusEndpoint(t *testing.T) {
	srv := New(":8080", nil)
	srv.SetTemplate(createTestTemplate())

	// Add a document
	srv.AddDocument(agreement.Document{
		ID:            "doc-1",
		Filename:      "test.pdf",
		ExtractedText: "Test content",
		PageCount:     5,
	})

	req := httptest.NewRequest("GET", "/api/status", nil)
	w := httptest.NewRecorder()

	srv.router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", w.Code)
	}

	var resp StatusResponse
	json.NewDecoder(w.Body).Decode(&resp)

	if resp.DocumentCount != 1 {
		t.Errorf("expected 1 document, got %d", resp.DocumentCount)
	}
	if len(resp.Documents) != 1 {
		t.Errorf("expected 1 document info, got %d", len(resp.Documents))
	}
	if resp.Documents[0].Filename != "test.pdf" {
		t.Errorf("expected filename 'test.pdf', got '%s'", resp.Documents[0].Filename)
	}
	if resp.Documents[0].PageCount != 5 {
		t.Errorf("expected page count 5, got %d", resp.Documents[0].PageCount)
	}
	if resp.TemplateLoaded != true {
		t.Error("expected template to be loaded")
	}
	if resp.TemplateName != "Test Template" {
		t.Errorf("expected template name 'Test Template', got '%s'", resp.TemplateName)
	}
	if resp.APIConfigured {
		t.Error("expected API to not be configured")
	}
	if resp.HasAnalysis {
		t.Error("expected no analysis yet")
	}
}

func TestClearSession(t *testing.T) {
	srv := New(":8080", nil)

	// Add documents
	srv.AddDocument(agreement.Document{ID: "doc-1"})
	srv.AddDocument(agreement.Document{ID: "doc-2"})

	if len(srv.GetDocuments()) != 2 {
		t.Fatal("expected 2 documents before clear")
	}

	srv.ClearSession()

	if len(srv.GetDocuments()) != 0 {
		t.Errorf("expected 0 documents after clear, got %d", len(srv.GetDocuments()))
	}
}

func TestUploadEndpoint_ValidPDF(t *testing.T) {
	srv := New(":8080", nil)

	// Create a minimal valid PDF
	pdfContent := []byte(`%PDF-1.4
1 0 obj
<< /Type /Catalog /Pages 2 0 R >>
endobj
2 0 obj
<< /Type /Pages /Kids [3 0 R] /Count 1 >>
endobj
3 0 obj
<< /Type /Page /Parent 2 0 R /MediaBox [0 0 612 792] /Contents 4 0 R >>
endobj
4 0 obj
<< /Length 44 >>
stream
BT /F1 12 Tf 100 700 Td (Test contract) Tj ET
endstream
endobj
xref
0 5
0000000000 65535 f
0000000009 00000 n
0000000058 00000 n
0000000115 00000 n
0000000206 00000 n
trailer
<< /Size 5 /Root 1 0 R >>
startxref
300
%%EOF`)

	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)
	part, err := writer.CreateFormFile("files", "contract.pdf")
	if err != nil {
		t.Fatal(err)
	}
	part.Write(pdfContent)
	writer.Close()

	req := httptest.NewRequest("POST", "/api/upload", body)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	w := httptest.NewRecorder()

	srv.router.ServeHTTP(w, req)

	// PDF parsing may fail due to minimal structure, but should not crash
	// Just verify we get a valid JSON response
	var resp UploadResponse
	if err := json.NewDecoder(w.Body).Decode(&resp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	// Document should be stored if parsing succeeded
	docs := srv.GetDocuments()
	t.Logf("Upload response: success=%v, message=%s, errors=%v, docs stored=%d",
		resp.Success, resp.Message, resp.Errors, len(docs))
}

func TestPDFEndpoint_NotFound(t *testing.T) {
	srv := New(":8080", nil)

	req := httptest.NewRequest("GET", "/api/pdf/nonexistent", nil)
	w := httptest.NewRecorder()

	srv.router.ServeHTTP(w, req)

	if w.Code != http.StatusNotFound {
		t.Errorf("expected status 404, got %d", w.Code)
	}
}

func TestPDFEndpoint_Success(t *testing.T) {
	srv := New(":8080", nil)

	// Add a document with PDF data
	pdfData := []byte("%PDF-1.4 test content")
	srv.AddDocument(agreement.Document{
		ID:       "doc-1",
		Filename: "test.pdf",
		RawPDF:   pdfData,
	})

	req := httptest.NewRequest("GET", "/api/pdf/doc-1", nil)
	w := httptest.NewRecorder()

	srv.router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", w.Code)
	}

	if w.Header().Get("Content-Type") != "application/pdf" {
		t.Errorf("expected Content-Type 'application/pdf', got '%s'", w.Header().Get("Content-Type"))
	}

	if !bytes.Equal(w.Body.Bytes(), pdfData) {
		t.Error("response body does not match PDF data")
	}
}

func TestPDFEndpoint_NoPDFData(t *testing.T) {
	srv := New(":8080", nil)

	// Add a document without PDF data
	srv.AddDocument(agreement.Document{
		ID:       "doc-1",
		Filename: "test.pdf",
		RawPDF:   nil,
	})

	req := httptest.NewRequest("GET", "/api/pdf/doc-1", nil)
	w := httptest.NewRecorder()

	srv.router.ServeHTTP(w, req)

	if w.Code != http.StatusNotFound {
		t.Errorf("expected status 404, got %d", w.Code)
	}
}

func TestUpdateReviewEndpoint_NoAnalysis(t *testing.T) {
	srv := New(":8080", nil)

	body := `{"section_id": "test", "item_id": "test", "user_status": "confirmed"}`
	req := httptest.NewRequest("POST", "/api/review/update", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	srv.router.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected status 400, got %d", w.Code)
	}

	var resp UpdateReviewResponse
	json.NewDecoder(w.Body).Decode(&resp)

	if resp.Success {
		t.Error("expected success=false")
	}
}

func TestUpdateReviewEndpoint_Success(t *testing.T) {
	srv := New(":8080", nil)

	// Set up mock data with analysis
	mockClient := &mockLLMClient{
		response: &llm.AnalysisResponse{
			Answer:     "Yes",
			Confidence: "high",
		},
	}
	srv.SetOrchestrator(analysis.New(mockClient))
	srv.SetTemplate(createTestTemplate())

	srv.AddDocument(agreement.Document{
		ID:            "doc-1",
		Filename:      "test.pdf",
		ExtractedText: "Test content",
	})

	// Run analysis to create results
	analyzeReq := httptest.NewRequest("POST", "/api/analyze", nil)
	analyzeW := httptest.NewRecorder()
	srv.router.ServeHTTP(analyzeW, analyzeReq)

	if analyzeW.Code != http.StatusOK {
		t.Fatalf("analyze failed: %d", analyzeW.Code)
	}

	// Now update a review item
	updateBody := `{
		"section_id": "test_section",
		"item_id": "test_item_1",
		"user_status": "confirmed",
		"user_notes": "Verified manually"
	}`

	req := httptest.NewRequest("POST", "/api/review/update", strings.NewReader(updateBody))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	srv.router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", w.Code)
	}

	var resp UpdateReviewResponse
	json.NewDecoder(w.Body).Decode(&resp)

	if !resp.Success {
		t.Errorf("expected success=true, got message: %s", resp.Message)
	}
}

func TestUpdateReviewEndpoint_ItemNotFound(t *testing.T) {
	srv := New(":8080", nil)

	// Set up mock data with analysis
	mockClient := &mockLLMClient{
		response: &llm.AnalysisResponse{
			Answer:     "Yes",
			Confidence: "high",
		},
	}
	srv.SetOrchestrator(analysis.New(mockClient))
	srv.SetTemplate(createTestTemplate())

	srv.AddDocument(agreement.Document{
		ID:            "doc-1",
		Filename:      "test.pdf",
		ExtractedText: "Test content",
	})

	// Run analysis
	analyzeReq := httptest.NewRequest("POST", "/api/analyze", nil)
	analyzeW := httptest.NewRecorder()
	srv.router.ServeHTTP(analyzeW, analyzeReq)

	// Try to update nonexistent item
	updateBody := `{
		"section_id": "nonexistent_section",
		"item_id": "nonexistent_item",
		"user_status": "confirmed"
	}`

	req := httptest.NewRequest("POST", "/api/review/update", strings.NewReader(updateBody))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	srv.router.ServeHTTP(w, req)

	if w.Code != http.StatusNotFound {
		t.Errorf("expected status 404, got %d", w.Code)
	}
}

func TestExportExcelEndpoint_NoAnalysis(t *testing.T) {
	srv := New(":8080", nil)

	req := httptest.NewRequest("GET", "/api/export/excel", nil)
	w := httptest.NewRecorder()

	srv.router.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected status 400, got %d", w.Code)
	}
}

func TestExportExcelEndpoint_Success(t *testing.T) {
	srv := New(":8080", nil)

	// Set up mock analysis
	mockClient := &mockLLMClient{
		response: &llm.AnalysisResponse{
			Answer:     "Yes",
			Confidence: "high",
		},
	}
	srv.SetOrchestrator(analysis.New(mockClient))
	srv.SetTemplate(createTestTemplate())

	srv.AddDocument(agreement.Document{
		ID:            "doc-1",
		Filename:      "test.pdf",
		ExtractedText: "Test content",
	})

	// Run analysis
	analyzeReq := httptest.NewRequest("POST", "/api/analyze", nil)
	analyzeW := httptest.NewRecorder()
	srv.router.ServeHTTP(analyzeW, analyzeReq)

	// Export Excel
	req := httptest.NewRequest("GET", "/api/export/excel", nil)
	w := httptest.NewRecorder()
	srv.router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", w.Code)
	}

	contentType := w.Header().Get("Content-Type")
	if contentType != "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet" {
		t.Errorf("unexpected content type: %s", contentType)
	}

	// Check for Excel magic bytes (PK for zip format)
	body := w.Body.Bytes()
	if len(body) < 2 || body[0] != 0x50 || body[1] != 0x4B {
		t.Error("Response does not appear to be a valid Excel file")
	}
}

func TestExportPDFEndpoint_NoAnalysis(t *testing.T) {
	srv := New(":8080", nil)

	req := httptest.NewRequest("GET", "/api/export/pdf", nil)
	w := httptest.NewRecorder()

	srv.router.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected status 400, got %d", w.Code)
	}
}

// Note: The /api/export/pdf endpoint now returns HTML format for better printability

func TestExportPDFEndpoint_Success(t *testing.T) {
	srv := New(":8080", nil)

	// Set up mock analysis
	mockClient := &mockLLMClient{
		response: &llm.AnalysisResponse{
			Answer:     "Yes",
			Confidence: "high",
		},
	}
	srv.SetOrchestrator(analysis.New(mockClient))
	srv.SetTemplate(createTestTemplate())

	srv.AddDocument(agreement.Document{
		ID:            "doc-1",
		Filename:      "test.pdf",
		ExtractedText: "Test content",
	})

	// Run analysis
	analyzeReq := httptest.NewRequest("POST", "/api/analyze", nil)
	analyzeW := httptest.NewRecorder()
	srv.router.ServeHTTP(analyzeW, analyzeReq)

	// Export HTML report (endpoint is /api/export/pdf for backwards compatibility)
	req := httptest.NewRequest("GET", "/api/export/pdf", nil)
	w := httptest.NewRecorder()
	srv.router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", w.Code)
	}

	contentType := w.Header().Get("Content-Type")
	if contentType != "text/html; charset=utf-8" {
		t.Errorf("unexpected content type: %s", contentType)
	}

	// Check for HTML doctype
	body := w.Body.String()
	if !strings.Contains(body, "<!doctype html>") {
		t.Error("Response does not appear to be a valid HTML file")
	}

	// Check for key sections in the report
	if !strings.Contains(body, "CONTRACT SUMMARY") {
		t.Error("HTML report missing CONTRACT SUMMARY header")
	}
	if !strings.Contains(body, "STEP 1") {
		t.Error("HTML report missing STEP 1 section")
	}
}
