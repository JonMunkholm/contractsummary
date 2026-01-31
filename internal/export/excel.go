package export

import (
	"fmt"
	"strings"
	"time"

	"github.com/jonmunkholm/contractsummary/internal/agreement"
	"github.com/xuri/excelize/v2"
)

// Style colors matching the target format
const (
	colorTanHeader     = "D4A574" // Tan/brown for main headers
	colorSectionHeader = "C9A86C" // Slightly darker tan for section headers
	colorStepHeader    = "B8956E" // Darker tan for ASC 606 step headers
	colorLightGray     = "F5F5F5" // Light gray for alternating rows
	colorWhite         = "FFFFFF" // White
	colorDarkText      = "000000" // Black text
	colorFlagRed       = "FFCCCC" // Light red for flagged items
	colorOpenBlue      = "CCE5FF" // Light blue for open items
)

// ASC 606 5-Step Model mapping
type asc606Step struct {
	Number   int
	Title    string
	Sections []string // Section IDs that belong to this step
}

var asc606Steps = []asc606Step{
	{0, "Document Inventory", []string{"section-0"}},
	{1, "STEP 1 - Identify the Contract with the Customer", []string{"section-1", "section-2"}},
	{2, "STEP 2 - Identify the Performance Obligations in the Contract", []string{"section-3"}},
	{3, "STEP 3 - Determine the Transaction Price", []string{"section-4"}},
	{4, "STEP 4 - Allocate the Transaction Price to Performance Obligations", []string{"section-5"}},
	{5, "STEP 5 - Recognize Revenue When (or As) Performance Obligations Are Satisfied", []string{"section-6"}},
	{0, "Additional Considerations", []string{}}, // Catch-all for sections 7+
}

// getStepForSection returns the ASC 606 step for a given section ID
func getStepForSection(sectionID string) *asc606Step {
	for i := range asc606Steps {
		for _, id := range asc606Steps[i].Sections {
			if id == sectionID {
				return &asc606Steps[i]
			}
		}
	}
	// Return "Additional Considerations" for unmapped sections
	return &asc606Steps[len(asc606Steps)-1]
}

// ExportFilter specifies which items to include in export
type ExportFilter struct {
	Status     string // Filter by user_status (empty = all)
	Confidence string // Filter by llm_confidence (empty = all)
	SectionID  string // Filter by section ID (empty = all)
}

// ExcelExporter generates Excel files from analysis results
type ExcelExporter struct{}

// NewExcelExporter creates a new Excel exporter
func NewExcelExporter() *ExcelExporter {
	return &ExcelExporter{}
}

// Export generates an Excel file from analysis results (no filter)
func (e *ExcelExporter) Export(result *agreement.AnalysisResult, docs []agreement.Document) ([]byte, error) {
	return e.ExportFiltered(result, docs, ExportFilter{})
}

// ExportFiltered generates an Excel file with optional filtering
func (e *ExcelExporter) ExportFiltered(result *agreement.AnalysisResult, docs []agreement.Document, filter ExportFilter) ([]byte, error) {
	f := excelize.NewFile()
	defer f.Close()

	// Create styles
	styles := createStyles(f)

	// Sheet 1: Document Inventory
	e.createDocumentInventorySheet(f, result, docs, styles)

	// Sheet 2: Agreement Overview
	e.createAgreementOverviewSheet(f, result, docs, styles)

	// Sheet 3: ASC 606 Assessment
	e.createASC606AssessmentSheet(f, result, styles)

	// Sheet 4: Checklist Details (current detailed format)
	e.createChecklistDetailsSheet(f, result, filter, styles)

	// Sheet 5: Flags & Open Items
	e.createFlagsOpenItemsSheet(f, result, styles)

	// Delete the default Sheet1 if it exists and set active sheet
	if idx, err := f.GetSheetIndex("Sheet1"); err == nil && idx >= 0 {
		f.DeleteSheet("Sheet1")
	}
	f.SetActiveSheet(0)

	// Write to buffer
	buf, err := f.WriteToBuffer()
	if err != nil {
		return nil, fmt.Errorf("failed to write Excel: %w", err)
	}

	return buf.Bytes(), nil
}

