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
			Temperature:      0.1,
			MaxOutputTokens:  2048,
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
- "citation": {"page_number": <int>, "excerpt": "<relevant quote>"} (if applicable, null if not found)
- "reasoning": Brief explanation of your analysis

Respond ONLY with valid JSON, no markdown or explanation.`, req.ContractText, req.Prompt, req.Guidance, req.OutputType)
}

// Gemini API types
type geminiRequest struct {
	Contents         []geminiContent        `json:"contents"`
	GenerationConfig geminiGenerationConfig `json:"generationConfig"`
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
