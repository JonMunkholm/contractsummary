# Phase 2: LLM Integration & Analysis - Implementation Plan

> **For Claude:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task.

**Goal:** Integrate Vertex AI to analyze uploaded contracts against the ASC 606 template and return structured analysis results.

**Architecture:** LLM client sends contract text + template prompts to Vertex AI, receives structured JSON responses, stores results in Agreement model. Frontend shows progress and triggers analysis.

**Tech Stack:** Go 1.22, Vertex AI (Gemini 1.5 Pro), JSON structured output

---

## Task 1: LLM Client Interface

**Files:**
- Create: `internal/llm/client.go`
- Create: `internal/llm/client_test.go`

**Step 1: Write the failing test for LLM types**

Create `internal/llm/client_test.go`:
```go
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
```

**Step 2: Run test to verify it fails**

Run:
```bash
go test ./internal/llm/... -v
```

Expected: FAIL - types not defined

**Step 3: Write minimal implementation**

Create `internal/llm/client.go`:
```go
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
```

**Step 4: Run test to verify it passes**

Run:
```bash
go test ./internal/llm/... -v
```

Expected: PASS

**Step 5: Commit**

```bash
git add internal/llm/
git commit -m "feat(llm): add LLM client interface and types"
```

---

## Task 2: Vertex AI Client Implementation

**Files:**
- Create: `internal/llm/vertex.go`
- Modify: `internal/llm/client_test.go`

**Step 1: Create test for Vertex client construction**

Add to `internal/llm/client_test.go`:
```go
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
```

**Step 2: Run test to verify it fails**

Run:
```bash
go test ./internal/llm/... -v
```

Expected: FAIL - VertexClient not defined

**Step 3: Write implementation**

Create `internal/llm/vertex.go`:
```go
package llm

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

const (
	vertexAPIURL = "https://generativelanguage.googleapis.com/v1beta/models/%s:generateContent?key=%s"
)

// VertexClient implements the Client interface using Vertex AI / Gemini
type VertexClient struct {
	apiKey     string
	model      string
	httpClient *http.Client
}

// NewVertexClient creates a new Vertex AI client
func NewVertexClient(apiKey, model string) *VertexClient {
	return &VertexClient{
		apiKey: apiKey,
		model:  model,
		httpClient: &http.Client{
			Timeout: 60 * time.Second,
		},
	}
}

// Analyze sends a request to Vertex AI and returns the analysis
func (c *VertexClient) Analyze(ctx context.Context, req AnalysisRequest) (*AnalysisResponse, error) {
	prompt := buildPrompt(req)

	geminiReq := geminiRequest{
		Contents: []geminiContent{
			{
				Parts: []geminiPart{
					{Text: prompt},
				},
			},
		},
		GenerationConfig: geminiGenerationConfig{
			Temperature:     0.1,
			MaxOutputTokens: 2048,
			ResponseMIMEType: "application/json",
		},
	}

	body, err := json.Marshal(geminiReq)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	url := fmt.Sprintf(vertexAPIURL, c.model, c.apiKey)
	httpReq, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API error (status %d): %s", resp.StatusCode, string(respBody))
	}

	var geminiResp geminiResponse
	if err := json.Unmarshal(respBody, &geminiResp); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	if len(geminiResp.Candidates) == 0 || len(geminiResp.Candidates[0].Content.Parts) == 0 {
		return nil, fmt.Errorf("empty response from API")
	}

	var analysisResp AnalysisResponse
	responseText := geminiResp.Candidates[0].Content.Parts[0].Text
	if err := json.Unmarshal([]byte(responseText), &analysisResp); err != nil {
		return nil, fmt.Errorf("failed to parse analysis response: %w", err)
	}

	return &analysisResp, nil
}

func buildPrompt(req AnalysisRequest) string {
	return fmt.Sprintf(`You are a revenue accounting expert analyzing a contract for ASC 606 compliance.

CONTRACT TEXT:
%s

QUESTION: %s

GUIDANCE: %s

OUTPUT TYPE: %s

