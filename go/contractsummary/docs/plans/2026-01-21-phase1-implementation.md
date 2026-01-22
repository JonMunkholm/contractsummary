# Phase 1: Core Setup & PDF Processing - Implementation Plan

> **For Claude:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task.

**Goal:** Build the foundation - Go backend with embedded Vue frontend that can upload PDFs, extract text, and display documents.

**Architecture:** Go HTTP server serves embedded Vue SPA. Backend handles PDF upload and text extraction. Frontend provides drag-and-drop upload and PDF viewing.

**Tech Stack:** Go 1.24, Vue 3, pdfcpu (PDF parsing), chi (HTTP router)

---

## Task 1: Initialize Go Module

**Files:**
- Create: `go.mod`
- Create: `go.sum`

**Step 1: Initialize the Go module**

Run:
```bash
go mod init github.com/jonmunkholm/contractsummary
```

Expected: Creates `go.mod` with module path

**Step 2: Verify module created**

Run:
```bash
cat go.mod
```

Expected: Shows module declaration

**Step 3: Commit**

```bash
git add go.mod
git commit -m "chore: initialize Go module"
```

---

## Task 2: Create Project Directory Structure

**Files:**
- Create: `cmd/contractsummary/main.go`
- Create: `internal/server/server.go`
- Create: `internal/config/config.go`
- Create: `internal/pdf/extractor.go`
- Create: `internal/template/loader.go`
- Create: `internal/agreement/agreement.go`
- Create: `frontend/.gitkeep`
- Create: `templates/.gitkeep`

**Step 1: Create directory structure**

Run:
```bash
mkdir -p cmd/contractsummary internal/server internal/config internal/pdf internal/template internal/agreement frontend templates
```

**Step 2: Create placeholder main.go**

Create `cmd/contractsummary/main.go`:
```go
package main

import "fmt"

func main() {
	fmt.Println("ContractSummary starting...")
}
```

**Step 3: Verify it compiles and runs**

Run:
```bash
go run cmd/contractsummary/main.go
```

Expected: Prints "ContractSummary starting..."

**Step 4: Commit**

```bash
git add .
git commit -m "chore: create project directory structure"
```

---

## Task 3: Config Loader - Types

**Files:**
- Create: `internal/config/config.go`
- Create: `internal/config/config_test.go`

**Step 1: Write the failing test for Config struct**

Create `internal/config/config_test.go`:
```go
package config

import (
	"testing"
)

func TestConfigHasRequiredFields(t *testing.T) {
	cfg := Config{
		APIKey:          "test-key",
		DefaultTemplate: "revenue-asc606",
		OutputFolder:    "./exports",
		Model:           "gemini-1.5-pro",
	}

	if cfg.APIKey != "test-key" {
		t.Errorf("expected APIKey 'test-key', got '%s'", cfg.APIKey)
	}
	if cfg.DefaultTemplate != "revenue-asc606" {
		t.Errorf("expected DefaultTemplate 'revenue-asc606', got '%s'", cfg.DefaultTemplate)
	}
	if cfg.OutputFolder != "./exports" {
		t.Errorf("expected OutputFolder './exports', got '%s'", cfg.OutputFolder)
	}
	if cfg.Model != "gemini-1.5-pro" {
		t.Errorf("expected Model 'gemini-1.5-pro', got '%s'", cfg.Model)
	}
}
```

**Step 2: Run test to verify it fails**

Run:
```bash
go test ./internal/config/... -v
```

Expected: FAIL - Config type not defined

**Step 3: Write minimal implementation**

Create `internal/config/config.go`:
```go
package config

// Config holds application configuration loaded from config.json
type Config struct {
	APIKey          string `json:"api_key"`
	DefaultTemplate string `json:"default_template"`
	OutputFolder    string `json:"output_folder"`
	Model           string `json:"model"`
}
```

**Step 4: Run test to verify it passes**

Run:
```bash
go test ./internal/config/... -v
```

Expected: PASS

**Step 5: Commit**

```bash
git add internal/config/
git commit -m "feat(config): add Config struct with required fields"
```

---

## Task 4: Config Loader - Load Function

**Files:**
- Modify: `internal/config/config.go`
- Modify: `internal/config/config_test.go`
- Create: `testdata/valid_config.json`

**Step 1: Create test data directory and valid config**

Run:
```bash
mkdir -p internal/config/testdata
```

Create `internal/config/testdata/valid_config.json`:
```json
{
  "api_key": "test-api-key-12345",
  "default_template": "revenue-asc606",
  "output_folder": "./exports",
  "model": "gemini-1.5-pro"
}
```

**Step 2: Write the failing test for Load function**

Add to `internal/config/config_test.go`:
```go
func TestLoadConfig(t *testing.T) {
	cfg, err := Load("testdata/valid_config.json")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if cfg.APIKey != "test-api-key-12345" {
		t.Errorf("expected APIKey 'test-api-key-12345', got '%s'", cfg.APIKey)
	}
	if cfg.DefaultTemplate != "revenue-asc606" {
		t.Errorf("expected DefaultTemplate 'revenue-asc606', got '%s'", cfg.DefaultTemplate)
	}
}

func TestLoadConfigFileNotFound(t *testing.T) {
	_, err := Load("nonexistent.json")
	if err == nil {
		t.Error("expected error for nonexistent file, got nil")
	}
}

func TestLoadConfigInvalidJSON(t *testing.T) {
	_, err := Load("testdata/invalid_config.json")
	if err == nil {
		t.Error("expected error for invalid JSON, got nil")
	}
}
```

Create `internal/config/testdata/invalid_config.json`:
```json
{this is not valid json}
```

**Step 3: Run test to verify it fails**

Run:
```bash
go test ./internal/config/... -v
```

Expected: FAIL - Load function not defined

