package llm

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	"golang.org/x/oauth2/google"
)

// ClaudeClient implements the Client interface using Claude on Vertex AI
type ClaudeClient struct {
	project    string
	region     string
	model      string
	httpClient *http.Client
	tokenSrc   func() (string, error)
}

// NewClaudeClient creates a new Claude client for Vertex AI
// If credentialsFile is provided, uses that service account key; otherwise uses Application Default Credentials
func NewClaudeClient(project, region, model, credentialsFile string) (*ClaudeClient, error) {
	ctx := context.Background()
	var creds *google.Credentials
	var err error

	if credentialsFile != "" {
		// Load credentials from file
		data, readErr := os.ReadFile(credentialsFile)
		if readErr != nil {
			return nil, fmt.Errorf("failed to read credentials file: %w", readErr)
		}
		creds, err = google.CredentialsFromJSON(ctx, data, "https://www.googleapis.com/auth/cloud-platform")
		if err != nil {
			return nil, fmt.Errorf("failed to parse credentials file: %w", err)
		}
	} else {
		// Use Application Default Credentials
		creds, err = google.FindDefaultCredentials(ctx, "https://www.googleapis.com/auth/cloud-platform")
		if err != nil {
			return nil, fmt.Errorf("failed to find default credentials: %w", err)
		}
	}

	return &ClaudeClient{
		project: project,
		region:  region,
		model:   model,
		httpClient: &http.Client{
			Timeout: 180 * time.Second, // Increased for PDF processing
		},
		tokenSrc: func() (string, error) {
			token, err := creds.TokenSource.Token()
			if err != nil {
				return "", err
			}
			return token.AccessToken, nil
		},
	}, nil
}

// Analyze sends a text-based request to Claude (legacy method for fallback)
func (c *ClaudeClient) Analyze(ctx context.Context, req AnalysisRequest) (*AnalysisResponse, error) {
	prompt := buildTextPrompt(req)

	claudeReq := claudeRequest{
		AnthropicVersion: "vertex-2023-10-16",
		MaxTokens:        4096,
		Messages: []claudeMessage{
			{
				Role: "user",
				Content: []claudeContent{
					{Type: "text", Text: prompt},
				},
			},
		},
	}

	return c.sendRequest(ctx, claudeReq)
}

// AnalyzeWithPDF sends PDFs directly to Claude using native PDF support
func (c *ClaudeClient) AnalyzeWithPDF(ctx context.Context, req PDFAnalysisRequest) (*AnalysisResponse, error) {
	prompt := buildPDFPrompt(req.Prompt, req.Guidance, req.OutputType, req.PDFDocuments)

	// Build content array with PDFs first, then prompt
	var content []claudeContent
	for _, doc := range req.PDFDocuments {
		pdfBase64 := base64.StdEncoding.EncodeToString(doc.Data)
		content = append(content, claudeContent{
			Type: "document",
			Source: &claudeSource{
				Type:      "base64",
				MediaType: "application/pdf",
				Data:      pdfBase64,
			},
		})
	}
	content = append(content, claudeContent{Type: "text", Text: prompt})

	claudeReq := claudeRequest{
		AnthropicVersion: "vertex-2023-10-16",
		MaxTokens:        4096,
		Messages: []claudeMessage{
			{
				Role:    "user",
				Content: content,
			},
		},
	}

	return c.sendRequest(ctx, claudeReq)
}

// sendRequest handles the common HTTP request logic with retry support
func (c *ClaudeClient) sendRequest(ctx context.Context, claudeReq claudeRequest) (*AnalysisResponse, error) {
	body, err := json.Marshal(claudeReq)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	url := fmt.Sprintf(
		"https://%s-aiplatform.googleapis.com/v1/projects/%s/locations/%s/publishers/anthropic/models/%s:rawPredict",
		c.region, c.project, c.region, c.model,
	)

	cfg := DefaultRetryConfig()

	return WithRetry(ctx, cfg, c.ProviderName(), func() (*AnalysisResponse, int, error) {
		return c.doSingleRequest(ctx, url, body)
	})
}