// createDocumentInventorySheet creates the Document Inventory sheet
func (e *ExcelExporter) createDocumentInventorySheet(f *excelize.File, result *agreement.AnalysisResult, docs []agreement.Document, styles styleSet) {
	sheet := "1. Document Inventory"
	f.NewSheet(sheet)

	// Column widths
	f.SetColWidth(sheet, "A", "A", 5)
	f.SetColWidth(sheet, "B", "B", 35)
	f.SetColWidth(sheet, "C", "C", 20)
	f.SetColWidth(sheet, "D", "D", 15)
	f.SetColWidth(sheet, "E", "E", 30)
	f.SetColWidth(sheet, "F", "F", 20)
	f.SetColWidth(sheet, "G", "G", 40)

	row := 1

	// Title
	f.MergeCell(sheet, "A1", "G1")
	f.SetCellValue(sheet, "A1", "DOCUMENT INVENTORY")
	f.SetCellStyle(sheet, "A1", "G1", styles.mainTitle)
	f.SetRowHeight(sheet, 1, 28)
	row += 2

	// Document table header
	headers := []string{"#", "Document", "Type", "Date", "Parties", "Execution Status", "Notes"}
	for i, h := range headers {
		col, _ := excelize.ColumnNumberToName(i + 1)
		f.SetCellValue(sheet, fmt.Sprintf("%s%d", col, row), h)
	}
	f.SetCellStyle(sheet, fmt.Sprintf("A%d", row), fmt.Sprintf("G%d", row), styles.tableHeader)
	row++

	// Document rows
	for i, doc := range docs {
		f.SetCellValue(sheet, fmt.Sprintf("A%d", row), i+1)
		f.SetCellValue(sheet, fmt.Sprintf("B%d", row), doc.Filename)
		f.SetCellValue(sheet, fmt.Sprintf("C%d", row), "PDF") // Type
		f.SetCellValue(sheet, fmt.Sprintf("D%d", row), "")    // Date - would be extracted
		f.SetCellValue(sheet, fmt.Sprintf("E%d", row), "")    // Parties - would be extracted
		f.SetCellValue(sheet, fmt.Sprintf("F%d", row), "")    // Status - would be extracted
		f.SetCellValue(sheet, fmt.Sprintf("G%d", row), fmt.Sprintf("%d pages, SHA256: %s", doc.PageCount, truncateHash(doc.SHA256)))

		if i%2 == 0 {
			f.SetCellStyle(sheet, fmt.Sprintf("A%d", row), fmt.Sprintf("G%d", row), styles.dataRow)
		} else {
			f.SetCellStyle(sheet, fmt.Sprintf("A%d", row), fmt.Sprintf("G%d", row), styles.dataRowAlt)
		}
		row++
	}
	row++

	// Extract document inventory from section-0 if available
	section0 := findSection(result.Sections, "section-0")
	if section0 != nil {
		// Missing/Referenced Documents
		f.MergeCell(sheet, fmt.Sprintf("A%d", row), fmt.Sprintf("G%d", row))
		f.SetCellValue(sheet, fmt.Sprintf("A%d", row), "Missing/Referenced Documents")
		f.SetCellStyle(sheet, fmt.Sprintf("A%d", row), fmt.Sprintf("G%d", row), styles.sectionHeader)
		row++

		missingDocs := findItem(section0.Items, "0-2-missing-documents")
		if missingDocs != nil && missingDocs.LLMAnswer != "" {
			f.MergeCell(sheet, fmt.Sprintf("A%d", row), fmt.Sprintf("G%d", row))
			f.SetCellValue(sheet, fmt.Sprintf("A%d", row), missingDocs.LLMAnswer)
			f.SetCellStyle(sheet, fmt.Sprintf("A%d", row), fmt.Sprintf("G%d", row), styles.dataRow)
			row++
		} else {
			f.MergeCell(sheet, fmt.Sprintf("A%d", row), fmt.Sprintf("G%d", row))
			f.SetCellValue(sheet, fmt.Sprintf("A%d", row), "No missing documents identified")
			f.SetCellStyle(sheet, fmt.Sprintf("A%d", row), fmt.Sprintf("G%d", row), styles.dataRow)
			row++
		}
		row++

		// Document Precedence
		f.MergeCell(sheet, fmt.Sprintf("A%d", row), fmt.Sprintf("G%d", row))
		f.SetCellValue(sheet, fmt.Sprintf("A%d", row), "Document Precedence")
		f.SetCellStyle(sheet, fmt.Sprintf("A%d", row), fmt.Sprintf("G%d", row), styles.sectionHeader)
		row++

		precedence := findItem(section0.Items, "0-3-document-precedence")
		if precedence != nil && precedence.LLMAnswer != "" {
			f.MergeCell(sheet, fmt.Sprintf("A%d", row), fmt.Sprintf("G%d", row))
			f.SetCellValue(sheet, fmt.Sprintf("A%d", row), precedence.LLMAnswer)
			f.SetCellStyle(sheet, fmt.Sprintf("A%d", row), fmt.Sprintf("G%d", row), styles.dataRow)
		} else {
			f.MergeCell(sheet, fmt.Sprintf("A%d", row), fmt.Sprintf("G%d", row))
			f.SetCellValue(sheet, fmt.Sprintf("A%d", row), "No precedence clause found")
			f.SetCellStyle(sheet, fmt.Sprintf("A%d", row), fmt.Sprintf("G%d", row), styles.dataRow)
		}
	}
}

