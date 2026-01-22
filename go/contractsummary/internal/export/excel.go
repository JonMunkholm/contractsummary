package export

import (
	"fmt"
	"time"

	"github.com/jonmunkholm/contractsummary/internal/agreement"
	"github.com/xuri/excelize/v2"
)

// ExcelExporter generates Excel files from analysis results
type ExcelExporter struct{}

// NewExcelExporter creates a new Excel exporter
func NewExcelExporter() *ExcelExporter {
	return &ExcelExporter{}
}

// Export generates an Excel file from analysis results
func (e *ExcelExporter) Export(result *agreement.AnalysisResult, docs []agreement.Document) ([]byte, error) {
	f := excelize.NewFile()
	defer f.Close()

	// Create Summary sheet
	summarySheet := "Summary"
	f.SetSheetName("Sheet1", summarySheet)

	// Summary headers
	f.SetCellValue(summarySheet, "A1", "Contract Analysis Summary")
	f.SetCellValue(summarySheet, "A3", "Generated:")
	f.SetCellValue(summarySheet, "B3", time.Now().Format("2006-01-02 15:04:05"))
	f.SetCellValue(summarySheet, "A4", "Documents:")
	f.SetCellValue(summarySheet, "B4", len(docs))

	// Count statistics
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

	f.SetCellValue(summarySheet, "A6", "Total Items:")
	f.SetCellValue(summarySheet, "B6", total)
	f.SetCellValue(summarySheet, "A7", "Pending:")
	f.SetCellValue(summarySheet, "B7", pending)
	f.SetCellValue(summarySheet, "A8", "Confirmed:")
	f.SetCellValue(summarySheet, "B8", confirmed)
	f.SetCellValue(summarySheet, "A9", "Flagged/Overridden:")
	f.SetCellValue(summarySheet, "B9", flagged)

	// Create Details sheet
	detailsSheet := "Details"
	f.NewSheet(detailsSheet)

	// Headers
	headers := []string{"Section", "Question", "AI Answer", "Confidence", "Status", "Override", "Notes", "Citation Page"}
	for i, h := range headers {
		col, _ := excelize.ColumnNumberToName(i + 1)
		f.SetCellValue(detailsSheet, col+"1", h)
	}

	// Style headers
	headerStyle, _ := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Bold: true},
		Fill:      excelize.Fill{Type: "pattern", Color: []string{"E0E0E0"}, Pattern: 1},
		Alignment: &excelize.Alignment{Horizontal: "center"},
	})
	f.SetRowStyle(detailsSheet, 1, 1, headerStyle)

	// Data rows
	row := 2
	for _, section := range result.Sections {
		for _, item := range section.Items {
			f.SetCellValue(detailsSheet, fmt.Sprintf("A%d", row), section.Title)
			f.SetCellValue(detailsSheet, fmt.Sprintf("B%d", row), item.Prompt)
			f.SetCellValue(detailsSheet, fmt.Sprintf("C%d", row), item.LLMAnswer)
			f.SetCellValue(detailsSheet, fmt.Sprintf("D%d", row), string(item.LLMConfidence))
			f.SetCellValue(detailsSheet, fmt.Sprintf("E%d", row), string(item.UserStatus))
			f.SetCellValue(detailsSheet, fmt.Sprintf("F%d", row), item.UserOverride)
			f.SetCellValue(detailsSheet, fmt.Sprintf("G%d", row), item.UserNotes)
			if item.Citation != nil {
				f.SetCellValue(detailsSheet, fmt.Sprintf("H%d", row), item.Citation.PageNumber)
			}
			row++
		}
	}

	// Set column widths
	f.SetColWidth(detailsSheet, "A", "A", 20)
	f.SetColWidth(detailsSheet, "B", "B", 40)
	f.SetColWidth(detailsSheet, "C", "C", 50)
	f.SetColWidth(detailsSheet, "D", "D", 12)
	f.SetColWidth(detailsSheet, "E", "E", 12)
	f.SetColWidth(detailsSheet, "F", "F", 30)
	f.SetColWidth(detailsSheet, "G", "G", 30)
	f.SetColWidth(detailsSheet, "H", "H", 12)

	// Write to buffer
	buf, err := f.WriteToBuffer()
	if err != nil {
		return nil, fmt.Errorf("failed to write Excel: %w", err)
	}

	return buf.Bytes(), nil
}
