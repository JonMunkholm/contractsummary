package pdf

// ExtractionResult holds the extracted text from a PDF
type ExtractionResult struct {
	Text      string     `json:"text"`
	PageCount int        `json:"page_count"`
	Pages     []PageText `json:"pages"`
}

// TextSource indicates how text was extracted
type TextSource string

const (
	SourceNative TextSource = "native" // Extracted from PDF text layer
)

// PageText holds text for a single page
type PageText struct {
	Number int        `json:"number"`
	Text   string     `json:"text"`
	Source TextSource `json:"source"` // How text was extracted
}

// Extractor defines the interface for PDF text extraction
type Extractor interface {
	Extract(pdfData []byte) (*ExtractionResult, error)
}