// createAgreementOverviewSheet creates the Agreement Overview sheet
func (e *ExcelExporter) createAgreementOverviewSheet(f *excelize.File, result *agreement.AnalysisResult, docs []agreement.Document, styles styleSet) {
	sheet := "2. Agreement Overview"
	f.NewSheet(sheet)

	// Column widths
	f.SetColWidth(sheet, "A", "A", 25)
	f.SetColWidth(sheet, "B", "B", 50)
	f.SetColWidth(sheet, "C", "C", 40)

	row := 1

	// Title
	f.MergeCell(sheet, "A1", "C1")
	f.SetCellValue(sheet, "A1", "AGREEMENT OVERVIEW")
	f.SetCellStyle(sheet, "A1", "C1", styles.mainTitle)
	f.SetRowHeight(sheet, 1, 28)
	row += 2

	// Headers
	f.SetCellValue(sheet, fmt.Sprintf("A%d", row), "Element")
	f.SetCellValue(sheet, fmt.Sprintf("B%d", row), "Detail")
	f.SetCellValue(sheet, fmt.Sprintf("C%d", row), "Citation")
	f.SetCellStyle(sheet, fmt.Sprintf("A%d", row), fmt.Sprintf("C%d", row), styles.tableHeader)
	row++

	// Get metadata
	meta := result.Metadata
	if meta == nil {
		meta = &agreement.ContractMetadata{}
	}

	// Overview from section-0 item 0-4-agreement-overview if available
	section0 := findSection(result.Sections, "section-0")
	overviewText := ""
	if section0 != nil {
		overview := findItem(section0.Items, "0-4-agreement-overview")
		if overview != nil {
			overviewText = overview.LLMAnswer
		}
	}

	// Build overview rows
	overviewRows := []struct {
		element string
		detail  string
		cite    string
	}{
		{"Customer", valueOrPlaceholder(meta.ClientName), ""},
		{"Vendor", "", ""},
		{"Arrangement Type", valueOrPlaceholder(meta.ContractType), ""},
		{"Products/Services", "", ""},
		{"Term", fmt.Sprintf("%s to %s", valueOrPlaceholder(meta.TermStart), valueOrPlaceholder(meta.TermEnd)), ""},
		{"Commencement", valueOrPlaceholder(meta.EffectiveDate), ""},
		{"Renewal", "", ""},
		{"Termination Rights", "", ""},
		{"Refund Provisions", "", ""},
		{"Pricing Model", "", ""},
		{"Total Fixed Fees", valueOrPlaceholder(meta.TotalValue), ""},
		{"Variable Fee Sources", "", ""},
		{"Billing Schedule", "", ""},
		{"Payment Terms", "", ""},
	}

	// Try to extract values from analysis sections
	for i := range overviewRows {
		or := &overviewRows[i]
		switch or.element {
		case "Products/Services":
			if s := findSection(result.Sections, "section-3"); s != nil {
				if item := findItem(s.Items, "3-1-software"); item != nil && item.LLMAnswer != "" {
					or.detail = truncateText(item.LLMAnswer, 200)
					or.cite = formatCitation(item.Citation)
				}
			}
		case "Renewal":
			if s := findSection(result.Sections, "section-2"); s != nil {
				if item := findItem(s.Items, "2-2-renewal"); item != nil && item.LLMAnswer != "" {
					or.detail = truncateText(item.LLMAnswer, 200)
					or.cite = formatCitation(item.Citation)
				}
			}
		case "Termination Rights":
			if s := findSection(result.Sections, "section-2"); s != nil {
				if item := findItem(s.Items, "2-3-termination"); item != nil && item.LLMAnswer != "" {
					or.detail = truncateText(item.LLMAnswer, 200)
					or.cite = formatCitation(item.Citation)
				}
			}
		case "Payment Terms":
			if s := findSection(result.Sections, "section-1"); s != nil {
				if item := findItem(s.Items, "1-3-payment-terms"); item != nil && item.LLMAnswer != "" {
					or.detail = truncateText(item.LLMAnswer, 200)
					or.cite = formatCitation(item.Citation)
				}
			}
		}
	}

	// Write overview rows
	for i, or := range overviewRows {
		f.SetCellValue(sheet, fmt.Sprintf("A%d", row), or.element)
		f.SetCellValue(sheet, fmt.Sprintf("B%d", row), or.detail)
		f.SetCellValue(sheet, fmt.Sprintf("C%d", row), or.cite)
		if i%2 == 0 {
			f.SetCellStyle(sheet, fmt.Sprintf("A%d", row), fmt.Sprintf("C%d", row), styles.dataRow)
		} else {
			f.SetCellStyle(sheet, fmt.Sprintf("A%d", row), fmt.Sprintf("C%d", row), styles.dataRowAlt)
		}
		row++
	}
	row++

	// If we have overview text from AI, add it
	if overviewText != "" {
		f.MergeCell(sheet, fmt.Sprintf("A%d", row), fmt.Sprintf("C%d", row))
		f.SetCellValue(sheet, fmt.Sprintf("A%d", row), "AI-Generated Overview")
		f.SetCellStyle(sheet, fmt.Sprintf("A%d", row), fmt.Sprintf("C%d", row), styles.sectionHeader)
		row++
		f.MergeCell(sheet, fmt.Sprintf("A%d", row), fmt.Sprintf("C%d", row))
		f.SetCellValue(sheet, fmt.Sprintf("A%d", row), overviewText)
		f.SetCellStyle(sheet, fmt.Sprintf("A%d", row), fmt.Sprintf("C%d", row), styles.dataRow)
	}

	// Workflow section
	row += 2
	f.MergeCell(sheet, fmt.Sprintf("A%d", row), fmt.Sprintf("C%d", row))
	f.SetCellValue(sheet, fmt.Sprintf("A%d", row), "Workflow Information")
	f.SetCellStyle(sheet, fmt.Sprintf("A%d", row), fmt.Sprintf("C%d", row), styles.sectionHeader)
	row++

	f.SetCellValue(sheet, fmt.Sprintf("A%d", row), "Prepared By")
	f.SetCellValue(sheet, fmt.Sprintf("B%d", row), valueOrPlaceholder(meta.PreparedBy))
	f.SetCellValue(sheet, fmt.Sprintf("C%d", row), valueOrPlaceholder(meta.PreparedDate))
	f.SetCellStyle(sheet, fmt.Sprintf("A%d", row), fmt.Sprintf("C%d", row), styles.dataRow)
	row++

	f.SetCellValue(sheet, fmt.Sprintf("A%d", row), "Reviewed By")
	f.SetCellValue(sheet, fmt.Sprintf("B%d", row), valueOrPlaceholder(meta.ReviewedBy))
	f.SetCellValue(sheet, fmt.Sprintf("C%d", row), valueOrPlaceholder(meta.ReviewedDate))
	f.SetCellStyle(sheet, fmt.Sprintf("A%d", row), fmt.Sprintf("C%d", row), styles.dataRowAlt)
	row++

	f.SetCellValue(sheet, fmt.Sprintf("A%d", row), "Generated")
	f.SetCellValue(sheet, fmt.Sprintf("B%d", row), time.Now().Format("2006-01-02 15:04:05"))
	f.SetCellValue(sheet, fmt.Sprintf("C%d", row), result.TemplateUsed)
	f.SetCellStyle(sheet, fmt.Sprintf("A%d", row), fmt.Sprintf("C%d", row), styles.dataRow)
}

