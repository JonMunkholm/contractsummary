package export

import (
	"bytes"
	"fmt"
	"strings"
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

// Export generates a PDF report from analysis results (no filter)
func (p *PDFExporter) Export(result *agreement.AnalysisResult, docs []agreement.Document) ([]byte, error) {
	return p.ExportFiltered(result, docs, ExportFilter{})
}

// ExportFiltered generates a PDF report with optional filtering
func (p *PDFExporter) ExportFiltered(result *agreement.AnalysisResult, docs []agreement.Document, filter ExportFilter) ([]byte, error) {
	pdf := gofpdf.New("P", "mm", "A4", "")
	pdf.SetMargins(15, 15, 15)

	// Page 1: Title and Document Inventory
	p.writeTitlePage(pdf, result, docs)

	// Page 2: Agreement Overview
	p.writeAgreementOverview(pdf, result)

	// Page 3: ASC 606 Assessment Summary
	p.writeASC606Assessment(pdf, result)

	// Page 4+: Flagged Items
	p.writeFlaggedItems(pdf, result)

	// Detailed Checklist Results
	p.writeChecklistDetails(pdf, result, filter)

	// Final Page: Disclaimer
	p.writeDisclaimer(pdf)

	// Write to buffer
	var buf bytes.Buffer
	err := pdf.Output(&buf)
	if err != nil {
		return nil, fmt.Errorf("failed to generate PDF: %w", err)
	}

	return buf.Bytes(), nil
}

// writeTitlePage creates the title page with document inventory
func (p *PDFExporter) writeTitlePage(pdf *gofpdf.Fpdf, result *agreement.AnalysisResult, docs []agreement.Document) {
	pdf.AddPage()

	// Title
	pdf.SetFont("Arial", "B", 24)
	pdf.SetTextColor(0, 0, 0)
	pdf.Cell(0, 15, "Contract Summary Report")
	pdf.Ln(20)

	pdf.SetFont("Arial", "", 12)
	pdf.Cell(0, 8, "ASC 606 / GAAP Revenue Accounting Analysis")
	pdf.Ln(15)

	// Get metadata
	meta := result.Metadata
	if meta == nil {
		meta = &agreement.ContractMetadata{}
	}

	// Contract Information Box
	pdf.SetFont("Arial", "B", 14)
	pdf.SetFillColor(212, 165, 116) // Tan header color
	pdf.Rect(15, pdf.GetY(), 180, 8, "F")
	pdf.Cell(0, 8, "  Contract Information")
	pdf.Ln(12)

	pdf.SetFont("Arial", "", 11)
	if meta.ClientName != "" {
		pdf.Cell(50, 7, "Client:")
		pdf.Cell(0, 7, meta.ClientName)
		pdf.Ln(7)
	}
	if meta.ContractTitle != "" {
		pdf.Cell(50, 7, "Contract Title:")
		pdf.Cell(0, 7, meta.ContractTitle)
		pdf.Ln(7)
	}
	if meta.ContractType != "" {
		pdf.Cell(50, 7, "Arrangement Type:")
		pdf.Cell(0, 7, meta.ContractType)
		pdf.Ln(7)
	}
	if meta.EffectiveDate != "" {
		pdf.Cell(50, 7, "Effective Date:")
		pdf.Cell(0, 7, meta.EffectiveDate)
		pdf.Ln(7)
	}
	if meta.TotalValue != "" {
		pdf.Cell(50, 7, "Total Value:")
		pdf.Cell(0, 7, fmt.Sprintf("%s %s", meta.TotalValue, meta.Currency))
		pdf.Ln(7)
	}
	pdf.Ln(5)

	// Document Inventory
	pdf.SetFont("Arial", "B", 14)
	pdf.SetFillColor(212, 165, 116)
	pdf.Rect(15, pdf.GetY(), 180, 8, "F")
	pdf.Cell(0, 8, "  1. Document Inventory")
	pdf.Ln(12)

	pdf.SetFont("Arial", "", 10)
	for i, doc := range docs {
		pdf.Cell(10, 6, fmt.Sprintf("%d.", i+1))
		pdf.Cell(80, 6, doc.Filename)
		pdf.Cell(30, 6, fmt.Sprintf("%d pages", doc.PageCount))
		pdf.Cell(0, 6, "PDF")
		pdf.Ln(7)
	}
	pdf.Ln(5)

	// Missing/Referenced Documents from Section 0
	section0 := findSection(result.Sections, "section-0")
	if section0 != nil {
		missingDocs := findItem(section0.Items, "0-2-missing-documents")
		if missingDocs != nil && missingDocs.LLMAnswer != "" && !strings.Contains(strings.ToLower(missingDocs.LLMAnswer), "no ") {
			pdf.SetFont("Arial", "B", 11)
			pdf.Cell(0, 7, "Missing/Referenced Documents:")
			pdf.Ln(7)
			pdf.SetFont("Arial", "", 10)
			pdf.MultiCell(0, 5, missingDocs.LLMAnswer, "", "", false)
			pdf.Ln(3)
		}

		precedence := findItem(section0.Items, "0-3-document-precedence")
		if precedence != nil && precedence.LLMAnswer != "" {
			pdf.SetFont("Arial", "B", 11)
			pdf.Cell(0, 7, "Document Precedence:")
			pdf.Ln(7)
			pdf.SetFont("Arial", "", 10)
			pdf.MultiCell(0, 5, precedence.LLMAnswer, "", "", false)
		}
	}

	// Workflow info at bottom
	pdf.Ln(10)
	pdf.SetFont("Arial", "", 9)
	pdf.SetTextColor(100, 100, 100)
	pdf.Cell(0, 5, fmt.Sprintf("Generated: %s", time.Now().Format("January 2, 2006 3:04 PM")))
	pdf.Ln(5)
	pdf.Cell(0, 5, fmt.Sprintf("Template: %s", result.TemplateUsed))
	if meta.PreparedBy != "" {
		pdf.Ln(5)
		pdf.Cell(0, 5, fmt.Sprintf("Prepared by: %s", meta.PreparedBy))
	}
	pdf.SetTextColor(0, 0, 0)
}

// writeAgreementOverview creates the agreement overview page
func (p *PDFExporter) writeAgreementOverview(pdf *gofpdf.Fpdf, result *agreement.AnalysisResult) {
	pdf.AddPage()

	pdf.SetFont("Arial", "B", 14)
	pdf.SetFillColor(212, 165, 116)
	pdf.Rect(15, pdf.GetY(), 180, 8, "F")
	pdf.Cell(0, 8, "  2. Agreement Overview")
	pdf.Ln(12)

	// Overview table
	overviewItems := []struct {
		element   string
		sectionID string
		itemID    string
	}{
		{"Products/Services", "section-3", "3-1-software"},
		{"Payment Terms", "section-1", "1-3-payment-terms"},
		{"Term & Renewal", "section-2", "2-2-renewal"},
		{"Termination Rights", "section-2", "2-3-termination"},
	}

	pdf.SetFont("Arial", "", 10)
	for _, oi := range overviewItems {
		section := findSection(result.Sections, oi.sectionID)
		if section != nil {
			item := findItem(section.Items, oi.itemID)
			if item != nil && item.LLMAnswer != "" {
				pdf.SetFont("Arial", "B", 10)
				pdf.Cell(0, 7, oi.element+":")
				pdf.Ln(7)
				pdf.SetFont("Arial", "", 10)
				pdf.MultiCell(0, 5, truncateText(item.LLMAnswer, 400), "", "", false)
				if item.Citation != nil {
					pdf.SetFont("Arial", "I", 9)
					pdf.SetTextColor(70, 130, 180)
					pdf.Cell(0, 5, fmt.Sprintf("[Page %d]", item.Citation.PageNumber))
					pdf.SetTextColor(0, 0, 0)
				}
				pdf.Ln(8)
			}
		}
	}

	// AI-generated overview from section-0
	section0 := findSection(result.Sections, "section-0")
	if section0 != nil {
		overview := findItem(section0.Items, "0-4-agreement-overview")
		if overview != nil && overview.LLMAnswer != "" {
			pdf.Ln(5)
			pdf.SetFont("Arial", "B", 11)
			pdf.Cell(0, 7, "AI-Generated Agreement Summary:")
			pdf.Ln(8)
			pdf.SetFont("Arial", "", 10)
			pdf.MultiCell(0, 5, overview.LLMAnswer, "", "", false)
		}
	}
}

// writeASC606Assessment creates the ASC 606 assessment summary
func (p *PDFExporter) writeASC606Assessment(pdf *gofpdf.Fpdf, result *agreement.AnalysisResult) {
	pdf.AddPage()

	pdf.SetFont("Arial", "B", 14)
	pdf.SetFillColor(212, 165, 116)
	pdf.Rect(15, pdf.GetY(), 180, 8, "F")
	pdf.Cell(0, 8, "  3. ASC 606 Revenue Accounting Assessment")
	pdf.Ln(12)

	// Assessment sections
	assessmentSections := []struct {
		title      string
		sectionIDs []string
		itemIDs    []string
	}{
		{"3.1 Contract Existence & Combination", []string{"section-1", "section-2"}, []string{"1-1-approval", "2-4-combination"}},
		{"3.2 Performance Obligations", []string{"section-3"}, []string{"3-8-distinct-analysis"}},
		{"3.3 Licensing / Hosting / IP", []string{"section-7"}, []string{"7-1-license-classification"}},
		{"3.4 Transaction Price", []string{"section-4"}, []string{"4-1-fixed"}},
		{"3.5 Variable Consideration", []string{"section-4"}, []string{"4-2-variable-volume", "4-5-constraint"}},
		{"3.6 Significant Financing", []string{"section-4"}, []string{"4-6-financing"}},
		{"3.7 Allocation / SSP", []string{"section-5"}, []string{"5-1-ssp"}},
		{"3.8 Timing / Pattern", []string{"section-6"}, []string{"6-1-over-time-criteria"}},
		{"3.9 Contract Modifications", []string{"section-8"}, []string{"8-1-modifications"}},
		{"3.10 Principal vs. Agent", []string{"section-9"}, []string{"9-1-control"}},
		{"3.11 Contract Costs", []string{"section-10"}, []string{"10-1-costs-to-obtain"}},
		{"3.12 Presentation & Disclosure", []string{"section-11"}, []string{"11-1-contract-asset"}},
	}

	for _, as := range assessmentSections {
		// Check page space
		if pdf.GetY() > 250 {
			pdf.AddPage()
		}

		// Section header
		pdf.SetFont("Arial", "B", 11)
		pdf.SetFillColor(201, 168, 108) // Slightly darker tan
		pdf.Rect(15, pdf.GetY(), 180, 7, "F")
		pdf.Cell(0, 7, "  "+as.title)
		pdf.Ln(9)

		// Find key findings
		foundAny := false
		for _, sectionID := range as.sectionIDs {
			section := findSection(result.Sections, sectionID)
			if section == nil {
				continue
			}
			for _, itemID := range as.itemIDs {
				item := findItem(section.Items, itemID)
				if item != nil && item.LLMAnswer != "" {
					foundAny = true
					pdf.SetFont("Arial", "", 10)
					answer := truncateText(item.LLMAnswer, 250)
					pdf.MultiCell(0, 5, answer, "", "", false)

					// Confidence indicator
					pdf.SetFont("Arial", "I", 9)
					confColor := getConfidenceColor(item.LLMConfidence)
					pdf.SetTextColor(confColor[0], confColor[1], confColor[2])
					citation := ""
					if item.Citation != nil {
						citation = fmt.Sprintf(" [Page %d]", item.Citation.PageNumber)
					}
					pdf.Cell(0, 5, fmt.Sprintf("[%s]%s", item.LLMConfidence, citation))
					pdf.SetTextColor(0, 0, 0)
					pdf.Ln(7)
					break // Only show first item per section
				}
			}
		}

		if !foundAny {
			pdf.SetFont("Arial", "I", 10)
			pdf.SetTextColor(128, 128, 128)
			pdf.Cell(0, 6, "No specific findings")
			pdf.SetTextColor(0, 0, 0)
			pdf.Ln(8)
		}
	}
}

// writeFlaggedItems creates the flagged items section
func (p *PDFExporter) writeFlaggedItems(pdf *gofpdf.Fpdf, result *agreement.AnalysisResult) {
	pdf.AddPage()

	pdf.SetFont("Arial", "B", 14)
	pdf.SetFillColor(212, 165, 116)
	pdf.Rect(15, pdf.GetY(), 180, 8, "F")
	pdf.Cell(0, 8, "  5. Flagged Items (Revenue Risk / Judgment)")
	pdf.Ln(12)

	flagNum := 0

	// Red flags from section-17
	section17 := findSection(result.Sections, "section-17")
	if section17 != nil {
		for _, item := range section17.Items {
			if item.LLMAnswer != "" && !strings.Contains(strings.ToLower(item.LLMAnswer), "no ") && !strings.Contains(strings.ToLower(item.LLMAnswer), "none") {
				flagNum++
				if pdf.GetY() > 250 {
					pdf.AddPage()
				}

				pdf.SetFont("Arial", "B", 10)
				pdf.SetFillColor(255, 204, 204) // Light red
				pdf.Rect(15, pdf.GetY(), 180, 6, "F")
				pdf.Cell(0, 6, fmt.Sprintf("  F%d: %s", flagNum, item.ID))
				pdf.Ln(8)

				pdf.SetFont("Arial", "", 10)
				pdf.MultiCell(0, 5, truncateText(item.LLMAnswer, 300), "", "", false)
				pdf.Ln(5)
			}
		}
	}

	// User overrides/flags
	for _, section := range result.Sections {
		for _, item := range section.Items {
			if item.UserStatus == agreement.UserStatusOverridden || item.UserStatus == agreement.UserStatusFlagged {
				flagNum++
				if pdf.GetY() > 250 {
					pdf.AddPage()
				}

				pdf.SetFont("Arial", "B", 10)
				pdf.SetFillColor(255, 204, 204)
				pdf.Rect(15, pdf.GetY(), 180, 6, "F")
				pdf.Cell(0, 6, fmt.Sprintf("  F%d: User Override - %s", flagNum, item.ID))
				pdf.Ln(8)

				pdf.SetFont("Arial", "", 10)
				if item.UserOverride != "" {
					pdf.MultiCell(0, 5, item.UserOverride, "", "", false)
				}
				if item.UserNotes != "" {
					pdf.SetFont("Arial", "I", 10)
					pdf.MultiCell(0, 5, "Notes: "+item.UserNotes, "", "", false)
				}
				pdf.Ln(5)
			}
		}
	}

	if flagNum == 0 {
		pdf.SetFont("Arial", "I", 11)
		pdf.SetTextColor(0, 128, 0)
		pdf.Cell(0, 8, "No flagged items identified")
		pdf.SetTextColor(0, 0, 0)
	}

	// Open Questions section
	pdf.Ln(15)
	pdf.SetFont("Arial", "B", 14)
	pdf.SetFillColor(212, 165, 116)
	pdf.Rect(15, pdf.GetY(), 180, 8, "F")
	pdf.Cell(0, 8, "  6. Open Questions / Missing Inputs")
	pdf.Ln(12)

	// Missing documents
	section0 := findSection(result.Sections, "section-0")
	if section0 != nil {
		missingDocs := findItem(section0.Items, "0-2-missing-documents")
		if missingDocs != nil && missingDocs.LLMAnswer != "" && !strings.Contains(strings.ToLower(missingDocs.LLMAnswer), "no ") {
			pdf.SetFont("Arial", "B", 11)
			pdf.Cell(0, 7, "Missing Documents:")
			pdf.Ln(7)
			pdf.SetFont("Arial", "", 10)
			pdf.SetFillColor(204, 229, 255) // Light blue
			pdf.Rect(15, pdf.GetY(), 180, 15, "F")
			pdf.MultiCell(0, 5, missingDocs.LLMAnswer, "", "", false)
			pdf.Ln(5)
		}
	}

	// Documentation requirements from section-18
	section18 := findSection(result.Sections, "section-18")
	if section18 != nil {
		pdf.SetFont("Arial", "B", 11)
		pdf.Cell(0, 7, "Documentation Requirements:")
		pdf.Ln(7)
		pdf.SetFont("Arial", "", 10)
		for _, item := range section18.Items {
			if item.LLMAnswer != "" {
				pdf.MultiCell(0, 5, "- "+truncateText(item.LLMAnswer, 200), "", "", false)
				pdf.Ln(2)
			}
		}
	}
}

// writeChecklistDetails creates the detailed checklist pages
func (p *PDFExporter) writeChecklistDetails(pdf *gofpdf.Fpdf, result *agreement.AnalysisResult, filter ExportFilter) {
	pdf.AddPage()

	pdf.SetFont("Arial", "B", 14)
	pdf.SetFillColor(212, 165, 116)
	pdf.Rect(15, pdf.GetY(), 180, 8, "F")
	pdf.Cell(0, 8, "  4. Checklist Results (Detailed)")
	pdf.Ln(12)

	// Statistics
	var total, confirmed, pending, flagged int
	for _, section := range result.Sections {
		for _, item := range section.Items {
			if !matchesFilter(item, filter) {
				continue
			}
			total++
			switch item.UserStatus {
			case agreement.UserStatusConfirmed:
				confirmed++
			case agreement.UserStatusPending:
				pending++
			case agreement.UserStatusOverridden, agreement.UserStatusFlagged:
				flagged++
			}
		}
	}

	pdf.SetFont("Arial", "", 11)
	pdf.Cell(40, 6, fmt.Sprintf("Total Items: %d", total))
	pdf.Cell(40, 6, fmt.Sprintf("Confirmed: %d", confirmed))
	pdf.Cell(40, 6, fmt.Sprintf("Pending: %d", pending))
	pdf.Cell(40, 6, fmt.Sprintf("Flagged: %d", flagged))
	pdf.Ln(12)

	// Detailed items grouped by section
	itemNum := 0
	currentStepTitle := ""

	for _, section := range result.Sections {
		if filter.SectionID != "" && section.ID != filter.SectionID {
			continue
		}

		// Check for matching items
		hasItems := false
		for _, item := range section.Items {
			if matchesFilter(item, filter) {
				hasItems = true
				break
			}
		}
		if !hasItems {
			continue
		}

		// ASC 606 Step header
		step := getStepForSection(section.ID)
		if step.Title != currentStepTitle && section.ID != "section-0" {
			currentStepTitle = step.Title
			if pdf.GetY() > 240 {
				pdf.AddPage()
			}
			pdf.SetFont("Arial", "B", 12)
			pdf.SetFillColor(184, 149, 110) // Darker tan for step header
			pdf.SetTextColor(255, 255, 255)
			pdf.Rect(15, pdf.GetY(), 180, 8, "F")
			pdf.Cell(0, 8, "  "+step.Title)
			pdf.SetTextColor(0, 0, 0)
			pdf.Ln(10)
		}

		// Section header
		if pdf.GetY() > 250 {
			pdf.AddPage()
		}
		pdf.SetFont("Arial", "B", 11)
		pdf.SetFillColor(201, 168, 108)
		pdf.Rect(15, pdf.GetY(), 180, 7, "F")
		pdf.Cell(0, 7, "  "+section.Title)
		pdf.Ln(9)

		for _, item := range section.Items {
			if !matchesFilter(item, filter) {
				continue
			}
			itemNum++

			if pdf.GetY() > 250 {
				pdf.AddPage()
			}

			// Item ID and prompt
			pdf.SetFont("Arial", "B", 10)
			pdf.Cell(0, 6, fmt.Sprintf("%s: %s", item.ID, truncateText(item.Prompt, 80)))
			pdf.Ln(6)

			// Answer
			pdf.SetFont("Arial", "", 10)
			pdf.SetTextColor(50, 50, 50)
			pdf.MultiCell(0, 5, truncateText(item.LLMAnswer, 300), "", "", false)
			pdf.SetTextColor(0, 0, 0)

			// Status line
			pdf.SetFont("Arial", "I", 9)
			status := getStatusText(item)
			confColor := getConfidenceColor(item.LLMConfidence)
			pdf.SetTextColor(confColor[0], confColor[1], confColor[2])
			citation := ""
			if item.Citation != nil {
				citation = fmt.Sprintf(" | Page %d", item.Citation.PageNumber)
			}
			pdf.Cell(0, 5, fmt.Sprintf("[%s] %s%s", item.LLMConfidence, status, citation))
			pdf.SetTextColor(0, 0, 0)
			pdf.Ln(8)
		}
		pdf.Ln(3)
	}
}

// writeDisclaimer adds the disclaimer at the end
func (p *PDFExporter) writeDisclaimer(pdf *gofpdf.Fpdf) {
	// Add disclaimer at the bottom of the last page or new page if needed
	if pdf.GetY() > 260 {
		pdf.AddPage()
	}

	pdf.Ln(15)
	pdf.SetFont("Arial", "I", 9)
	pdf.SetTextColor(100, 100, 100)
	pdf.MultiCell(0, 5, "This summary is prepared for revenue accounting purposes under US GAAP (ASC 606). It is not legal advice. All conclusions require human review and approval by qualified accounting personnel.", "", "", false)
	pdf.SetTextColor(0, 0, 0)
}

// Helper functions

func getConfidenceColor(conf agreement.Confidence) [3]int {
	switch conf {
	case agreement.ConfidenceHigh:
		return [3]int{0, 128, 0} // Green
	case agreement.ConfidenceMedium:
		return [3]int{255, 165, 0} // Orange
	case agreement.ConfidenceLow:
		return [3]int{255, 0, 0} // Red
	default:
		return [3]int{128, 128, 128} // Gray
	}
}

func getStatusText(item agreement.AnalyzedItem) string {
	switch item.UserStatus {
	case agreement.UserStatusConfirmed:
		return "Confirmed"
	case agreement.UserStatusOverridden:
		return "Override"
	case agreement.UserStatusFlagged:
		return "Flagged"
	default:
		return "Pending"
	}
}