Analyze the contract and respond with a JSON object containing:
- "answer": Your answer (for yes_no_na: "Yes", "No", or "N/A"; for text_extraction: the extracted text)
- "confidence": "high", "medium", or "low"
- "citation": {"page_number": <int>, "excerpt": "<relevant quote>"} (if applicable)
- "reasoning": Brief explanation of your analysis

Respond ONLY with valid JSON, no markdown or explanation.`, req.ContractText, req.Prompt, req.Guidance, req.OutputType)
}

// Gemini API types
type geminiRequest struct {
	Contents         []geminiContent         `json:"contents"`
	GenerationConfig geminiGenerationConfig  `json:"generationConfig"`
}

type geminiContent struct {
	Parts []geminiPart `json:"parts"`
}

type geminiPart struct {
	Text string `json:"text"`
}

type geminiGenerationConfig struct {
	Temperature      float64 `json:"temperature"`
	MaxOutputTokens  int     `json:"maxOutputTokens"`
	ResponseMIMEType string  `json:"responseMimeType,omitempty"`
}

type geminiResponse struct {
	Candidates []geminiCandidate `json:"candidates"`
}

type geminiCandidate struct {
	Content geminiContent `json:"content"`
}
```

**Step 4: Run test to verify it passes**

Run:
```bash
go test ./internal/llm/... -v
```

Expected: PASS

**Step 5: Commit**

```bash
git add internal/llm/
git commit -m "feat(llm): add Vertex AI client implementation"
```

---

## Task 3: Analysis Orchestrator

**Files:**
- Create: `internal/analysis/orchestrator.go`
- Create: `internal/analysis/orchestrator_test.go`

**Step 1: Write failing test for orchestrator**

Create `internal/analysis/orchestrator_test.go`:
```go
package analysis

import (
	"context"
	"testing"

	"github.com/jonmunkholm/contractsummary/internal/agreement"
	"github.com/jonmunkholm/contractsummary/internal/llm"
	"github.com/jonmunkholm/contractsummary/internal/template"
)

// MockClient for testing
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
}
```

**Step 2: Run test to verify it fails**

Run:
```bash
go test ./internal/analysis/... -v
```

Expected: FAIL - Orchestrator not defined

**Step 3: Write implementation**

Create `internal/analysis/orchestrator.go`:
```go
package analysis

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/jonmunkholm/contractsummary/internal/agreement"
	"github.com/jonmunkholm/contractsummary/internal/llm"
	"github.com/jonmunkholm/contractsummary/internal/template"
)

// ProgressCallback is called during analysis to report progress
type ProgressCallback func(current, total int, message string)

// Orchestrator coordinates the analysis of an agreement against a template
type Orchestrator struct {
	client llm.Client
}

// New creates a new Orchestrator
func New(client llm.Client) *Orchestrator {
	return &Orchestrator{client: client}
}

// Analyze processes all checklist items in the template against the agreement
func (o *Orchestrator) Analyze(
	ctx context.Context,
	agr *agreement.Agreement,
	tmpl *template.Template,
	progress ProgressCallback,
) (*agreement.AnalysisResult, error) {
	// Combine all document text
	var contractText strings.Builder
	for _, doc := range agr.Documents {
		contractText.WriteString(fmt.Sprintf("=== %s ===\n", doc.Filename))
		contractText.WriteString(doc.ExtractedText)
		contractText.WriteString("\n\n")
	}

	fullText := contractText.String()

	// Count total items for progress
	totalItems := 0
	for _, section := range tmpl.Sections {
		totalItems += len(section.Items)
	}

	result := &agreement.AnalysisResult{
		TemplateUsed: tmpl.Name,
		Sections:     make([]agreement.AnalysisSection, 0, len(tmpl.Sections)),
	}

	currentItem := 0
	for _, section := range tmpl.Sections {
		analysisSection := agreement.AnalysisSection{
			ID:    section.ID,
			Title: section.Title,
			Items: make([]agreement.AnalyzedItem, 0, len(section.Items)),
		}

		for _, item := range section.Items {
			currentItem++
			if progress != nil {
				progress(currentItem, totalItems, fmt.Sprintf("Analyzing: %s", item.Prompt))
			}

			// Call LLM for this item
			req := llm.AnalysisRequest{
				ContractText: fullText,
				Prompt:       item.Prompt,
				Guidance:     item.Guidance,
				OutputType:   item.OutputType,
			}

			resp, err := o.client.Analyze(ctx, req)
			if err != nil {
				// Don't fail the whole analysis - mark as low confidence
				resp = &llm.AnalysisResponse{
					Answer:     "Error analyzing",
					Confidence: "low",
					Reasoning:  fmt.Sprintf("Analysis failed: %v", err),
				}
			}

			analyzedItem := agreement.AnalyzedItem{
				ID:            item.ID,
				Prompt:        item.Prompt,
				LLMAnswer:     resp.Answer,
				LLMConfidence: agreement.Confidence(resp.Confidence),
				UserStatus:    agreement.UserStatusPending,
				UserNotes:     "",
				UserOverride:  "",
			}

			if resp.Citation != nil {
				analyzedItem.Citation = &agreement.Citation{
					DocumentID: agr.Documents[0].ID, // TODO: Better document matching
					PageNumber: resp.Citation.PageNumber,
					Excerpt:    resp.Citation.Excerpt,
				}
			}

			analysisSection.Items = append(analysisSection.Items, analyzedItem)
		}

		result.Sections = append(result.Sections, analysisSection)
	}

	result.CompletedAt = time.Now()
	return result, nil
}
```