// doSingleRequest performs a single HTTP request and returns (result, statusCode, error)
func (c *ClaudeClient) doSingleRequest(ctx context.Context, url string, body []byte) (*AnalysisResponse, int, error) {
	httpReq, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewReader(body))
	if err != nil {
		return nil, 0, fmt.Errorf("failed to create request: %w", err)
	}

	token, err := c.tokenSrc()
	if err != nil {
		return nil, 0, fmt.Errorf("failed to get auth token: %w", err)
	}

	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", "Bearer "+token)

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, 0, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, resp.StatusCode, fmt.Errorf("failed to read response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, resp.StatusCode, fmt.Errorf("API error (status %d): %s", resp.StatusCode, string(respBody))
	}

	var claudeResp claudeResponse
	if err := json.Unmarshal(respBody, &claudeResp); err != nil {
		return nil, resp.StatusCode, fmt.Errorf("failed to parse response: %w", err)
	}

	if len(claudeResp.Content) == 0 {
		return nil, resp.StatusCode, fmt.Errorf("empty response from API")
	}

	// Extract text from response
	var responseText string
	for _, content := range claudeResp.Content {
		if content.Type == "text" {
			responseText = content.Text
			break
		}
	}

	if responseText == "" {
		return nil, resp.StatusCode, fmt.Errorf("no text content in response")
	}

	var analysisResp AnalysisResponse
	if err := json.Unmarshal([]byte(responseText), &analysisResp); err != nil {
		return nil, resp.StatusCode, fmt.Errorf("failed to parse analysis response: %w (raw: %s)", err, responseText)
	}

	return &analysisResp, resp.StatusCode, nil
}

// buildTextPrompt creates the prompt for text-based analysis (legacy)
func buildTextPrompt(req AnalysisRequest) string {
	return fmt.Sprintf(`You are a revenue accounting expert analyzing a contract for ASC 606 compliance.

CONTRACT TEXT (with page markers in format [Document: filename | Page: N]):
%s

QUESTION: %s

GUIDANCE: %s

OUTPUT TYPE: %s

Analyze the contract and respond with a JSON object containing:
- "answer": Your answer (for yes_no_na: "Yes", "No", or "N/A"; for text_extraction: the extracted text)
- "confidence": "high", "medium", or "low"
- "citation": {"document_name": "<filename>", "page_number": <int>, "excerpt": "<verbatim quote>"} - IMPORTANT: excerpt MUST be an exact, verbatim quote from the document. Set to null if no relevant text found.
- "reasoning": Brief explanation of your analysis

Respond ONLY with valid JSON, no markdown or explanation.`, req.ContractText, req.Prompt, req.Guidance, req.OutputType)
}

// buildPDFPrompt creates the prompt for native PDF analysis
func buildPDFPrompt(question, guidance, outputType string, docs []PDFDocument) string {
	// Build document list with hashes
	var docList strings.Builder
	for i, doc := range docs {
		if i > 0 {
			docList.WriteString("\n")
		}
		docList.WriteString(fmt.Sprintf("- %s (hash: %s)", doc.Name, doc.Hash))
	}

	return fmt.Sprintf(`You are a revenue accounting expert analyzing contract documents for ASC 606 compliance.

DOCUMENTS PROVIDED (you MUST analyze ALL of these documents together as a complete contract package):
%s

IMPORTANT: These documents form a complete contract arrangement. Information may be spread across multiple documents (e.g., MSA defines terms, SOW defines scope and pricing, amendments modify terms). You must review ALL documents and synthesize information from wherever it appears.

QUESTION: %s

GUIDANCE: %s

OUTPUT TYPE: %s

Analyze ALL the documents together and respond with a JSON object containing:
- "answer": Your answer (for yes_no_na: "Yes", "No", or "N/A"; for text_extraction: the extracted text). Synthesize information from ALL relevant documents.
- "confidence": "high", "medium", or "low"
- "citation": {"document_name": "<exact filename>", "document_hash": "<hash from list above>", "page_number": <int>, "excerpt": "<verbatim quote>"} - IMPORTANT:
  * document_name MUST be one of the exact filenames listed above
  * document_hash MUST be the hash shown next to that filename
  * page_number MUST be the actual page number in that document
  * excerpt MUST be an exact, verbatim quote copied directly from the document
  * Cite the MOST relevant source - this may be from ANY of the documents provided
  * Set citation to null if no relevant text found
- "reasoning": Brief explanation of your analysis (mention which documents contained relevant information)

Respond ONLY with valid JSON, no markdown or explanation.`, docList.String(), question, guidance, outputType)
}

