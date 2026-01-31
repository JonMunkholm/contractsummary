package llm

import "context"

// AnalysisRequest represents a single checklist item to analyze
type AnalysisRequest struct {
	ContractText string `json:"contract_text"`
	Prompt       string `json:"prompt"`
	Guidance     string `json:"guidance"`
	OutputType   string `json:"output_type"` // "yes_no_na" or "text_extraction"
}

// PDFAnalysisRequest represents a request to analyze PDFs directly
type PDFAnalysisRequest struct {
	PDFDocuments []PDFDocument `json:"pdf_documents"`
	Prompt       string        `json:"prompt"`
	Guidance     string        `json:"guidance"`
	OutputType   string        `json:"output_type"`
}

// PDFDocument represents a PDF document to analyze
type PDFDocument struct {
	Name string `json:"name"` // Document filename for identification
	Hash string `json:"hash"` // First 16 chars of SHA-256 for identity
	Data []byte `json:"-"`    // Raw PDF bytes (not serialized)
}

// AnalysisResponse contains the LLM's analysis for one checklist item
type AnalysisResponse struct {
	Answer     string    `json:"answer"`
	Confidence string    `json:"confidence"` // "high", "medium", "low"
	Citation   *Citation `json:"citation,omitempty"`
	Reasoning  string    `json:"reasoning"`
}

// BatchItem represents a single question in a batch request
type BatchItem struct {
	ID         string `json:"id"`          // Unique identifier for this item
	Prompt     string `json:"prompt"`      // The question to answer
	Guidance   string `json:"guidance"`    // Additional guidance for the question
	OutputType string `json:"output_type"` // "yes_no_na" or "text_extraction"
}

// BatchPDFAnalysisRequest represents a batch of questions to analyze against PDFs
type BatchPDFAnalysisRequest struct {
	PDFDocuments []PDFDocument `json:"pdf_documents"`
	Items        []BatchItem   `json:"items"` // All items to analyze in this batch
	SectionTitle string        `json:"section_title"`
}

// BatchItemResponse contains the analysis for a single item in a batch
type BatchItemResponse struct {
	ID         string    `json:"id"`
	Answer     string    `json:"answer"`
	Confidence string    `json:"confidence"`
	Citation   *Citation `json:"citation,omitempty"`
	Reasoning  string    `json:"reasoning"`
}

// BatchPDFAnalysisResponse contains all responses from a batch request
type BatchPDFAnalysisResponse struct {
	Items []BatchItemResponse `json:"items"`
}

// Citation links an answer to its source in the document
type Citation struct {
	DocumentName string `json:"document_name"`           // Name of the source document
	DocumentHash string `json:"document_hash,omitempty"` // First 16 chars of SHA-256 (for identity)
	PageNumber   int    `json:"page_number"`
	Excerpt      string `json:"excerpt"`
}

// Client defines the interface for LLM providers
type Client interface {
	// Analyze performs text-based analysis (legacy, for fallback)
	Analyze(ctx context.Context, req AnalysisRequest) (*AnalysisResponse, error)

	// AnalyzeWithPDF performs analysis using native PDF support
	AnalyzeWithPDF(ctx context.Context, req PDFAnalysisRequest) (*AnalysisResponse, error)

	// AnalyzeBatchWithPDF performs batch analysis of multiple items against PDFs
	// All items in the batch are sent in a single API call for efficiency
	AnalyzeBatchWithPDF(ctx context.Context, req BatchPDFAnalysisRequest) (*BatchPDFAnalysisResponse, error)

	// ProviderName returns a human-readable name for this provider
	ProviderName() string
}
