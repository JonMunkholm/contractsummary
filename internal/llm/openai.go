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

const openaiAPIURL = "https://api.openai.com/v1/chat/completions"

// OpenAIClient implements the Client interface using the OpenAI API
type OpenAIClient struct {
	apiKey     string
	model      string
	httpClient *http.Client
}

// NewOpenAIClient creates a new OpenAI API client
func NewOpenAIClient(apiKey, model string) (*OpenAIClient, error) {
	if apiKey == "" {
		return nil, fmt.Errorf("OpenAI API key is required")
	}

	return &OpenAIClient{
		apiKey: apiKey,
		model:  model,
		httpClient: &http.Client{
			Timeout: 180 * time.Second,
		},
	}, nil
}

// Analyze sends a text-based request to OpenAI
func (c *OpenAIClient) Analyze(ctx context.Context, req AnalysisRequest) (*AnalysisResponse, error) {
	prompt := buildTextPrompt(req)

	openaiReq := openaiRequest{
		Model: c.model,
		Messages: []openaiMessage{
			{
				Role: "user",
				Content: []openaiContent{
					{Type: "text", Text: prompt},
				},
			},
		},
		MaxCompletionTokens: 4096,
	}

	return c.sendRequest(ctx, openaiReq)
}

// AnalyzeWithPDF sends PDFs directly to OpenAI using native PDF support (GPT 5.2+)
func (c *OpenAIClient) AnalyzeWithPDF(ctx context.Context, req PDFAnalysisRequest) (*AnalysisResponse, error) {
	prompt := buildPDFPrompt(req.Prompt, req.Guidance, req.OutputType, req.PDFDocuments)

	// Build content array with PDFs first, then prompt
	var content []openaiContent
	for _, doc := range req.PDFDocuments {
		pdfBase64 := base64.StdEncoding.EncodeToString(doc.Data)
		content = append(content, openaiContent{
			Type: "file",
			File: &openaiFile{
				Filename: doc.Name,
				FileData: fmt.Sprintf("data:application/pdf;base64,%s", pdfBase64),
			},
		})
	}
	content = append(content, openaiContent{Type: "text", Text: prompt})

	openaiReq := openaiRequest{
		Model: c.model,
		Messages: []openaiMessage{
			{
				Role:    "user",
				Content: content,
			},
		},
		MaxCompletionTokens: 4096,
	}

	return c.sendRequest(ctx, openaiReq)
}

// sendRequest handles the common HTTP request logic
func (c *OpenAIClient) sendRequest(ctx context.Context, openaiReq openaiRequest) (*AnalysisResponse, error) {
	body, err := json.Marshal(openaiReq)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, "POST", openaiAPIURL, bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", "Bearer "+c.apiKey)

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

	var openaiResp openaiResponse
	if err := json.Unmarshal(respBody, &openaiResp); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	if len(openaiResp.Choices) == 0 {
		return nil, fmt.Errorf("empty response from API")
	}

	// Extract text from response
	responseText := openaiResp.Choices[0].Message.Content
	if responseText == "" {
		return nil, fmt.Errorf("no text content in response")
	}

	// Clean up response if wrapped in markdown code blocks
	responseText = strings.TrimPrefix(responseText, "```json")
	responseText = strings.TrimPrefix(responseText, "```")
	responseText = strings.TrimSuffix(responseText, "```")
	responseText = strings.TrimSpace(responseText)

	var analysisResp AnalysisResponse
	if err := json.Unmarshal([]byte(responseText), &analysisResp); err != nil {
		return nil, fmt.Errorf("failed to parse analysis response: %w (raw: %s)", err, responseText)
	}

	return &analysisResp, nil
}

// AnalyzeBatchWithPDF performs batch analysis of multiple items against PDFs
func (c *OpenAIClient) AnalyzeBatchWithPDF(ctx context.Context, req BatchPDFAnalysisRequest) (*BatchPDFAnalysisResponse, error) {
	prompt := buildBatchPDFPrompt(req.Items, req.SectionTitle, req.PDFDocuments)

	// Build content array with PDFs first, then prompt
	var content []openaiContent
	for _, doc := range req.PDFDocuments {
		pdfBase64 := base64.StdEncoding.EncodeToString(doc.Data)
		content = append(content, openaiContent{
			Type: "file",
			File: &openaiFile{
				Filename: doc.Name,
				FileData: fmt.Sprintf("data:application/pdf;base64,%s", pdfBase64),
			},
		})
	}
	content = append(content, openaiContent{Type: "text", Text: prompt})

	openaiReq := openaiRequest{
		Model: c.model,
		Messages: []openaiMessage{
			{
				Role:    "user",
				Content: content,
			},
		},
		MaxCompletionTokens: 8192, // Larger for batch responses
	}

	return c.sendBatchRequest(ctx, openaiReq)
}

// sendBatchRequest handles the HTTP request logic for batch analysis
func (c *OpenAIClient) sendBatchRequest(ctx context.Context, openaiReq openaiRequest) (*BatchPDFAnalysisResponse, error) {
	body, err := json.Marshal(openaiReq)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, "POST", openaiAPIURL, bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", "Bearer "+c.apiKey)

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

	var openaiResp openaiResponse
	if err := json.Unmarshal(respBody, &openaiResp); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	if len(openaiResp.Choices) == 0 {
		return nil, fmt.Errorf("empty response from API")
	}

	// Extract text from response
	responseText := openaiResp.Choices[0].Message.Content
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
func (c *OpenAIClient) ProviderName() string {
	return "OpenAI API"
}

// OpenAI API types
type openaiRequest struct {
	Model               string          `json:"model"`
	Messages            []openaiMessage `json:"messages"`
	MaxCompletionTokens int             `json:"max_completion_tokens,omitempty"`
}

type openaiMessage struct {
	Role    string          `json:"role"`
	Content []openaiContent `json:"content"`
}

type openaiContent struct {
	Type string      `json:"type"`
	Text string      `json:"text,omitempty"`
	File *openaiFile `json:"file,omitempty"`
}

type openaiFile struct {
	Filename string `json:"filename"`
	FileData string `json:"file_data"` // data:application/pdf;base64,... format
}

type openaiResponse struct {
	Choices []openaiChoice `json:"choices"`
}

type openaiChoice struct {
	Message openaiMessageResponse `json:"message"`
}

type openaiMessageResponse struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}