// createASC606AssessmentSheet creates the ASC 606 Assessment sheet
func (e *ExcelExporter) createASC606AssessmentSheet(f *excelize.File, result *agreement.AnalysisResult, styles styleSet) {
	sheet := "3. ASC 606 Assessment"
	f.NewSheet(sheet)

	// Column widths
	f.SetColWidth(sheet, "A", "A", 30)
	f.SetColWidth(sheet, "B", "B", 60)
	f.SetColWidth(sheet, "C", "C", 30)

	row := 1

	// Title
	f.MergeCell(sheet, "A1", "C1")
	f.SetCellValue(sheet, "A1", "ASC 606 REVENUE ACCOUNTING ASSESSMENT")
	f.SetCellStyle(sheet, "A1", "C1", styles.mainTitle)
	f.SetRowHeight(sheet, 1, 28)
	row += 2

	// Assessment sections matching the output template
	assessmentSections := []struct {
		title      string
		sectionIDs []string
		itemIDs    []string
	}{
		{"3.1 Contract Existence & Combination", []string{"section-1", "section-2"}, []string{"1-1-approval", "1-4-commercial-substance", "2-4-combination"}},
		{"3.2 Performance Obligations", []string{"section-3"}, []string{"3-1-software", "3-8-distinct-analysis", "3-10-series"}},
		{"3.3 Licensing / Hosting / IP", []string{"section-7"}, []string{"7-1-license-classification", "7-3-software-specific"}},
		{"3.4 Transaction Price - Fixed", []string{"section-4"}, []string{"4-1-fixed"}},
		{"3.5 Variable Consideration & Constraint", []string{"section-4"}, []string{"4-2-variable-volume", "4-3-variable-performance", "4-5-constraint"}},
		{"3.6 Significant Financing Component", []string{"section-4"}, []string{"4-6-financing"}},
		{"3.7 Allocation / SSP", []string{"section-5"}, []string{"5-1-ssp", "5-2-ssp-estimation"}},
		{"3.8 Timing / Pattern", []string{"section-6"}, []string{"6-1-over-time-criteria", "6-4-progress-measure", "6-5-point-in-time"}},
		{"3.9 Contract Modifications", []string{"section-8"}, []string{"8-1-modifications", "8-2-separate-contract"}},
		{"3.10 Principal vs. Agent", []string{"section-9"}, []string{"9-1-control", "9-2-indicators"}},
		{"3.11 Contract Costs (ASC 340-40)", []string{"section-10"}, []string{"10-1-costs-to-obtain", "10-3-costs-to-fulfill"}},
		{"3.12 Presentation & Disclosure", []string{"section-11", "section-15"}, []string{"11-1-contract-asset", "11-2-contract-liability", "15-1-disaggregation"}},
	}

	for _, as := range assessmentSections {
		// Section header
		f.MergeCell(sheet, fmt.Sprintf("A%d", row), fmt.Sprintf("C%d", row))
		f.SetCellValue(sheet, fmt.Sprintf("A%d", row), as.title)
		f.SetCellStyle(sheet, fmt.Sprintf("A%d", row), fmt.Sprintf("C%d", row), styles.stepHeader)
		row++

		// Find and display key items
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
					// Item prompt (shortened)
					promptShort := truncateText(item.Prompt, 100)
					f.SetCellValue(sheet, fmt.Sprintf("A%d", row), promptShort)
					f.SetCellValue(sheet, fmt.Sprintf("B%d", row), truncateText(item.LLMAnswer, 300))
					f.SetCellValue(sheet, fmt.Sprintf("C%d", row), fmt.Sprintf("[%s] %s", item.LLMConfidence, formatCitation(item.Citation)))
					f.SetCellStyle(sheet, fmt.Sprintf("A%d", row), fmt.Sprintf("C%d", row), styles.dataRow)
					row++
				}
			}
		}
		if !foundAny {
			f.SetCellValue(sheet, fmt.Sprintf("A%d", row), "No findings")
			f.SetCellValue(sheet, fmt.Sprintf("B%d", row), "")
			f.SetCellValue(sheet, fmt.Sprintf("C%d", row), "")
			f.SetCellStyle(sheet, fmt.Sprintf("A%d", row), fmt.Sprintf("C%d", row), styles.dataRow)
			row++
		}
		row++
	}
}