// Claude API types for Vertex AI
type claudeRequest struct {
	AnthropicVersion string          `json:"anthropic_version"`
	MaxTokens        int             `json:"max_tokens"`
	Messages         []claudeMessage `json:"messages"`
}

type claudeMessage struct {
	Role    string          `json:"role"`
	Content []claudeContent `json:"content"`
}

type claudeContent struct {
	Type   string        `json:"type"`
	Text   string        `json:"text,omitempty"`
	Source *claudeSource `json:"source,omitempty"`
}

type claudeSource struct {
	Type      string `json:"type"`       // "base64"
	MediaType string `json:"media_type"` // "application/pdf"
	Data      string `json:"data"`       // base64-encoded PDF
}

type claudeResponse struct {
	Content    []claudeResponseContent `json:"content"`
	StopReason string                  `json:"stop_reason"`
}

type claudeResponseContent struct {
	Type string `json:"type"`
	Text string `json:"text,omitempty"`
}

// AnalyzeBatchWithPDF performs batch analysis of multiple items against PDFs
func (c *ClaudeClient) AnalyzeBatchWithPDF(ctx context.Context, req BatchPDFAnalysisRequest) (*BatchPDFAnalysisResponse, error) {
	prompt := buildBatchPDFPrompt(req.Items, req.SectionTitle, req.PDFDocuments)

	// Build content array with PDFs first, then prompt
	var content []claudeContent
	for _, doc := range req.PDFDocuments {
		pdfBase64 := base64.StdEncoding.EncodeToString(doc.Data)
		content = append(content, claudeContent{
			Type: "document",
			Source: &claudeSource{
				Type:      "base64",
				MediaType: "application/pdf",
				Data:      pdfBase64,
			},
		})
	}
	content = append(content, claudeContent{Type: "text", Text: prompt})

	claudeReq := claudeRequest{
		AnthropicVersion: "vertex-2023-10-16",
		MaxTokens:        8192, // Larger for batch responses
		Messages: []claudeMessage{
			{
				Role:    "user",
				Content: content,
			},
		},
	}

	return c.sendBatchRequest(ctx, claudeReq)
}

// sendBatchRequest handles the HTTP request logic for batch analysis with retry support
func (c *ClaudeClient) sendBatchRequest(ctx context.Context, claudeReq claudeRequest) (*BatchPDFAnalysisResponse, error) {
	body, err := json.Marshal(claudeReq)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	url := fmt.Sprintf(
		"https://%s-aiplatform.googleapis.com/v1/projects/%s/locations/%s/publishers/anthropic/models/%s:rawPredict",
		c.region, c.project, c.region, c.model,
	)

	cfg := DefaultRetryConfig()

	return WithRetry(ctx, cfg, c.ProviderName(), func() (*BatchPDFAnalysisResponse, int, error) {
		return c.doBatchRequest(ctx, url, body)
	})
}

