package pdf

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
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

	// Create a temporary directory for content extraction
	tmpDir, err := os.MkdirTemp("", "pdfcpu-extract-*")
	if err != nil {
		return nil, fmt.Errorf("failed to create temp directory: %w", err)
	}
	defer os.RemoveAll(tmpDir)

	// Extract content from all pages
	reader.Reset(pdfData)
	err = api.ExtractContent(reader, tmpDir, "content", nil, conf)
	if err != nil {
		// Content extraction may fail for some PDFs, return basic info
		return &ExtractionResult{
			Text:      "",
			PageCount: pageCount,
			Pages:     make([]PageText, 0),
		}, nil
	}

	// Read extracted content files
	var pages []PageText
	var allText strings.Builder

	for i := 1; i <= pageCount; i++ {
		// pdfcpu creates files like content_1.txt, content_2.txt, etc.
		contentFile := filepath.Join(tmpDir, fmt.Sprintf("content_%d.txt", i))
		content, err := os.ReadFile(contentFile)
		if err != nil {
			// If file doesn't exist, try alternative naming
			contentFile = filepath.Join(tmpDir, fmt.Sprintf("content_page%d.txt", i))
			content, err = os.ReadFile(contentFile)
			if err != nil {
				pages = append(pages, PageText{Number: i, Text: "", Source: SourceNative})
				continue
			}
		}

		pageText := string(content)
		pages = append(pages, PageText{Number: i, Text: pageText, Source: SourceNative})
		allText.WriteString(pageText)
		allText.WriteString("\n")
	}

	return &ExtractionResult{
		Text:      allText.String(),
		PageCount: pageCount,
		Pages:     pages,
	}, nil
}