// createChecklistDetailsSheet creates the detailed checklist sheet
func (e *ExcelExporter) createChecklistDetailsSheet(f *excelize.File, result *agreement.AnalysisResult, filter ExportFilter, styles styleSet) {
	sheet := "4. Checklist Details"
	f.NewSheet(sheet)

	// Column widths
	f.SetColWidth(sheet, "A", "A", 20)
	f.SetColWidth(sheet, "B", "B", 15)
	f.SetColWidth(sheet, "C", "C", 50)
	f.SetColWidth(sheet, "D", "D", 12)
	f.SetColWidth(sheet, "E", "E", 12)
	f.SetColWidth(sheet, "F", "F", 15)
	f.SetColWidth(sheet, "G", "G", 40)

	row := 1

	// Title
	f.MergeCell(sheet, "A1", "G1")
	f.SetCellValue(sheet, "A1", "CHECKLIST RESULTS")
	f.SetCellStyle(sheet, "A1", "G1", styles.mainTitle)
	f.SetRowHeight(sheet, 1, 28)
	row++

	// Headers
	headers := []string{"Section", "Item", "Finding", "Evidence", "Confidence", "Status", "Follow-up"}
	for i, h := range headers {
		col, _ := excelize.ColumnNumberToName(i + 1)
		f.SetCellValue(sheet, fmt.Sprintf("%s%d", col, row), h)
	}
	f.SetCellStyle(sheet, fmt.Sprintf("A%d", row), fmt.Sprintf("G%d", row), styles.tableHeader)
	row++

	// Data rows with step and section grouping
	currentStepTitle := ""
	rowAlt := false

	for _, section := range result.Sections {
		if filter.SectionID != "" && section.ID != filter.SectionID {
			continue
		}

		// Check if section has any matching items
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

		// Check if we need to write a new ASC 606 step header
		step := getStepForSection(section.ID)
		if step.Title != currentStepTitle && section.ID != "section-0" { // Skip step header for section-0
			currentStepTitle = step.Title
			if row > 3 {
				row++
			}
			f.MergeCell(sheet, fmt.Sprintf("A%d", row), fmt.Sprintf("G%d", row))
			f.SetCellValue(sheet, fmt.Sprintf("A%d", row), step.Title)
			f.SetCellStyle(sheet, fmt.Sprintf("A%d", row), fmt.Sprintf("G%d", row), styles.stepHeader)
			f.SetRowHeight(sheet, row, 24)
			row++
		}

		// Section header
		f.MergeCell(sheet, fmt.Sprintf("A%d", row), fmt.Sprintf("G%d", row))
		f.SetCellValue(sheet, fmt.Sprintf("A%d", row), "    "+section.Title)
		f.SetCellStyle(sheet, fmt.Sprintf("A%d", row), fmt.Sprintf("G%d", row), styles.sectionHeader)
		row++
		rowAlt = false

		for _, item := range section.Items {
			if !matchesFilter(item, filter) {
				continue
			}

			// Determine status text
			status := "OK"
			if item.UserStatus == agreement.UserStatusOverridden || item.UserStatus == agreement.UserStatusFlagged {
				status = "Flag"
			} else if item.LLMConfidence == agreement.ConfidenceLow {
				status = "Review"
			} else if item.LLMAnswer == "" || strings.Contains(strings.ToLower(item.LLMAnswer), "not found") {
				status = "NF"
			}

			// Row style
			var rowStyle int
			if rowAlt {
				rowStyle = styles.dataRowAlt
			} else {
				rowStyle = styles.dataRow
			}
			rowAlt = !rowAlt

			f.SetCellValue(sheet, fmt.Sprintf("A%d", row), "")
			f.SetCellValue(sheet, fmt.Sprintf("B%d", row), item.ID)
			f.SetCellValue(sheet, fmt.Sprintf("C%d", row), truncateText(item.LLMAnswer, 200))
			f.SetCellValue(sheet, fmt.Sprintf("D%d", row), formatCitation(item.Citation))
			f.SetCellValue(sheet, fmt.Sprintf("E%d", row), string(item.LLMConfidence))
			f.SetCellValue(sheet, fmt.Sprintf("F%d", row), status)
			f.SetCellValue(sheet, fmt.Sprintf("G%d", row), item.UserNotes)
			f.SetCellStyle(sheet, fmt.Sprintf("A%d", row), fmt.Sprintf("G%d", row), rowStyle)
			row++
		}
	}

	// Legend
	row += 2
	f.MergeCell(sheet, fmt.Sprintf("A%d", row), fmt.Sprintf("G%d", row))
	f.SetCellValue(sheet, fmt.Sprintf("A%d", row), "Legend: Confidence: H=High, M=Medium, L=Low | Status: OK=Found and clear, Flag=Requires attention, NF=Not found, Review=Needs review")
	f.SetCellStyle(sheet, fmt.Sprintf("A%d", row), fmt.Sprintf("G%d", row), styles.dataRow)

	// Freeze header rows
	f.SetPanes(sheet, &excelize.Panes{
		Freeze:      true,
		Split:       false,
		XSplit:      0,
		YSplit:      2,
		TopLeftCell: "A3",
		ActivePane:  "bottomLeft",
	})
}