// doBatchRequest performs a single batch HTTP request and returns (result, statusCode, error)
func (c *ClaudeClient) doBatchRequest(ctx context.Context, url string, body []byte) (*BatchPDFAnalysisResponse, int, error) {
	httpReq, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewReader(body))
	if err != nil {
		return nil, 0, fmt.Errorf("failed to create request: %w", err)
	}

	token, err := c.tokenSrc()
	if err != nil {
		return nil, 0, fmt.Errorf("failed to get auth token: %w", err)
	}

	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", "Bearer "+token)

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, 0, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, resp.StatusCode, fmt.Errorf("failed to read response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, resp.StatusCode, fmt.Errorf("API error (status %d): %s", resp.StatusCode, string(respBody))
	}

	var claudeResp claudeResponse
	if err := json.Unmarshal(respBody, &claudeResp); err != nil {
		return nil, resp.StatusCode, fmt.Errorf("failed to parse response: %w", err)
	}

	if len(claudeResp.Content) == 0 {
		return nil, resp.StatusCode, fmt.Errorf("empty response from API")
	}

	// Extract text from response
	var responseText string
	for _, content := range claudeResp.Content {
		if content.Type == "text" {
			responseText = content.Text
			break
		}
	}

	if responseText == "" {
		return nil, resp.StatusCode, fmt.Errorf("no text content in response")
	}

	// Clean up response if wrapped in markdown code blocks
	responseText = strings.TrimPrefix(responseText, "```json")
	responseText = strings.TrimPrefix(responseText, "```")
	responseText = strings.TrimSuffix(responseText, "```")
	responseText = strings.TrimSpace(responseText)

	var batchResp BatchPDFAnalysisResponse
	if err := json.Unmarshal([]byte(responseText), &batchResp); err != nil {
		return nil, resp.StatusCode, fmt.Errorf("failed to parse batch response: %w (raw: %s)", err, responseText)
	}

	return &batchResp, resp.StatusCode, nil
}

// buildBatchPDFPrompt creates the prompt for batch PDF analysis
func buildBatchPDFPrompt(items []BatchItem, sectionTitle string, docs []PDFDocument) string {
	// Build document list with hashes
	var docList strings.Builder
	for i, doc := range docs {
		if i > 0 {
			docList.WriteString("\n")
		}
		docList.WriteString(fmt.Sprintf("- %s (hash: %s)", doc.Name, doc.Hash))
	}

	// Log document list being sent to LLM
	fmt.Printf("[LLM Prompt] Section %s - Documents in prompt:\n%s\n", sectionTitle, docList.String())

	// Build the questions list
	var questions strings.Builder
	for i, item := range items {
		questions.WriteString(fmt.Sprintf(`
ITEM %d:
  ID: %s
  Question: %s
  Guidance: %s
  Output Type: %s
`, i+1, item.ID, item.Prompt, item.Guidance, item.OutputType))
	}

	return fmt.Sprintf(`You are a revenue accounting expert analyzing contract documents for ASC 606 compliance.

DOCUMENTS PROVIDED (you MUST analyze ALL of these documents together as a complete contract package):
%s

IMPORTANT: These documents form a complete contract arrangement. Information may be spread across multiple documents (e.g., MSA defines general terms, SOW/Order Forms define scope and pricing, amendments modify specific terms). You must review ALL documents and synthesize information from wherever it appears.

SECTION: %s

I need you to analyze ALL the documents together and answer ALL of the following questions. Respond with a JSON object containing an "items" array with one response per question.

%s

For EACH item, provide:
- "id": The item ID exactly as provided above
- "answer": Your answer (for yes_no_na: "Yes", "No", or "N/A"; for text_extraction: the extracted text). Synthesize information from ALL relevant documents.
- "confidence": "high", "medium", or "low"
- "citation": {"document_name": "<exact filename>", "document_hash": "<hash from list above>", "page_number": <int>, "excerpt": "<verbatim quote>"} - cite the MOST relevant source from ANY document, or null if not found
- "reasoning": Brief explanation (mention which documents contained relevant information)

Respond with a JSON object in this exact format:
{
  "items": [
    {"id": "1.1", "answer": "...", "confidence": "...", "citation": {...}, "reasoning": "..."},
    {"id": "1.2", "answer": "...", "confidence": "...", "citation": {...}, "reasoning": "..."}
  ]
}

Respond ONLY with valid JSON, no markdown or explanation.`, docList.String(), sectionTitle, questions.String())
}

// ProviderName returns the name of this provider
func (c *ClaudeClient) ProviderName() string {
	return "Vertex AI (Claude)"
}
