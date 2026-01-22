package export

import (
	"bytes"
	"fmt"
	"time"

	"github.com/jonmunkholm/contractsummary/internal/agreement"
	"github.com/jung-kurt/gofpdf"
)

// PDFExporter generates PDF reports from analysis results
type PDFExporter struct{}

// NewPDFExporter creates a new PDF exporter
func NewPDFExporter() *PDFExporter {
	return &PDFExporter{}
}

// Export generates a PDF report from analysis results
func (p *PDFExporter) Export(result *agreement.AnalysisResult, docs []agreement.Document) ([]byte, error) {
	pdf := gofpdf.New("P", "mm", "A4", "")
	pdf.SetMargins(15, 15, 15)

	// Title page
	pdf.AddPage()
	pdf.SetFont("Arial", "B", 24)
	pdf.Cell(0, 20, "Contract Analysis Report")
	pdf.Ln(25)

	pdf.SetFont("Arial", "", 12)
	pdf.Cell(0, 8, fmt.Sprintf("Generated: %s", time.Now().Format("January 2, 2006 3:04 PM")))
	pdf.Ln(10)

	// Document list
	if len(docs) > 0 {
		pdf.SetFont("Arial", "B", 14)
		pdf.Cell(0, 10, "Documents Analyzed")
		pdf.Ln(12)

		pdf.SetFont("Arial", "", 11)
		for _, doc := range docs {
			pdf.Cell(0, 6, fmt.Sprintf("- %s (%d pages)", doc.Filename, doc.PageCount))
			pdf.Ln(7)
		}
		pdf.Ln(5)
	}

	// Statistics
	var total, pending, confirmed, flagged int
	for _, section := range result.Sections {
		for _, item := range section.Items {
			total++
			switch item.UserStatus {
			case agreement.UserStatusPending:
				pending++
			case agreement.UserStatusConfirmed:
				confirmed++
			case agreement.UserStatusFlagged:
				flagged++
			}
		}
	}

	pdf.SetFont("Arial", "B", 14)
	pdf.Cell(0, 10, "Summary")
	pdf.Ln(12)

	pdf.SetFont("Arial", "", 11)
	pdf.Cell(0, 6, fmt.Sprintf("Total Items: %d", total))
	pdf.Ln(7)
	pdf.Cell(0, 6, fmt.Sprintf("Confirmed: %d", confirmed))
	pdf.Ln(7)
	pdf.Cell(0, 6, fmt.Sprintf("Flagged/Overridden: %d", flagged))
	pdf.Ln(7)
	pdf.Cell(0, 6, fmt.Sprintf("Pending Review: %d", pending))
	pdf.Ln(15)

	// Detailed findings
	for _, section := range result.Sections {
		pdf.AddPage()
		pdf.SetFont("Arial", "B", 16)
		pdf.Cell(0, 10, section.Title)
		pdf.Ln(15)

		for i, item := range section.Items {
			// Check if we need a new page (leave room for content)
			if pdf.GetY() > 240 {
				pdf.AddPage()
			}

			// Question
			pdf.SetFont("Arial", "B", 11)
			pdf.SetTextColor(0, 0, 0)
			pdf.MultiCell(0, 6, fmt.Sprintf("%d. %s", i+1, item.Prompt), "", "", false)
			pdf.Ln(3)

			// AI Answer
			pdf.SetFont("Arial", "", 10)
			pdf.SetTextColor(50, 50, 50)
			pdf.MultiCell(0, 5, fmt.Sprintf("AI Answer: %s", item.LLMAnswer), "", "", false)
			pdf.Ln(2)

			// Confidence and Status
			pdf.SetTextColor(0, 0, 0)
			pdf.SetFont("Arial", "I", 10)
			statusText := fmt.Sprintf("Confidence: %s | Status: %s", item.LLMConfidence, item.UserStatus)
			pdf.Cell(0, 5, statusText)
			pdf.Ln(6)

			// Override if present
			if item.UserOverride != "" {
				pdf.SetFont("Arial", "B", 10)
				pdf.SetTextColor(0, 100, 0)
				pdf.Cell(0, 5, "Override:")
				pdf.Ln(5)
				pdf.SetFont("Arial", "", 10)
				pdf.MultiCell(0, 5, item.UserOverride, "", "", false)
				pdf.SetTextColor(0, 0, 0)
				pdf.Ln(2)
			}

			// Notes if present
			if item.UserNotes != "" {
				pdf.SetFont("Arial", "I", 10)
				pdf.SetTextColor(100, 100, 100)
				pdf.MultiCell(0, 5, fmt.Sprintf("Notes: %s", item.UserNotes), "", "", false)
				pdf.SetTextColor(0, 0, 0)
				pdf.Ln(2)
			}

			// Citation if present
			if item.Citation != nil {
				pdf.SetFont("Arial", "I", 9)
				pdf.SetTextColor(70, 130, 180)
				pdf.Cell(0, 5, fmt.Sprintf("Source: Page %d", item.Citation.PageNumber))
				pdf.SetTextColor(0, 0, 0)
				pdf.Ln(6)
			}

			pdf.Ln(8)
		}
	}

	// Write to buffer
	var buf bytes.Buffer
	err := pdf.Output(&buf)
	if err != nil {
		return nil, fmt.Errorf("failed to generate PDF: %w", err)
	}

	return buf.Bytes(), nil
}