// createFlagsOpenItemsSheet creates the Flags & Open Items sheet
func (e *ExcelExporter) createFlagsOpenItemsSheet(f *excelize.File, result *agreement.AnalysisResult, styles styleSet) {
	sheet := "5. Flags & Open Items"
	f.NewSheet(sheet)

	// Column widths
	f.SetColWidth(sheet, "A", "A", 5)
	f.SetColWidth(sheet, "B", "B", 20)
	f.SetColWidth(sheet, "C", "C", 40)
	f.SetColWidth(sheet, "D", "D", 40)
	f.SetColWidth(sheet, "E", "E", 20)
	f.SetColWidth(sheet, "F", "F", 30)

	row := 1

	// Title
	f.MergeCell(sheet, "A1", "F1")
	f.SetCellValue(sheet, "A1", "FLAGGED ITEMS & OPEN QUESTIONS")
	f.SetCellStyle(sheet, "A1", "F1", styles.mainTitle)
	f.SetRowHeight(sheet, 1, 28)
	row += 2

	// Section: Flagged Items (from Section 17 - Red Flags)
	f.MergeCell(sheet, fmt.Sprintf("A%d", row), fmt.Sprintf("F%d", row))
	f.SetCellValue(sheet, fmt.Sprintf("A%d", row), "Revenue Risk / Judgment Items")
	f.SetCellStyle(sheet, fmt.Sprintf("A%d", row), fmt.Sprintf("F%d", row), styles.stepHeader)
	row++

	headers := []string{"#", "Flag", "Description", "Why It Matters", "Citation", "Recommended Action"}
	for i, h := range headers {
		col, _ := excelize.ColumnNumberToName(i + 1)
		f.SetCellValue(sheet, fmt.Sprintf("%s%d", col, row), h)
	}
	f.SetCellStyle(sheet, fmt.Sprintf("A%d", row), fmt.Sprintf("F%d", row), styles.tableHeader)
	row++

	flagNum := 1
	section17 := findSection(result.Sections, "section-17")
	if section17 != nil {
		for _, item := range section17.Items {
			if item.LLMAnswer != "" && !strings.Contains(strings.ToLower(item.LLMAnswer), "no ") && !strings.Contains(strings.ToLower(item.LLMAnswer), "none") {
				f.SetCellValue(sheet, fmt.Sprintf("A%d", row), fmt.Sprintf("F%d", flagNum))
				f.SetCellValue(sheet, fmt.Sprintf("B%d", row), item.ID)
				f.SetCellValue(sheet, fmt.Sprintf("C%d", row), truncateText(item.LLMAnswer, 150))
				f.SetCellValue(sheet, fmt.Sprintf("D%d", row), item.Prompt)
				f.SetCellValue(sheet, fmt.Sprintf("E%d", row), formatCitation(item.Citation))
				f.SetCellValue(sheet, fmt.Sprintf("F%d", row), item.UserNotes)
				f.SetCellStyle(sheet, fmt.Sprintf("A%d", row), fmt.Sprintf("F%d", row), styles.flagRow)
				row++
				flagNum++
			}
		}
	}

	// Also include any items with low confidence or user override
	for _, section := range result.Sections {
		for _, item := range section.Items {
			if item.UserStatus == agreement.UserStatusOverridden || item.UserStatus == agreement.UserStatusFlagged {
				f.SetCellValue(sheet, fmt.Sprintf("A%d", row), fmt.Sprintf("F%d", flagNum))
				f.SetCellValue(sheet, fmt.Sprintf("B%d", row), item.ID)
				f.SetCellValue(sheet, fmt.Sprintf("C%d", row), "User Override/Flag")
				f.SetCellValue(sheet, fmt.Sprintf("D%d", row), item.UserOverride)
				f.SetCellValue(sheet, fmt.Sprintf("E%d", row), formatCitation(item.Citation))
				f.SetCellValue(sheet, fmt.Sprintf("F%d", row), item.UserNotes)
				f.SetCellStyle(sheet, fmt.Sprintf("A%d", row), fmt.Sprintf("F%d", row), styles.flagRow)
				row++
				flagNum++
			}
		}
	}

	if flagNum == 1 {
		f.MergeCell(sheet, fmt.Sprintf("A%d", row), fmt.Sprintf("F%d", row))
		f.SetCellValue(sheet, fmt.Sprintf("A%d", row), "No flagged items identified")
		f.SetCellStyle(sheet, fmt.Sprintf("A%d", row), fmt.Sprintf("F%d", row), styles.dataRow)
		row++
	}
	row += 2

	// Section: Missing Documents
	f.MergeCell(sheet, fmt.Sprintf("A%d", row), fmt.Sprintf("F%d", row))
	f.SetCellValue(sheet, fmt.Sprintf("A%d", row), "Missing Documents")
	f.SetCellStyle(sheet, fmt.Sprintf("A%d", row), fmt.Sprintf("F%d", row), styles.sectionHeader)
	row++

	section0 := findSection(result.Sections, "section-0")
	if section0 != nil {
		missingDocs := findItem(section0.Items, "0-2-missing-documents")
		if missingDocs != nil && missingDocs.LLMAnswer != "" {
			f.MergeCell(sheet, fmt.Sprintf("A%d", row), fmt.Sprintf("F%d", row))
			f.SetCellValue(sheet, fmt.Sprintf("A%d", row), missingDocs.LLMAnswer)
			f.SetCellStyle(sheet, fmt.Sprintf("A%d", row), fmt.Sprintf("F%d", row), styles.openRow)
			row++
		} else {
			f.MergeCell(sheet, fmt.Sprintf("A%d", row), fmt.Sprintf("F%d", row))
			f.SetCellValue(sheet, fmt.Sprintf("A%d", row), "No missing documents identified")
			f.SetCellStyle(sheet, fmt.Sprintf("A%d", row), fmt.Sprintf("F%d", row), styles.dataRow)
			row++
		}
	}
	row++

	// Section: Missing Policy Inputs
	f.MergeCell(sheet, fmt.Sprintf("A%d", row), fmt.Sprintf("F%d", row))
	f.SetCellValue(sheet, fmt.Sprintf("A%d", row), "Missing Policy Inputs")
	f.SetCellStyle(sheet, fmt.Sprintf("A%d", row), fmt.Sprintf("F%d", row), styles.sectionHeader)
	row++

	policyInputs := []struct {
		policy      string
		section     string
		sectionID   string
		itemID      string
		description string
	}{
		{"SSP Methodology", "3.7", "section-5", "5-2-ssp-estimation", "Standalone selling price estimation approach"},
		{"Variable Consideration Constraint", "3.5", "section-4", "4-5-constraint", "Constraint assessment methodology"},
		{"Progress Measurement", "3.8", "section-6", "6-4-progress-measure", "Measure of progress for over-time recognition"},
		{"Contract Cost Amortization", "3.11", "section-10", "10-4-amortization", "Amortization period and method"},
	}

	policyNum := 1
	for _, pi := range policyInputs {
		section := findSection(result.Sections, pi.sectionID)
		if section != nil {
			item := findItem(section.Items, pi.itemID)
			if item != nil && (item.LLMAnswer == "" || item.LLMConfidence == agreement.ConfidenceLow) {
				f.SetCellValue(sheet, fmt.Sprintf("A%d", row), fmt.Sprintf("P%d", policyNum))
				f.SetCellValue(sheet, fmt.Sprintf("B%d", row), pi.policy)
				f.SetCellValue(sheet, fmt.Sprintf("C%d", row), pi.section)
				f.SetCellValue(sheet, fmt.Sprintf("D%d", row), pi.description)
				f.SetCellValue(sheet, fmt.Sprintf("E%d", row), "")
				f.SetCellValue(sheet, fmt.Sprintf("F%d", row), "Policy input needed")
				f.SetCellStyle(sheet, fmt.Sprintf("A%d", row), fmt.Sprintf("F%d", row), styles.openRow)
				row++
				policyNum++
			}
		}
	}

	if policyNum == 1 {
		f.MergeCell(sheet, fmt.Sprintf("A%d", row), fmt.Sprintf("F%d", row))
		f.SetCellValue(sheet, fmt.Sprintf("A%d", row), "No missing policy inputs identified")
		f.SetCellStyle(sheet, fmt.Sprintf("A%d", row), fmt.Sprintf("F%d", row), styles.dataRow)
		row++
	}
	row++

	// Section: Documentation Requirements
	f.MergeCell(sheet, fmt.Sprintf("A%d", row), fmt.Sprintf("F%d", row))
	f.SetCellValue(sheet, fmt.Sprintf("A%d", row), "Documentation Requirements (Section 18)")
	f.SetCellStyle(sheet, fmt.Sprintf("A%d", row), fmt.Sprintf("F%d", row), styles.sectionHeader)
	row++

	section18 := findSection(result.Sections, "section-18")
	if section18 != nil {
		for _, item := range section18.Items {
			if item.LLMAnswer != "" {
				f.SetCellValue(sheet, fmt.Sprintf("A%d", row), "")
				f.SetCellValue(sheet, fmt.Sprintf("B%d", row), item.ID)
				f.MergeCell(sheet, fmt.Sprintf("C%d", row), fmt.Sprintf("F%d", row))
				f.SetCellValue(sheet, fmt.Sprintf("C%d", row), truncateText(item.LLMAnswer, 200))
				f.SetCellStyle(sheet, fmt.Sprintf("A%d", row), fmt.Sprintf("F%d", row), styles.dataRow)
				row++
			}
		}
	}

	// Footer disclaimer
	row += 2
	f.MergeCell(sheet, fmt.Sprintf("A%d", row), fmt.Sprintf("F%d", row))
	f.SetCellValue(sheet, fmt.Sprintf("A%d", row), "This summary is prepared for revenue accounting purposes under US GAAP (ASC 606). All conclusions require human review and approval by qualified accounting personnel.")
	f.SetCellStyle(sheet, fmt.Sprintf("A%d", row), fmt.Sprintf("F%d", row), styles.dataRow)
}

