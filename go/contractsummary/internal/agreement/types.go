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
	RawPDF        []byte       `json:"-"`
}

// AnalysisResult holds the LLM analysis results
type AnalysisResult struct {
	TemplateUsed string            `json:"template_used"`
	Sections     []AnalysisSection `json:"sections"`
	CompletedAt  time.Time         `json:"completed_at"`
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