**Step 4: Write minimal implementation**

Update `internal/config/config.go`:
```go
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
```

**Step 5: Run test to verify it passes**

Run:
```bash
go test ./internal/config/... -v
```

Expected: PASS

**Step 6: Commit**

```bash
git add internal/config/
git commit -m "feat(config): add Load function to parse config.json"
```

---

## Task 5: Template Types

**Files:**
- Create: `internal/template/types.go`
- Create: `internal/template/types_test.go`

**Step 1: Write the failing test for Template types**

Create `internal/template/types_test.go`:
```go
package template

import (
	"testing"
)

func TestTemplateStructure(t *testing.T) {
	tmpl := Template{
		Name:        "Revenue Recognition (ASC 606)",
		Description: "SaaS/MSA contract analysis",
		Version:     "1.0",
		Sections: []Section{
			{
				ID:    "contract_identification",
				Title: "1. Contract Identification",
				Items: []ChecklistItem{
					{
						ID:         "approval_commitment",
						Prompt:     "Is there approval?",
						Guidance:   "Look for signatures",
						OutputType: "yes_no_na",
						Required:   true,
					},
				},
			},
		},
	}

	if tmpl.Name != "Revenue Recognition (ASC 606)" {
		t.Errorf("unexpected Name: %s", tmpl.Name)
	}
	if len(tmpl.Sections) != 1 {
		t.Errorf("expected 1 section, got %d", len(tmpl.Sections))
	}
	if len(tmpl.Sections[0].Items) != 1 {
		t.Errorf("expected 1 item, got %d", len(tmpl.Sections[0].Items))
	}
	if tmpl.Sections[0].Items[0].Required != true {
		t.Error("expected Required to be true")
	}
}
```

**Step 2: Run test to verify it fails**

Run:
```bash
go test ./internal/template/... -v
```

Expected: FAIL - Template type not defined

**Step 3: Write minimal implementation**

Create `internal/template/types.go`:
```go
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
```

**Step 4: Run test to verify it passes**

Run:
```bash
go test ./internal/template/... -v
```

Expected: PASS

**Step 5: Commit**

```bash
git add internal/template/
git commit -m "feat(template): add Template, Section, and ChecklistItem types"
```

---

## Task 6: Template Loader

**Files:**
- Create: `internal/template/loader.go`
- Modify: `internal/template/types_test.go`
- Create: `internal/template/testdata/valid_template.json`

**Step 1: Create test data**

Run:
```bash
mkdir -p internal/template/testdata
```

Create `internal/template/testdata/valid_template.json`:
```json
{
  "name": "Test Template",
  "description": "A test template",
  "version": "1.0",
  "sections": [
    {
      "id": "section1",
      "title": "Section 1",
      "items": [
        {
          "id": "item1",
          "prompt": "Test prompt?",
          "guidance": "Test guidance",
          "output_type": "yes_no_na",
          "required": true
        }
      ]
    }
  ]
}
```

**Step 2: Write the failing test for Load function**

Add to `internal/template/types_test.go`:
```go
func TestLoadTemplate(t *testing.T) {
	tmpl, err := Load("testdata/valid_template.json")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if tmpl.Name != "Test Template" {
		t.Errorf("expected Name 'Test Template', got '%s'", tmpl.Name)
	}
	if len(tmpl.Sections) != 1 {
		t.Errorf("expected 1 section, got %d", len(tmpl.Sections))
	}
}

func TestLoadTemplateNotFound(t *testing.T) {
	_, err := Load("nonexistent.json")
	if err == nil {
		t.Error("expected error for nonexistent file")
	}
}
```

**Step 3: Run test to verify it fails**

Run:
```bash
go test ./internal/template/... -v
```

Expected: FAIL - Load function not defined

**Step 4: Write minimal implementation**

Create `internal/template/loader.go`:
```go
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
```

**Step 5: Run test to verify it passes**

Run:
```bash
go test ./internal/template/... -v
```

Expected: PASS

**Step 6: Commit**

```bash
git add internal/template/
git commit -m "feat(template): add Load function to parse template JSON"
```

---

## Task 7: Agreement Types

**Files:**
- Create: `internal/agreement/types.go`
- Create: `internal/agreement/types_test.go`

**Step 1: Write the failing test for Agreement types**

Create `internal/agreement/types_test.go`:
```go
package agreement

import (
	"testing"
	"time"
)

func TestAgreementStructure(t *testing.T) {
	now := time.Now()
	agreement := Agreement{
		ID:        "test-123",
		Name:      "Acme Corp Deal",
		CreatedAt: now,
		Status:    StatusProcessing,
		Documents: []Document{
			{
				ID:            "doc-1",
				Filename:      "contract.pdf",
				Type:          DocTypeMSA,
				ExtractedText: "Sample text",
				PageCount:     10,
			},
		},
	}

	if agreement.ID != "test-123" {
		t.Errorf("unexpected ID: %s", agreement.ID)
	}
	if agreement.Status != StatusProcessing {
		t.Errorf("unexpected Status: %s", agreement.Status)
	}
	if len(agreement.Documents) != 1 {
		t.Errorf("expected 1 document, got %d", len(agreement.Documents))
	}
	if agreement.Documents[0].Type != DocTypeMSA {
		t.Errorf("unexpected document type: %s", agreement.Documents[0].Type)
	}
}

func TestDocumentTypes(t *testing.T) {
	types := []DocumentType{DocTypeMSA, DocTypeSOW, DocTypePO, DocTypeAmendment, DocTypeOther}
	expected := []string{"MSA", "SOW", "PO", "Amendment", "Other"}

	for i, dt := range types {
		if string(dt) != expected[i] {
			t.Errorf("expected %s, got %s", expected[i], dt)
		}
	}
}

func TestAgreementStatuses(t *testing.T) {
	statuses := []AgreementStatus{StatusProcessing, StatusReview, StatusComplete}
	expected := []string{"processing", "review", "complete"}

	for i, s := range statuses {
		if string(s) != expected[i] {
			t.Errorf("expected %s, got %s", expected[i], s)
		}
	}
}
```