// styleSet holds all the styles used in the export
type styleSet struct {
	mainTitle     int
	stepHeader    int
	sectionHeader int
	tableHeader   int
	labelCell     int
	valueCell     int
	dataRow       int
	dataRowAlt    int
	flagRow       int // For flagged items
	openRow       int // For open items
}

// createStyles creates all the styles needed for the export
func createStyles(f *excelize.File) styleSet {
	var styles styleSet

	// Main title style
	styles.mainTitle, _ = f.NewStyle(&excelize.Style{
		Font: &excelize.Font{
			Bold:  true,
			Size:  14,
			Color: colorDarkText,
		},
		Fill: excelize.Fill{
			Type:    "pattern",
			Color:   []string{colorTanHeader},
			Pattern: 1,
		},
		Alignment: &excelize.Alignment{
			Horizontal: "center",
			Vertical:   "center",
		},
		Border: []excelize.Border{
			{Type: "left", Color: "808080", Style: 1},
			{Type: "top", Color: "808080", Style: 1},
			{Type: "bottom", Color: "808080", Style: 1},
			{Type: "right", Color: "808080", Style: 1},
		},
	})

	// ASC 606 Step header style
	styles.stepHeader, _ = f.NewStyle(&excelize.Style{
		Font: &excelize.Font{
			Bold:  true,
			Size:  12,
			Color: colorWhite,
		},
		Fill: excelize.Fill{
			Type:    "pattern",
			Color:   []string{colorStepHeader},
			Pattern: 1,
		},
		Alignment: &excelize.Alignment{
			Horizontal: "left",
			Vertical:   "center",
		},
		Border: []excelize.Border{
			{Type: "left", Color: "808080", Style: 2},
			{Type: "top", Color: "808080", Style: 2},
			{Type: "bottom", Color: "808080", Style: 2},
			{Type: "right", Color: "808080", Style: 2},
		},
	})

	// Section header style
	styles.sectionHeader, _ = f.NewStyle(&excelize.Style{
		Font: &excelize.Font{
			Bold:  true,
			Size:  11,
			Color: colorDarkText,
		},
		Fill: excelize.Fill{
			Type:    "pattern",
			Color:   []string{colorSectionHeader},
			Pattern: 1,
		},
		Alignment: &excelize.Alignment{
			Horizontal: "left",
			Vertical:   "center",
		},
		Border: []excelize.Border{
			{Type: "left", Color: "808080", Style: 1},
			{Type: "top", Color: "808080", Style: 1},
			{Type: "bottom", Color: "808080", Style: 1},
			{Type: "right", Color: "808080", Style: 1},
		},
	})

	// Table header style
	styles.tableHeader, _ = f.NewStyle(&excelize.Style{
		Font: &excelize.Font{
			Bold:  true,
			Size:  10,
			Color: colorDarkText,
		},
		Fill: excelize.Fill{
			Type:    "pattern",
			Color:   []string{colorTanHeader},
			Pattern: 1,
		},
		Alignment: &excelize.Alignment{
			Horizontal: "center",
			Vertical:   "center",
			WrapText:   true,
		},
		Border: []excelize.Border{
			{Type: "left", Color: "808080", Style: 1},
			{Type: "top", Color: "808080", Style: 1},
			{Type: "bottom", Color: "808080", Style: 2},
			{Type: "right", Color: "808080", Style: 1},
		},
	})

	// Label cell style
	styles.labelCell, _ = f.NewStyle(&excelize.Style{
		Font: &excelize.Font{
			Bold: true,
			Size: 10,
		},
		Alignment: &excelize.Alignment{
			Horizontal: "left",
			Vertical:   "center",
		},
		Border: []excelize.Border{
			{Type: "left", Color: "C0C0C0", Style: 1},
			{Type: "top", Color: "C0C0C0", Style: 1},
			{Type: "bottom", Color: "C0C0C0", Style: 1},
			{Type: "right", Color: "C0C0C0", Style: 1},
		},
	})

	// Value cell style
	styles.valueCell, _ = f.NewStyle(&excelize.Style{
		Font: &excelize.Font{
			Size: 10,
		},
		Alignment: &excelize.Alignment{
			Horizontal: "left",
			Vertical:   "center",
		},
		Border: []excelize.Border{
			{Type: "left", Color: "C0C0C0", Style: 1},
			{Type: "top", Color: "C0C0C0", Style: 1},
			{Type: "bottom", Color: "C0C0C0", Style: 1},
			{Type: "right", Color: "C0C0C0", Style: 1},
		},
	})

	// Data row style (white background)
	styles.dataRow, _ = f.NewStyle(&excelize.Style{
		Font: &excelize.Font{
			Size: 10,
		},
		Fill: excelize.Fill{
			Type:    "pattern",
			Color:   []string{colorWhite},
			Pattern: 1,
		},
		Alignment: &excelize.Alignment{
			Horizontal: "left",
			Vertical:   "top",
			WrapText:   true,
		},
		Border: []excelize.Border{
			{Type: "left", Color: "C0C0C0", Style: 1},
			{Type: "top", Color: "C0C0C0", Style: 1},
			{Type: "bottom", Color: "C0C0C0", Style: 1},
			{Type: "right", Color: "C0C0C0", Style: 1},
		},
	})

	// Alternating data row style
	styles.dataRowAlt, _ = f.NewStyle(&excelize.Style{
		Font: &excelize.Font{
			Size: 10,
		},
		Fill: excelize.Fill{
			Type:    "pattern",
			Color:   []string{colorLightGray},
			Pattern: 1,
		},
		Alignment: &excelize.Alignment{
			Horizontal: "left",
			Vertical:   "top",
			WrapText:   true,
		},
		Border: []excelize.Border{
			{Type: "left", Color: "C0C0C0", Style: 1},
			{Type: "top", Color: "C0C0C0", Style: 1},
			{Type: "bottom", Color: "C0C0C0", Style: 1},
			{Type: "right", Color: "C0C0C0", Style: 1},
		},
	})

	// Flag row style (light red background)
	styles.flagRow, _ = f.NewStyle(&excelize.Style{
		Font: &excelize.Font{
			Size: 10,
		},
		Fill: excelize.Fill{
			Type:    "pattern",
			Color:   []string{colorFlagRed},
			Pattern: 1,
		},
		Alignment: &excelize.Alignment{
			Horizontal: "left",
			Vertical:   "top",
			WrapText:   true,
		},
		Border: []excelize.Border{
			{Type: "left", Color: "C0C0C0", Style: 1},
			{Type: "top", Color: "C0C0C0", Style: 1},
			{Type: "bottom", Color: "C0C0C0", Style: 1},
			{Type: "right", Color: "C0C0C0", Style: 1},
		},
	})

	// Open item row style (light blue background)
	styles.openRow, _ = f.NewStyle(&excelize.Style{
		Font: &excelize.Font{
			Size: 10,
		},
		Fill: excelize.Fill{
			Type:    "pattern",
			Color:   []string{colorOpenBlue},
			Pattern: 1,
		},
		Alignment: &excelize.Alignment{
			Horizontal: "left",
			Vertical:   "top",
			WrapText:   true,
		},
		Border: []excelize.Border{
			{Type: "left", Color: "C0C0C0", Style: 1},
			{Type: "top", Color: "C0C0C0", Style: 1},
			{Type: "bottom", Color: "C0C0C0", Style: 1},
			{Type: "right", Color: "C0C0C0", Style: 1},
		},
	})

	return styles
}

