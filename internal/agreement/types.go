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

// TextSource indicates how text was extracted
type TextSource string

const (
	SourceNative TextSource = "native" // Extracted from PDF text layer
	SourceOCR    TextSource = "ocr"    // Extracted via OCR
)

// PageText holds text for a single page with provenance
type PageText struct {
	Number int        `json:"number"`
	Text   string     `json:"text"`
	Source TextSource `json:"source"`
}

// Document represents a single uploaded PDF
type Document struct {
	ID            string       `json:"id"`
	Filename      string       `json:"filename"`
	Type          DocumentType `json:"type"`
	ExtractedText string       `json:"extracted_text"`
	PageCount     int          `json:"page_count"`
	SHA256        string       `json:"sha256"`
	Pages         []PageText   `json:"pages"` // Per-page text with provenance
	RawPDF        []byte       `json:"-"`
}

// ContractMetadata holds extracted/user-entered contract information
type ContractMetadata struct {
	// Contract identification
	ClientName    string `json:"client_name,omitempty"`
	ContractTitle string `json:"contract_title,omitempty"`
	ContractType  string `json:"contract_type,omitempty"` // e.g., "SaaS Agreement", "MSA", "SOW"

	// Key dates
	EffectiveDate string `json:"effective_date,omitempty"` // YYYY-MM-DD format
	TermStart     string `json:"term_start,omitempty"`
	TermEnd       string `json:"term_end,omitempty"`

	// Financial
	TotalValue string `json:"total_value,omitempty"` // e.g., "$1,500,000"
	Currency   string `json:"currency,omitempty"`    // e.g., "USD"

	// Workflow tracking
	PreparedBy   string `json:"prepared_by,omitempty"`
	PreparedDate string `json:"prepared_date,omitempty"`
	ReviewedBy   string `json:"reviewed_by,omitempty"`
	ReviewedDate string `json:"reviewed_date,omitempty"`

	// Additional notes
	Notes string `json:"notes,omitempty"`
}

// AnalysisResult holds the LLM analysis results
type AnalysisResult struct {
	TemplateUsed string            `json:"template_used"`
	Metadata     *ContractMetadata `json:"metadata,omitempty"`
	Sections     []AnalysisSection `json:"sections"`
	CompletedAt  time.Time         `json:"completed_at"`

	// Partial failure handling
	PartialFailure bool     `json:"partial_failure"`           // True if any section/item failed
	FailedSections []string `json:"failed_sections,omitempty"` // IDs of sections with failures
}

// AnalysisSection contains results for one template section
type AnalysisSection struct {
	ID    string         `json:"id"`
	Title string         `json:"title"`
	Items []AnalyzedItem `json:"items"`
}

// AnalyzedItem represents a single checklist item with analysis
type AnalyzedItem struct {
	ID            string     `json:"id"`
	Prompt        string     `json:"prompt"`
	LLMAnswer     string     `json:"llm_answer"`
	LLMConfidence Confidence `json:"llm_confidence"`
	LLMError      string     `json:"llm_error,omitempty"` // Non-empty if analysis failed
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
	UserStatusPending    UserStatus = "pending"
	UserStatusConfirmed  UserStatus = "confirmed"
	UserStatusOverridden UserStatus = "overridden" // User provided different answer
	UserStatusFlagged    UserStatus = "flagged"    // Deprecated: use overridden instead
)

// Citation links an answer to its source in a document
type Citation struct {
	DocumentID string `json:"document_id"`
	PageNumber int    `json:"page_number"`
	Excerpt    string `json:"excerpt"`
	Verified   bool   `json:"verified"` // True if excerpt was found in source page
}