**Step 2: Run test to verify it fails**

Run:
```bash
go test ./internal/agreement/... -v
```

Expected: FAIL - Agreement type not defined

**Step 3: Write minimal implementation**

Create `internal/agreement/types.go`:
```go
package agreement

import "time"

// AgreementStatus represents the current state of an agreement review
type AgreementStatus string

const (
	StatusProcessing AgreementStatus = "processing"
	StatusReview     AgreementStatus = "review"
	StatusComplete   AgreementStatus = "complete"
)

// DocumentType categorizes uploaded documents
type DocumentType string

const (
	DocTypeMSA       DocumentType = "MSA"
	DocTypeSOW       DocumentType = "SOW"
	DocTypePO        DocumentType = "PO"
	DocTypeAmendment DocumentType = "Amendment"
	DocTypeOther     DocumentType = "Other"
)

// Agreement represents a collection of related contract documents
type Agreement struct {
	ID        string          `json:"id"`
	Name      string          `json:"name"`
	CreatedAt time.Time       `json:"created_at"`
	Status    AgreementStatus `json:"status"`
	Documents []Document      `json:"documents"`
	Analysis  *AnalysisResult `json:"analysis,omitempty"`
}

// Document represents a single uploaded PDF
type Document struct {
	ID            string       `json:"id"`
	Filename      string       `json:"filename"`
	Type          DocumentType `json:"type"`
	ExtractedText string       `json:"extracted_text"`
	PageCount     int          `json:"page_count"`
	RawPDF        []byte       `json:"-"` // Not serialized, held in memory
}

// AnalysisResult holds the LLM analysis results
type AnalysisResult struct {
	TemplateUsed string           `json:"template_used"`
	Sections     []AnalysisSection `json:"sections"`
	CompletedAt  time.Time        `json:"completed_at"`
}

// AnalysisSection contains results for one template section
type AnalysisSection struct {
	ID    string               `json:"id"`
	Title string               `json:"title"`
	Items []AnalyzedItem       `json:"items"`
}

// AnalyzedItem represents a single checklist item with analysis
type AnalyzedItem struct {
	ID            string     `json:"id"`
	Prompt        string     `json:"prompt"`
	LLMAnswer     string     `json:"llm_answer"`
	LLMConfidence Confidence `json:"llm_confidence"`
	Citation      *Citation  `json:"citation,omitempty"`
	UserStatus    UserStatus `json:"user_status"`
	UserNotes     string     `json:"user_notes"`
	UserOverride  string     `json:"user_override"`
}

// Confidence levels for LLM answers
type Confidence string

const (
	ConfidenceHigh   Confidence = "high"
	ConfidenceMedium Confidence = "medium"
	ConfidenceLow    Confidence = "low"
)

// UserStatus for review state
type UserStatus string

const (
	UserStatusPending   UserStatus = "pending"
	UserStatusConfirmed UserStatus = "confirmed"
	UserStatusFlagged   UserStatus = "flagged"
	UserStatusNA        UserStatus = "na"
)

// Citation links an answer to its source in a document
type Citation struct {
	DocumentID string `json:"document_id"`
	PageNumber int    `json:"page_number"`
	Excerpt    string `json:"excerpt"`
}
```

**Step 4: Run test to verify it passes**

Run:
```bash
go test ./internal/agreement/... -v
```

Expected: PASS

**Step 5: Commit**

```bash
git add internal/agreement/
git commit -m "feat(agreement): add Agreement, Document, and Analysis types"
```

---

## Task 8: PDF Text Extractor - Interface

**Files:**
- Create: `internal/pdf/extractor.go`
- Create: `internal/pdf/extractor_test.go`

**Step 1: Write the failing test for Extractor interface**

Create `internal/pdf/extractor_test.go`:
```go
package pdf

import (
	"testing"
)

func TestExtractionResultStructure(t *testing.T) {
	result := ExtractionResult{
		Text:      "Sample extracted text from page 1",
		PageCount: 5,
		Pages: []PageText{
			{Number: 1, Text: "Page 1 content"},
			{Number: 2, Text: "Page 2 content"},
		},
	}

	if result.PageCount != 5 {
		t.Errorf("expected PageCount 5, got %d", result.PageCount)
	}
	if len(result.Pages) != 2 {
		t.Errorf("expected 2 pages, got %d", len(result.Pages))
	}
	if result.Pages[0].Number != 1 {
		t.Errorf("expected page number 1, got %d", result.Pages[0].Number)
	}
}
```

**Step 2: Run test to verify it fails**

Run:
```bash
go test ./internal/pdf/... -v
```

Expected: FAIL - ExtractionResult not defined

**Step 3: Write minimal implementation**

Create `internal/pdf/extractor.go`:
```go
package pdf

// ExtractionResult holds the extracted text from a PDF
type ExtractionResult struct {
	Text      string     `json:"text"`       // Full text concatenated
	PageCount int        `json:"page_count"`
	Pages     []PageText `json:"pages"`
}

// PageText holds text for a single page
type PageText struct {
	Number int    `json:"number"`
	Text   string `json:"text"`
}

// Extractor defines the interface for PDF text extraction
type Extractor interface {
	Extract(pdfData []byte) (*ExtractionResult, error)
}
```

**Step 4: Run test to verify it passes**

Run:
```bash
go test ./internal/pdf/... -v
```

Expected: PASS

**Step 5: Commit**

```bash
git add internal/pdf/
git commit -m "feat(pdf): add ExtractionResult types and Extractor interface"
```