**Step 4: Run test to verify it passes**

Run:
```bash
go test ./internal/analysis/... -v
```

Expected: PASS

**Step 5: Commit**

```bash
git add internal/analysis/
git commit -m "feat(analysis): add analysis orchestrator"
```

---

## Task 4: Analysis API Endpoint

**Files:**
- Modify: `internal/server/handlers.go`
- Modify: `internal/server/server.go`

**Step 1: Add analyze endpoint to server routes**

Update `internal/server/server.go` routes:
```go
func (s *Server) routes() {
	// API routes
	s.router.Route("/api", func(r chi.Router) {
		r.Get("/health", s.handleHealth)
		r.Post("/upload", s.handleUpload)
		r.Post("/analyze", s.handleAnalyze)
	})

	// Serve frontend for all other routes
	s.router.Handle("/*", staticHandler())
}
```

**Step 2: Add handleAnalyze to handlers.go**

Add to `internal/server/handlers.go`:
```go
// AnalyzeRequest is the request body for /api/analyze
type AnalyzeRequest struct {
	DocumentIDs []string `json:"document_ids"`
}

// AnalyzeResponse is the response for /api/analyze
type AnalyzeResponse struct {
	Success  bool                       `json:"success"`
	Message  string                     `json:"message"`
	Analysis *agreement.AnalysisResult  `json:"analysis,omitempty"`
}

func (s *Server) handleAnalyze(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	// For now, return a placeholder response
	// Full implementation requires wiring up the orchestrator
	resp := AnalyzeResponse{
		Success: false,
		Message: "Analysis endpoint ready - LLM integration pending config",
	}

	json.NewEncoder(w).Encode(resp)
}
```

**Step 3: Verify it compiles**

Run:
```bash
go build ./cmd/contractsummary
```

Expected: Build succeeds

**Step 4: Commit**

```bash
git add internal/server/
git commit -m "feat(server): add analyze API endpoint placeholder"
```

---

## Task 5: Wire Up Analysis with Config

**Files:**
- Modify: `internal/server/server.go`
- Modify: `internal/server/handlers.go`
- Modify: `cmd/contractsummary/main.go`

**Step 1: Update Server to accept dependencies**

Update `internal/server/server.go`:
```go
package server

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	"github.com/jonmunkholm/contractsummary/internal/analysis"
	"github.com/jonmunkholm/contractsummary/internal/config"
	"github.com/jonmunkholm/contractsummary/internal/llm"
	"github.com/jonmunkholm/contractsummary/internal/template"
)

// Server holds the HTTP server configuration
type Server struct {
	addr         string
	router       *chi.Mux
	config       *config.Config
	orchestrator *analysis.Orchestrator
	template     *template.Template
}

// New creates a new Server instance
func New(addr string, cfg *config.Config) *Server {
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
		config: cfg,
	}

	// Initialize LLM client and orchestrator if API key is present
	if cfg != nil && cfg.APIKey != "" {
		llmClient := llm.NewVertexClient(cfg.APIKey, cfg.Model)
		s.orchestrator = analysis.New(llmClient)
	}

	// Load default template
	if cfg != nil && cfg.DefaultTemplate != "" {
		tmpl, err := template.Load("templates/" + cfg.DefaultTemplate + ".json")
		if err == nil {
			s.template = tmpl
		}
	}

	s.routes()
	return s
}

// ... rest of server.go
```