// Helper functions

func findSection(sections []agreement.AnalysisSection, id string) *agreement.AnalysisSection {
	for i := range sections {
		if sections[i].ID == id {
			return &sections[i]
		}
	}
	return nil
}

func findItem(items []agreement.AnalyzedItem, id string) *agreement.AnalyzedItem {
	for i := range items {
		if items[i].ID == id {
			return &items[i]
		}
	}
	return nil
}

func truncateHash(hash string) string {
	if len(hash) > 16 {
		return hash[:16] + "..."
	}
	return hash
}

func truncateText(text string, maxLen int) string {
	if len(text) > maxLen {
		return text[:maxLen] + "..."
	}
	return text
}

func formatCitation(citation *agreement.Citation) string {
	if citation == nil {
		return ""
	}
	return fmt.Sprintf("Page %d", citation.PageNumber)
}

func matchesFilter(item agreement.AnalyzedItem, filter ExportFilter) bool {
	if filter.Status != "" && string(item.UserStatus) != filter.Status {
		if !(filter.Status == "overridden" && item.UserStatus == agreement.UserStatusFlagged) {
			return false
		}
	}
	if filter.Confidence != "" && !strings.EqualFold(string(item.LLMConfidence), filter.Confidence) {
		return false
	}
	return true
}

func valueOrPlaceholder(value string) string {
	if value == "" {
		return "—"
	}
	return value
}