---

## Task 9: PDF Extractor Implementation

**Files:**
- Create: `internal/pdf/pdfcpu_extractor.go`
- Modify: `internal/pdf/extractor_test.go`
- Create: `internal/pdf/testdata/sample.pdf`

**Step 1: Add pdfcpu dependency**

Run:
```bash
go get github.com/pdfcpu/pdfcpu/pkg/api
go get github.com/pdfcpu/pdfcpu/pkg/pdfcpu/model
```

**Step 2: Create a simple test PDF (we'll use a minimal PDF)**

Create `internal/pdf/testdata/` directory:
```bash
mkdir -p internal/pdf/testdata
```

Note: For testing, we'll create a test that uses pdfcpu to generate a simple PDF, or we'll test with error cases first.

**Step 3: Write the failing test**

Add to `internal/pdf/extractor_test.go`:
```go
func TestPdfcpuExtractor_InvalidPDF(t *testing.T) {
	extractor := NewPdfcpuExtractor()

	// Test with invalid PDF data
	_, err := extractor.Extract([]byte("not a pdf"))
	if err == nil {
		t.Error("expected error for invalid PDF data")
	}
}

func TestPdfcpuExtractor_EmptyInput(t *testing.T) {
	extractor := NewPdfcpuExtractor()

	_, err := extractor.Extract([]byte{})
	if err == nil {
		t.Error("expected error for empty input")
	}
}

func TestPdfcpuExtractor_NilInput(t *testing.T) {
	extractor := NewPdfcpuExtractor()

	_, err := extractor.Extract(nil)
	if err == nil {
		t.Error("expected error for nil input")
	}
}
```

**Step 4: Run test to verify it fails**

Run:
```bash
go test ./internal/pdf/... -v
```

Expected: FAIL - NewPdfcpuExtractor not defined

**Step 5: Write minimal implementation**

Create `internal/pdf/pdfcpu_extractor.go`:
```go
package pdf

import (
	"bytes"
	"errors"
	"fmt"
	"strings"

	"github.com/pdfcpu/pdfcpu/pkg/api"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/model"
)

// PdfcpuExtractor implements Extractor using pdfcpu library
type PdfcpuExtractor struct{}

// NewPdfcpuExtractor creates a new PdfcpuExtractor
func NewPdfcpuExtractor() *PdfcpuExtractor {
	return &PdfcpuExtractor{}
}

// Extract extracts text from PDF data
func (e *PdfcpuExtractor) Extract(pdfData []byte) (*ExtractionResult, error) {
	if pdfData == nil || len(pdfData) == 0 {
		return nil, errors.New("empty or nil PDF data")
	}

	reader := bytes.NewReader(pdfData)

	// Validate it's a PDF
	conf := model.NewDefaultConfiguration()
	ctx, err := api.ReadContext(reader, conf)
	if err != nil {
		return nil, fmt.Errorf("failed to read PDF: %w", err)
	}

	pageCount := ctx.PageCount

	// Extract text from each page
	var pages []PageText
	var allText strings.Builder

	for i := 1; i <= pageCount; i++ {
		reader.Reset(pdfData)
		var buf bytes.Buffer

		if err := api.ExtractContentSinglePage(reader, &buf, i, conf); err != nil {
			// If text extraction fails for a page, continue with empty text
			pages = append(pages, PageText{Number: i, Text: ""})
			continue
		}

		pageText := buf.String()
		pages = append(pages, PageText{Number: i, Text: pageText})
		allText.WriteString(pageText)
		allText.WriteString("\n")
	}

	return &ExtractionResult{
		Text:      allText.String(),
		PageCount: pageCount,
		Pages:     pages,
	}, nil
}
```

**Step 6: Run test to verify it passes**

Run:
```bash
go test ./internal/pdf/... -v
```

Expected: PASS

**Step 7: Commit**

```bash
git add internal/pdf/ go.mod go.sum
git commit -m "feat(pdf): add PdfcpuExtractor implementation"
```

---

## Task 10: HTTP Server Foundation

**Files:**
- Create: `internal/server/server.go`
- Create: `internal/server/server_test.go`

**Step 1: Add chi router dependency**

Run:
```bash
go get github.com/go-chi/chi/v5
go get github.com/go-chi/cors
```

**Step 2: Write the failing test**

Create `internal/server/server_test.go`:
```go
package server

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHealthEndpoint(t *testing.T) {
	srv := New(":8080")

	req := httptest.NewRequest("GET", "/api/health", nil)
	w := httptest.NewRecorder()

	srv.router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", w.Code)
	}
}
```

**Step 3: Run test to verify it fails**

Run:
```bash
go test ./internal/server/... -v
```

Expected: FAIL - New function not defined

**Step 4: Write minimal implementation**

Create `internal/server/server.go`:
```go
package server

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
)

// Server holds the HTTP server configuration
type Server struct {
	addr   string
	router *chi.Mux
}

// New creates a new Server instance
func New(addr string) *Server {
	r := chi.NewRouter()

	// Middleware
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{"*"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Content-Type"},
		AllowCredentials: false,
		MaxAge:           300,
	}))

	s := &Server{
		addr:   addr,
		router: r,
	}

	s.routes()
	return s
}

func (s *Server) routes() {
	s.router.Get("/api/health", s.handleHealth)
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}

// Start begins listening for HTTP requests
func (s *Server) Start() error {
	return http.ListenAndServe(s.addr, s.router)
}
```

**Step 5: Run test to verify it passes**

Run:
```bash
go test ./internal/server/... -v
```

Expected: PASS

**Step 6: Commit**

```bash
git add internal/server/ go.mod go.sum
git commit -m "feat(server): add HTTP server with health endpoint"
```

---

## Task 11: File Upload Endpoint

**Files:**
- Modify: `internal/server/server.go`
- Modify: `internal/server/server_test.go`
- Create: `internal/server/handlers.go`

**Step 1: Write the failing test for upload**

Add to `internal/server/server_test.go`:
```go
import (
	"bytes"
	"mime/multipart"
	"io"
)

func TestUploadEndpoint(t *testing.T) {
	srv := New(":8080")

	// Create a multipart form with a fake PDF
	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)

	part, err := writer.CreateFormFile("files", "test.pdf")
	if err != nil {
		t.Fatal(err)
	}
	// Write minimal PDF header (not valid PDF, just for testing the endpoint accepts files)
	part.Write([]byte("%PDF-1.4 test content"))
	writer.Close()

	req := httptest.NewRequest("POST", "/api/upload", body)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	w := httptest.NewRecorder()

	srv.router.ServeHTTP(w, req)

	// Should accept the upload (even if PDF parsing fails, endpoint works)
	if w.Code != http.StatusOK && w.Code != http.StatusBadRequest {
		t.Errorf("expected status 200 or 400, got %d", w.Code)
	}
}

func TestUploadEndpoint_NoFiles(t *testing.T) {
	srv := New(":8080")

	req := httptest.NewRequest("POST", "/api/upload", nil)
	w := httptest.NewRecorder()

	srv.router.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected status 400 for no files, got %d", w.Code)
	}
}
```

**Step 2: Run test to verify it fails**

Run:
```bash
go test ./internal/server/... -v
```

Expected: FAIL - /api/upload route not found (404)

**Step 3: Write implementation**

Create `internal/server/handlers.go`:
```go
package server

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/jonmunkholm/contractsummary/internal/agreement"
	"github.com/jonmunkholm/contractsummary/internal/pdf"
)

// UploadResponse contains the response after uploading files
type UploadResponse struct {
	Success   bool                 `json:"success"`
	Message   string               `json:"message"`
	Documents []DocumentInfo       `json:"documents,omitempty"`
	Errors    []string             `json:"errors,omitempty"`
}

// DocumentInfo provides info about an uploaded document
type DocumentInfo struct {
	ID        string `json:"id"`
	Filename  string `json:"filename"`
	PageCount int    `json:"page_count"`
	TextLength int   `json:"text_length"`
}

func (s *Server) handleUpload(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	// Parse multipart form (32MB max)
	if err := r.ParseMultipartForm(32 << 20); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(UploadResponse{
			Success: false,
			Message: "Failed to parse form data",
			Errors:  []string{err.Error()},
		})
		return
	}

	files := r.MultipartForm.File["files"]
	if len(files) == 0 {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(UploadResponse{
			Success: false,
			Message: "No files uploaded",
		})
		return
	}

	extractor := pdf.NewPdfcpuExtractor()
	var documents []DocumentInfo
	var errors []string

	for i, fileHeader := range files {
		file, err := fileHeader.Open()
		if err != nil {
			errors = append(errors, fmt.Sprintf("%s: failed to open", fileHeader.Filename))
			continue
		}
		defer file.Close()

		data, err := io.ReadAll(file)
		if err != nil {
			errors = append(errors, fmt.Sprintf("%s: failed to read", fileHeader.Filename))
			continue
		}

		result, err := extractor.Extract(data)
		if err != nil {
			errors = append(errors, fmt.Sprintf("%s: %v", fileHeader.Filename, err))
			continue
		}

		doc := agreement.Document{
			ID:            fmt.Sprintf("doc-%d", i+1),
			Filename:      fileHeader.Filename,
			Type:          agreement.DocTypeOther, // TODO: detect type
			ExtractedText: result.Text,
			PageCount:     result.PageCount,
			RawPDF:        data,
		}

		// Store in current agreement (we'll add this later)
		_ = doc

		documents = append(documents, DocumentInfo{
			ID:         doc.ID,
			Filename:   doc.Filename,
			PageCount:  result.PageCount,
			TextLength: len(result.Text),
		})
	}

	success := len(documents) > 0
	message := fmt.Sprintf("Processed %d of %d files", len(documents), len(files))

	if !success {
		w.WriteHeader(http.StatusBadRequest)
	}

	json.NewEncoder(w).Encode(UploadResponse{
		Success:   success,
		Message:   message,
		Documents: documents,
		Errors:    errors,
	})
}
```

Update `internal/server/server.go` routes function:
```go
func (s *Server) routes() {
	s.router.Get("/api/health", s.handleHealth)
	s.router.Post("/api/upload", s.handleUpload)
}
```

**Step 4: Run test to verify it passes**

Run:
```bash
go test ./internal/server/... -v
```

Expected: PASS

**Step 5: Commit**

```bash
git add internal/server/
git commit -m "feat(server): add file upload endpoint with PDF extraction"
```

---

## Task 12: Wire Up Main Entry Point

**Files:**
- Modify: `cmd/contractsummary/main.go`

**Step 1: Update main.go to start the server**

Update `cmd/contractsummary/main.go`:
```go
package main

import (
	"fmt"
	"log"
	"os"
	"os/exec"
	"runtime"

	"github.com/jonmunkholm/contractsummary/internal/config"
	"github.com/jonmunkholm/contractsummary/internal/server"
)

func main() {
	fmt.Println("ContractSummary starting...")

	// Try to load config (optional at this stage)
	cfg, err := config.Load("config.json")
	if err != nil {
		log.Printf("Warning: Could not load config.json: %v", err)
		log.Println("Using defaults...")
		cfg = &config.Config{
			DefaultTemplate: "revenue-asc606",
			OutputFolder:    "./exports",
			Model:           "gemini-1.5-pro",
		}
	} else {
		log.Printf("Loaded config: template=%s, model=%s", cfg.DefaultTemplate, cfg.Model)
	}

	addr := ":8080"
	log.Printf("Starting server on http://localhost%s", addr)

	// Open browser
	go openBrowser("http://localhost" + addr)

	srv := server.New(addr)
	if err := srv.Start(); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}

func openBrowser(url string) {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		cmd = exec.Command("open", url)
	case "linux":
		cmd = exec.Command("xdg-open", url)
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
	}
	if cmd != nil {
		cmd.Start()
	}
}
```

**Step 2: Verify it compiles**

Run:
```bash
go build -o contractsummary ./cmd/contractsummary
```

Expected: Binary created successfully

**Step 3: Test it runs (will need Ctrl+C to stop)**

Run:
```bash
./contractsummary &
sleep 2
curl http://localhost:8080/api/health
kill %1
```

Expected: `{"status":"ok"}`

**Step 4: Commit**

```bash
git add cmd/contractsummary/
git commit -m "feat: wire up main entry point with server startup"
```

---

## Task 13: Create Example Config and Template

**Files:**
- Create: `config.example.json`
- Create: `templates/revenue-asc606.json`

**Step 1: Create example config**

Create `config.example.json`:
```json
{
  "api_key": "YOUR_VERTEX_AI_API_KEY",
  "default_template": "revenue-asc606",
  "output_folder": "./exports",
  "model": "gemini-1.5-pro"
}
```

**Step 2: Create the ASC 606 template (first 3 sections as MVP)**

Create `templates/revenue-asc606.json`:
```json
{
  "name": "Revenue Recognition (ASC 606)",
  "description": "SaaS/MSA contract analysis for revenue accounting",
  "version": "1.0",
  "sections": [
    {
      "id": "contract_identification",
      "title": "1. Contract Identification (ASC 606-10-25-1)",
      "items": [
        {
          "id": "approval_commitment",
          "prompt": "Is there approval and commitment from all parties? Look for signature blocks and execution dates.",
          "guidance": "Check for signature pages, countersignatures, and effective date clauses",
          "output_type": "yes_no_na",
          "required": true
        },
        {
          "id": "party_rights",
          "prompt": "Are each party's rights regarding goods/services clearly identified?",
          "guidance": "Look for sections defining deliverables, scope of services, and party obligations",
          "output_type": "yes_no_na",
          "required": true
        },
        {
          "id": "payment_terms",
          "prompt": "What are the payment terms? Extract due dates, frequency, and accepted methods.",
          "guidance": "Look for payment sections, invoicing terms, Net 30/60/90 references",
          "output_type": "text_extraction",
          "required": true
        },
        {
          "id": "commercial_substance",
          "prompt": "Does the contract have commercial substance (risk, timing, or amount of cash flows expected to change)?",
          "guidance": "Consider if the arrangement is expected to result in actual business activity",
          "output_type": "yes_no_na",
          "required": true
        },
        {
          "id": "collectibility",
          "prompt": "Is collectibility probable? What evidence exists regarding the customer's ability and intent to pay?",
          "guidance": "Look for credit terms, payment history references, or financial condition indicators",
          "output_type": "text_extraction",
          "required": true
        },
        {
          "id": "contract_term",
          "prompt": "What is the contract term? Extract start date, end date, and duration.",
          "guidance": "Look for term/duration sections, effective dates, and expiration provisions",
          "output_type": "text_extraction",
          "required": true
        },
        {
          "id": "auto_renewal",
          "prompt": "Are there auto-renewal provisions? If so, what are the terms?",
          "guidance": "Look for automatic renewal clauses, evergreen provisions, notice requirements",
          "output_type": "text_extraction",
          "required": false
        }
      ]
    },
    {
      "id": "performance_obligations",
      "title": "2. Performance Obligation Identification (ASC 606-10-25-14)",
      "items": [
        {
          "id": "distinct_goods_services",
          "prompt": "List all distinct goods and services promised in the contract.",
          "guidance": "Identify software licenses, services, support, training, implementation, hosting",
          "output_type": "text_extraction",
          "required": true
        },
        {
          "id": "software_license",
          "prompt": "Is there a software license? If so, is it on-premise, SaaS/hosted, perpetual, or term-based?",
          "guidance": "Distinguish between on-premise licenses (ASC 606) and hosted SaaS (service)",
          "output_type": "text_extraction",
          "required": true
        },
        {
          "id": "implementation_services",
          "prompt": "Are implementation or setup services included? Are they distinct from other deliverables?",
          "guidance": "Consider if customer can benefit from services independently or with readily available resources",
          "output_type": "text_extraction",
          "required": true
        },
        {
          "id": "support_maintenance",
          "prompt": "Is maintenance and support (PCS) included? What does it cover and for how long?",
          "guidance": "Look for support levels, SLAs, update/upgrade provisions, help desk terms",
          "output_type": "text_extraction",
          "required": true
        },
        {
          "id": "professional_services",
          "prompt": "Are professional services (consulting, training, customization) included?",
          "guidance": "Identify any time-and-materials or fixed-fee service components",
          "output_type": "text_extraction",
          "required": false
        },
        {
          "id": "series_guidance",
          "prompt": "Do any services qualify as a series of distinct goods/services that are substantially the same with the same pattern of transfer?",
          "guidance": "Consider recurring services like monthly hosting or support",
          "output_type": "yes_no_na",
          "required": false
        }
      ]
    },
    {
      "id": "transaction_price",
      "title": "3. Transaction Price Determination (ASC 606-10-32-2)",
      "items": [
        {
          "id": "fixed_consideration",
          "prompt": "What is the fixed consideration (base fees, flat rates)? Extract all fixed amounts.",
          "guidance": "Look for subscription fees, license fees, one-time charges",
          "output_type": "text_extraction",
          "required": true
        },
        {
          "id": "variable_consideration",
          "prompt": "Is there variable consideration? Identify all forms: volume discounts, usage-based fees, performance bonuses, SLA credits, rebates.",
          "guidance": "Look for per-unit pricing, tiered pricing, usage metrics, penalty clauses",
          "output_type": "text_extraction",
          "required": true
        },
        {
          "id": "variable_constraint",
          "prompt": "For any variable consideration, is it highly probable that a significant revenue reversal will not occur?",
          "guidance": "Consider estimation uncertainty and factors affecting variability",
          "output_type": "text_extraction",
          "required": true
        },
        {
          "id": "financing_component",
          "prompt": "Is there a significant financing component? Are payment terms greater than one year from performance?",
          "guidance": "Look for extended payment terms, prepayment discounts, or deferred payment arrangements",
          "output_type": "yes_no_na",
          "required": true
        },
        {
          "id": "noncash_consideration",
          "prompt": "Is there any non-cash consideration (barter, equity, etc.)?",
          "guidance": "Look for exchange arrangements or equity-based payments",
          "output_type": "yes_no_na",
          "required": false
        }
      ]
    }
  ]
}
```

**Step 3: Commit**

```bash
git add config.example.json templates/
git commit -m "feat: add example config and ASC 606 template (first 3 sections)"
```

---

## Task 14: Initialize Vue Frontend

**Files:**
- Create: `frontend/package.json`
- Create: `frontend/vite.config.js`
- Create: `frontend/index.html`
- Create: `frontend/src/main.js`
- Create: `frontend/src/App.vue`

**Step 1: Initialize Vue project with Vite**

Run:
```bash
cd frontend
npm create vite@latest . -- --template vue
```

When prompted, select:
- Framework: Vue
- Variant: JavaScript

**Step 2: Install dependencies**

Run:
```bash
npm install
```

**Step 3: Verify it runs**

Run:
```bash
npm run dev
```

Expected: Vite dev server starts, shows URL

Stop with Ctrl+C.

**Step 4: Commit**

```bash
cd ..
git add frontend/
git commit -m "feat(frontend): initialize Vue 3 project with Vite"
```

---

## Task 15: Create Upload Component

**Files:**
- Create: `frontend/src/components/FileUpload.vue`
- Modify: `frontend/src/App.vue`

**Step 1: Create FileUpload component**

Create `frontend/src/components/FileUpload.vue`:
```vue
<template>
  <div
    class="upload-zone"
    :class="{ 'drag-over': isDragging }"
    @dragover.prevent="isDragging = true"
    @dragleave.prevent="isDragging = false"
    @drop.prevent="handleDrop"
    @click="openFileDialog"
  >
    <input
      type="file"
      ref="fileInput"
      multiple
      accept=".pdf"
      @change="handleFileSelect"
      style="display: none"
    />

    <div v-if="!uploading">
      <p class="upload-icon">📄</p>
      <p class="upload-text">Drag & drop PDF files here</p>
      <p class="upload-subtext">or click to browse</p>
    </div>

    <div v-else>
      <p class="upload-text">Uploading...</p>
      <progress :value="progress" max="100"></progress>
    </div>
  </div>

  <div v-if="error" class="error-message">
    {{ error }}
  </div>

  <div v-if="documents.length > 0" class="document-list">
    <h3>Uploaded Documents</h3>
    <ul>
      <li v-for="doc in documents" :key="doc.id">
        {{ doc.filename }} ({{ doc.page_count }} pages)
      </li>
    </ul>
  </div>
</template>

<script setup>
import { ref } from 'vue'

const emit = defineEmits(['uploaded'])

const fileInput = ref(null)
const isDragging = ref(false)
const uploading = ref(false)
const progress = ref(0)
const error = ref(null)
const documents = ref([])

function openFileDialog() {
  fileInput.value.click()
}

function handleFileSelect(event) {
  const files = event.target.files
  if (files.length > 0) {
    uploadFiles(files)
  }
}

function handleDrop(event) {
  isDragging.value = false
  const files = event.dataTransfer.files
  if (files.length > 0) {
    uploadFiles(files)
  }
}

async function uploadFiles(files) {
  uploading.value = true
  progress.value = 0
  error.value = null

  const formData = new FormData()
  for (const file of files) {
    if (file.type === 'application/pdf' || file.name.endsWith('.pdf')) {
      formData.append('files', file)
    }
  }

  try {
    const response = await fetch('/api/upload', {
      method: 'POST',
      body: formData
    })

    const result = await response.json()

    if (result.success) {
      documents.value = [...documents.value, ...result.documents]
      emit('uploaded', documents.value)
    } else {
      error.value = result.message + (result.errors?.length ? ': ' + result.errors.join(', ') : '')
    }
  } catch (e) {
    error.value = 'Upload failed: ' + e.message
  } finally {
    uploading.value = false
    progress.value = 100
  }
}
</script>

<style scoped>
.upload-zone {
  border: 2px dashed #ccc;
  border-radius: 8px;
  padding: 40px;
  text-align: center;
  cursor: pointer;
  transition: all 0.2s;
}

.upload-zone:hover,
.upload-zone.drag-over {
  border-color: #4a90d9;
  background-color: #f0f7ff;
}

.upload-icon {
  font-size: 48px;
  margin-bottom: 10px;
}

.upload-text {
  font-size: 18px;
  color: #333;
  margin: 0;
}

.upload-subtext {
  font-size: 14px;
  color: #666;
  margin-top: 5px;
}

.error-message {
  color: #d32f2f;
  background-color: #ffebee;
  padding: 10px;
  border-radius: 4px;
  margin-top: 10px;
}

.document-list {
  margin-top: 20px;
  text-align: left;
}

.document-list h3 {
  margin-bottom: 10px;
}

.document-list ul {
  list-style: none;
  padding: 0;
}

.document-list li {
  padding: 8px;
  background: #f5f5f5;
  margin-bottom: 4px;
  border-radius: 4px;
}

progress {
  width: 100%;
  height: 20px;
}
</style>
```

**Step 2: Update App.vue**

Update `frontend/src/App.vue`:
```vue
<template>
  <div class="app">
    <header>
      <h1>ContractSummary</h1>
      <p>Revenue Recognition Contract Analysis Tool</p>
    </header>

    <main>
      <section class="upload-section">
        <h2>Upload Contract Documents</h2>
        <FileUpload @uploaded="handleUploaded" />
      </section>

      <section v-if="documents.length > 0" class="action-section">
        <button class="analyze-btn" @click="startAnalysis" :disabled="analyzing">
          {{ analyzing ? 'Analyzing...' : 'Analyze Contracts' }}
        </button>
      </section>
    </main>
  </div>
</template>

<script setup>
import { ref } from 'vue'
import FileUpload from './components/FileUpload.vue'

const documents = ref([])
const analyzing = ref(false)

function handleUploaded(docs) {
  documents.value = docs
}

function startAnalysis() {
  analyzing.value = true
  // TODO: Call analysis API
  console.log('Starting analysis for', documents.value.length, 'documents')
}
</script>

<style>
* {
  box-sizing: border-box;
  margin: 0;
  padding: 0;
}

body {
  font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, Oxygen, Ubuntu, sans-serif;
  background-color: #f5f5f5;
  color: #333;
}

.app {
  max-width: 900px;
  margin: 0 auto;
  padding: 20px;
}

header {
  text-align: center;
  margin-bottom: 40px;
}

header h1 {
  font-size: 32px;
  color: #1a1a1a;
}

header p {
  color: #666;
  margin-top: 5px;
}

main {
  background: white;
  border-radius: 8px;
  padding: 30px;
  box-shadow: 0 2px 4px rgba(0,0,0,0.1);
}

h2 {
  font-size: 20px;
  margin-bottom: 20px;
  color: #333;
}

.action-section {
  margin-top: 30px;
  text-align: center;
}

.analyze-btn {
  background-color: #4a90d9;
  color: white;
  border: none;
  padding: 12px 32px;
  font-size: 16px;
  border-radius: 6px;
  cursor: pointer;
  transition: background-color 0.2s;
}

.analyze-btn:hover:not(:disabled) {
  background-color: #357abd;
}

.analyze-btn:disabled {
  background-color: #ccc;
  cursor: not-allowed;
}
</style>
```

**Step 3: Build the frontend**

Run:
```bash
cd frontend
npm run build
cd ..
```

**Step 4: Commit**

```bash
git add frontend/
git commit -m "feat(frontend): add FileUpload component with drag-and-drop"
```

---

## Task 16: Embed Frontend in Go Binary

**Files:**
- Modify: `internal/server/server.go`
- Create: `internal/server/static.go`

**Step 1: Create static file handler**

Create `internal/server/static.go`:
```go
package server

import (
	"embed"
	"io/fs"
	"net/http"
)

//go:embed all:dist
var frontendFS embed.FS

// staticHandler returns a handler for serving embedded frontend files
func staticHandler() http.Handler {
	dist, err := fs.Sub(frontendFS, "dist")
	if err != nil {
		panic(err)
	}
	return http.FileServer(http.FS(dist))
}
```

Note: This won't compile yet because there's no `dist` folder in `internal/server`. We need to copy the built frontend there.

**Step 2: Create build script**

Create `build.sh`:
```bash
#!/bin/bash
set -e

echo "Building frontend..."
cd frontend
npm run build
cd ..

echo "Copying frontend to server..."
rm -rf internal/server/dist
cp -r frontend/dist internal/server/dist

echo "Building Go binary..."
go build -o contractsummary ./cmd/contractsummary

echo "Build complete: ./contractsummary"
```

Run:
```bash
chmod +x build.sh
```

**Step 3: Update server.go to serve frontend**

Update `internal/server/server.go`:
```go
package server

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
)

// Server holds the HTTP server configuration
type Server struct {
	addr   string
	router *chi.Mux
}

// New creates a new Server instance
func New(addr string) *Server {
	r := chi.NewRouter()

	// Middleware
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{"*"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Content-Type"},
		AllowCredentials: false,
		MaxAge:           300,
	}))

	s := &Server{
		addr:   addr,
		router: r,
	}

	s.routes()
	return s
}

func (s *Server) routes() {
	// API routes
	s.router.Route("/api", func(r chi.Router) {
		r.Get("/health", s.handleHealth)
		r.Post("/upload", s.handleUpload)
	})

	// Serve frontend for all other routes
	s.router.Handle("/*", staticHandler())
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}

// Start begins listening for HTTP requests
func (s *Server) Start() error {
	return http.ListenAndServe(s.addr, s.router)
}
```

**Step 4: Run build script**

Run:
```bash
./build.sh
```

Expected: Binary created with embedded frontend

**Step 5: Test the full application**

Run:
```bash
./contractsummary
```

Expected: Browser opens to localhost:8080 showing the upload UI

**Step 6: Commit**

```bash
git add build.sh internal/server/
git commit -m "feat: embed Vue frontend in Go binary"
```

---

## Phase 1 Complete!

**Summary of what was built:**
- Go project structure with internal packages
- Config loader (reads config.json)
- Template loader (reads checklist templates)
- Agreement types (in-memory data model)
- PDF text extractor (using pdfcpu)
- HTTP server with chi router
- File upload endpoint
- Vue 3 frontend with drag-and-drop upload
- Embedded frontend in single Go binary
- Build script for creating distributable

**Deliverable:** Single binary that opens browser, accepts PDF uploads, extracts text

**Next Phase:** Phase 2 - LLM Integration & Analysis
