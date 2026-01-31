package llm

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

const anthropicAPIURL = "https://api.anthropic.com/v1/messages"
const anthropicVersion = "2023-06-01"

// AnthropicClient implements the Client interface using the Anthropic API directly
type AnthropicClient struct {
	apiKey     string
	model      string
	httpClient *http.Client
}

// NewAnthropicClient creates a new Anthropic API client
func NewAnthropicClient(apiKey, model string) (*AnthropicClient, error) {
	if apiKey == "" {
		return nil, fmt.Errorf("anthropic API key is required")
	}

	return &AnthropicClient{
		apiKey: apiKey,
		model:  model,
		httpClient: &http.Client{
			Timeout: 180 * time.Second,
		},
	}, nil
}

// Analyze sends a text-based request to Claude (legacy method for fallback)
func (c *AnthropicClient) Analyze(ctx context.Context, req AnalysisRequest) (*AnalysisResponse, error) {
	prompt := buildTextPrompt(req)

	anthropicReq := anthropicRequest{
		Model:     c.model,
		MaxTokens: 4096,
		Messages: []anthropicMessage{
			{
				Role: "user",
				Content: []anthropicContent{
					{Type: "text", Text: prompt},
				},
			},
		},
	}

	return c.sendRequest(ctx, anthropicReq)
}

// AnalyzeWithPDF sends PDFs directly to Claude using native PDF support
func (c *AnthropicClient) AnalyzeWithPDF(ctx context.Context, req PDFAnalysisRequest) (*AnalysisResponse, error) {
	prompt := buildPDFPrompt(req.Prompt, req.Guidance, req.OutputType, req.PDFDocuments)

	// Build content array with PDFs first, then prompt
	var content []anthropicContent
	for _, doc := range req.PDFDocuments {
		pdfBase64 := base64.StdEncoding.EncodeToString(doc.Data)
		content = append(content, anthropicContent{
			Type: "document",
			Source: &anthropicSource{
				Type:      "base64",
				MediaType: "application/pdf",
				Data:      pdfBase64,
			},
		})
	}
	content = append(content, anthropicContent{Type: "text", Text: prompt})

	anthropicReq := anthropicRequest{
		Model:     c.model,
		MaxTokens: 4096,
		Messages: []anthropicMessage{
			{
				Role:    "user",
				Content: content,
			},
		},
	}

	return c.sendRequest(ctx, anthropicReq)
}

// sendRequest handles the common HTTP request logic
func (c *AnthropicClient) sendRequest(ctx context.Context, anthropicReq anthropicRequest) (*AnalysisResponse, error) {
	body, err := json.Marshal(anthropicReq)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, "POST", anthropicAPIURL, bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("x-api-key", c.apiKey)
	httpReq.Header.Set("anthropic-version", anthropicVersion)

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

	var anthropicResp anthropicResponse
	if err := json.Unmarshal(respBody, &anthropicResp); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	if len(anthropicResp.Content) == 0 {
		return nil, fmt.Errorf("empty response from API")
	}

	// Extract text from response
	var responseText string
	for _, content := range anthropicResp.Content {
		if content.Type == "text" {
			responseText = content.Text
			break
		}
	}

	if responseText == "" {
		return nil, fmt.Errorf("no text content in response")
	}

	var analysisResp AnalysisResponse
	if err := json.Unmarshal([]byte(responseText), &analysisResp); err != nil {
		return nil, fmt.Errorf("failed to parse analysis response: %w (raw: %s)", err, responseText)
	}

	return &analysisResp, nil
}

// AnalyzeBatchWithPDF performs batch analysis of multiple items against PDFs
func (c *AnthropicClient) AnalyzeBatchWithPDF(ctx context.Context, req BatchPDFAnalysisRequest) (*BatchPDFAnalysisResponse, error) {
	prompt := buildBatchPDFPrompt(req.Items, req.SectionTitle, req.PDFDocuments)

	// Build content array with PDFs first, then prompt
	var content []anthropicContent
	for _, doc := range req.PDFDocuments {
		pdfBase64 := base64.StdEncoding.EncodeToString(doc.Data)
		content = append(content, anthropicContent{
			Type: "document",
			Source: &anthropicSource{
				Type:      "base64",
				MediaType: "application/pdf",
				Data:      pdfBase64,
			},
		})
	}
	content = append(content, anthropicContent{Type: "text", Text: prompt})

	anthropicReq := anthropicRequest{
		Model:     c.model,
		MaxTokens: 8192, // Larger for batch responses
		Messages: []anthropicMessage{
			{
				Role:    "user",
				Content: content,
			},
		},
	}

	return c.sendBatchRequest(ctx, anthropicReq)
}

// sendBatchRequest handles the HTTP request logic for batch analysis
func (c *AnthropicClient) sendBatchRequest(ctx context.Context, anthropicReq anthropicRequest) (*BatchPDFAnalysisResponse, error) {
	body, err := json.Marshal(anthropicReq)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, "POST", anthropicAPIURL, bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("x-api-key", c.apiKey)
	httpReq.Header.Set("anthropic-version", anthropicVersion)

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

	var anthropicResp anthropicResponse
	if err := json.Unmarshal(respBody, &anthropicResp); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	if len(anthropicResp.Content) == 0 {
		return nil, fmt.Errorf("empty response from API")
	}

	// Extract text from response
	var responseText string
	for _, content := range anthropicResp.Content {
		if content.Type == "text" {
			responseText = content.Text
			break
		}
	}

	if responseText == "" {
		return nil, fmt.Errorf("no text content in response")
	}

	// Clean up response if wrapped in markdown code blocks
	responseText = strings.TrimPrefix(responseText, "```json")
	responseText = strings.TrimPrefix(responseText, "```")
	responseText = strings.TrimSuffix(responseText, "```")
	responseText = strings.TrimSpace(responseText)

	var batchResp BatchPDFAnalysisResponse
	if err := json.Unmarshal([]byte(responseText), &batchResp); err != nil {
		return nil, fmt.Errorf("failed to parse batch response: %w (raw: %s)", err, responseText)
	}

	return &batchResp, nil
}

// ProviderName returns the name of this provider
func (c *AnthropicClient) ProviderName() string {
	return "Anthropic API"
}

// Anthropic API types
type anthropicRequest struct {
	Model     string             `json:"model"`
	MaxTokens int                `json:"max_tokens"`
	Messages  []anthropicMessage `json:"messages"`
}

type anthropicMessage struct {
	Role    string             `json:"role"`
	Content []anthropicContent `json:"content"`
}

type anthropicContent struct {
	Type   string           `json:"type"`
	Text   string           `json:"text,omitempty"`
	Source *anthropicSource `json:"source,omitempty"`
}

type anthropicSource struct {
	Type      string `json:"type"`       // "base64"
	MediaType string `json:"media_type"` // "application/pdf"
	Data      string `json:"data"`       // base64-encoded PDF
}

type anthropicResponse struct {
	Content    []anthropicResponseContent `json:"content"`
	StopReason string                     `json:"stop_reason"`
}

type anthropicResponseContent struct {
	Type string `json:"type"`
	Text string `json:"text,omitempty"`
}

// buildTextPrompt is shared - reuse from claude.go
// buildPDFPrompt is shared - reuse from claude.go

// Note: buildTextPrompt and buildPDFPrompt are defined in claude.go and shared across clients