**Step 2: Update main.go to pass config**

Update `cmd/contractsummary/main.go`:
```go
srv := server.New(addr, cfg)
```

**Step 3: Implement full handleAnalyze**

Update handlers.go with full implementation that uses the orchestrator.

**Step 4: Commit**

```bash
git add internal/server/ cmd/contractsummary/
git commit -m "feat: wire up LLM analysis with config and orchestrator"
```

---

## Task 6: Frontend Analysis UI

**Files:**
- Modify: `frontend/src/App.vue`
- Create: `frontend/src/components/AnalysisProgress.vue`

**Step 1: Create AnalysisProgress component**

Create `frontend/src/components/AnalysisProgress.vue`:
```vue
<template>
  <div class="analysis-progress">
    <div class="progress-header">
      <h3>Analyzing Contract...</h3>
      <p class="current-item">{{ currentMessage }}</p>
    </div>
    <div class="progress-bar-container">
      <div class="progress-bar" :style="{ width: progressPercent + '%' }"></div>
    </div>
    <p class="progress-text">{{ current }} of {{ total }} items</p>
  </div>
</template>

<script setup>
import { computed } from 'vue'

const props = defineProps({
  current: { type: Number, default: 0 },
  total: { type: Number, default: 0 },
  currentMessage: { type: String, default: '' }
})

const progressPercent = computed(() => {
  if (props.total === 0) return 0
  return Math.round((props.current / props.total) * 100)
})
</script>

<style scoped>
.analysis-progress {
  padding: 20px;
  background: #f8f9fa;
  border-radius: 8px;
  margin-top: 20px;
}

.progress-header h3 {
  margin: 0 0 10px 0;
  color: #333;
}

.current-item {
  color: #666;
  font-size: 14px;
  margin-bottom: 15px;
}

.progress-bar-container {
  width: 100%;
  height: 8px;
  background: #e0e0e0;
  border-radius: 4px;
  overflow: hidden;
}

.progress-bar {
  height: 100%;
  background: #4a90d9;
  transition: width 0.3s ease;
}

.progress-text {
  margin-top: 10px;
  font-size: 14px;
  color: #666;
  text-align: center;
}
</style>
```

**Step 2: Update App.vue to call analyze API**

Update the `startAnalysis` function in App.vue to call `/api/analyze` and show progress.

**Step 3: Build frontend**

Run:
```bash
cd frontend && npm run build && cd ..
```

**Step 4: Commit**

```bash
git add frontend/
git commit -m "feat(frontend): add analysis progress UI"
```

---

## Task 7: End-to-End Integration Test

**Files:**
- Manual testing

**Step 1: Rebuild the application**

Run:
```bash
./build.sh
```

**Step 2: Create test config**

Create `config.json`:
```json
{
  "api_key": "YOUR_ACTUAL_API_KEY",
  "default_template": "revenue-asc606",
  "output_folder": "./exports",
  "model": "gemini-1.5-pro"
}
```

**Step 3: Run and test**

Run:
```bash
./contractsummary
```

Test:
1. Upload a sample PDF
2. Click "Analyze Contracts"
3. Verify progress shows
4. Verify results returned

**Step 4: Final commit**

```bash
git add .
git commit -m "feat: complete Phase 2 - LLM integration"
```

---

## Phase 2 Summary

After completing all tasks, the application will:

1. ✅ Accept PDF uploads (Phase 1)
2. ✅ Extract text from PDFs (Phase 1)
3. 🆕 Send contract text to Vertex AI with template prompts
4. 🆕 Parse structured JSON responses
5. 🆕 Store analysis results in Agreement model
6. 🆕 Show progress during analysis
7. 🆕 Return analysis results to frontend

**Next:** Phase 3 - Review Interface (Table View + Detail View)
