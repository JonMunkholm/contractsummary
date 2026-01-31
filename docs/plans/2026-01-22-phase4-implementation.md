# Phase 4: Export - Implementation Plan

> **For Claude:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task.

**Goal:** Add export functionality to generate Excel spreadsheets and PDF reports of review results, allowing accountants to share findings with stakeholders and maintain audit trails.

**Architecture:** Go backend generates Excel files using excelize library and PDF reports using gofpdf. Frontend adds export controls to TableView with format selection.

**Tech Stack:** excelize (Excel generation), gofpdf (PDF generation), Vue 3 frontend controls

---

## Task 1: Excel Export Backend

**Files:**
- Create: `internal/export/excel.go`
- Create: `internal/export/excel_test.go`
- Modify: `go.mod` (add excelize dependency)

**Step 1: Add excelize dependency**

```bash
go get github.com/xuri/excelize/v2
```

**Step 2: Create export package with Excel generator**

Create `internal/export/excel.go`:
```go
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
	var total, pending, confirmed, overridden int
	for _, section := range result.Sections {
		for _, item := range section.Items {
			total++
			switch item.UserStatus {
			case agreement.StatusPending:
				pending++
			case agreement.StatusConfirmed:
				confirmed++
			case agreement.StatusOverridden:
				overridden++
			}
		}
	}

	f.SetCellValue(summarySheet, "A6", "Total Items:")
	f.SetCellValue(summarySheet, "B6", total)
	f.SetCellValue(summarySheet, "A7", "Pending:")
	f.SetCellValue(summarySheet, "B7", pending)
	f.SetCellValue(summarySheet, "A8", "Confirmed:")
	f.SetCellValue(summarySheet, "B8", confirmed)
	f.SetCellValue(summarySheet, "A9", "Overridden:")
	f.SetCellValue(summarySheet, "B9", overridden)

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
		Fill:      excelize.Fill{Type: "pattern", Color: []string{"#E0E0E0"}, Pattern: 1},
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
			f.SetCellValue(detailsSheet, fmt.Sprintf("D%d", row), item.LLMConfidence)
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
```

**Step 3: Create test file**

Create `internal/export/excel_test.go`:
```go
package export

import (
	"testing"

	"github.com/jonmunkholm/contractsummary/internal/agreement"
)

func TestExcelExport(t *testing.T) {
	exporter := NewExcelExporter()

	result := &agreement.AnalysisResult{
		Sections: []agreement.SectionResult{
			{
				ID:    "section1",
				Title: "Test Section",
				Items: []agreement.ItemResult{
					{
						ID:            "item1",
						Prompt:        "Test question?",
						LLMAnswer:     "Test answer",
						LLMConfidence: "high",
						UserStatus:    agreement.StatusConfirmed,
						UserNotes:     "Verified",
					},
				},
			},
		},
	}

	docs := []agreement.Document{
		{ID: "doc1", Filename: "test.pdf"},
	}

	data, err := exporter.Export(result, docs)
	if err != nil {
		t.Fatalf("Export failed: %v", err)
	}

	if len(data) == 0 {
		t.Error("Expected non-empty Excel data")
	}

	// Check for Excel magic bytes (PK for zip format)
	if data[0] != 0x50 || data[1] != 0x4B {
		t.Error("Output does not appear to be a valid Excel file")
	}
}

func TestExcelExportEmptyResult(t *testing.T) {
	exporter := NewExcelExporter()

	result := &agreement.AnalysisResult{
		Sections: []agreement.SectionResult{},
	}

	data, err := exporter.Export(result, nil)
	if err != nil {
		t.Fatalf("Export failed: %v", err)
	}

	if len(data) == 0 {
		t.Error("Expected non-empty Excel data even for empty results")
	}
}
```

**Step 4: Run tests**

```bash
go test ./internal/export/... -v
```

**Step 5: Commit**

```bash
git add internal/export/ go.mod go.sum
git commit -m "feat(export): add Excel export functionality

- Create export package with ExcelExporter
- Generate Summary and Details sheets
- Include statistics and all review data
- Add unit tests

Task 1 of Phase 4: Excel Export Backend"
```

---

## Task 2: PDF Report Backend

**Files:**
- Create: `internal/export/pdf.go`
- Create: `internal/export/pdf_test.go`
- Modify: `go.mod` (add gofpdf dependency)

**Step 1: Add gofpdf dependency**

```bash
go get github.com/jung-kurt/gofpdf
```

**Step 2: Create PDF generator**

Create `internal/export/pdf.go`:
```go
package export

import (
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
	pdf.SetFont("Arial", "B", 14)
	pdf.Cell(0, 10, "Documents Analyzed")
	pdf.Ln(12)

	pdf.SetFont("Arial", "", 11)
	for _, doc := range docs {
		pdf.Cell(0, 6, fmt.Sprintf("- %s (%d pages)", doc.Filename, doc.PageCount))
		pdf.Ln(7)
	}
	pdf.Ln(5)

	// Statistics
	var total, pending, confirmed, overridden int
	for _, section := range result.Sections {
		for _, item := range section.Items {
			total++
			switch item.UserStatus {
			case agreement.StatusPending:
				pending++
			case agreement.StatusConfirmed:
				confirmed++
			case agreement.StatusOverridden:
				overridden++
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
	pdf.Cell(0, 6, fmt.Sprintf("Overridden: %d", overridden))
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
			// Question
			pdf.SetFont("Arial", "B", 11)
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
```

Note: Add `"bytes"` to imports.

**Step 3: Create test file**

Create `internal/export/pdf_test.go`:
```go
package export

import (
	"testing"

	"github.com/jonmunkholm/contractsummary/internal/agreement"
)

func TestPDFExport(t *testing.T) {
	exporter := NewPDFExporter()

	result := &agreement.AnalysisResult{
		Sections: []agreement.SectionResult{
			{
				ID:    "section1",
				Title: "Test Section",
				Items: []agreement.ItemResult{
					{
						ID:            "item1",
						Prompt:        "Test question?",
						LLMAnswer:     "Test answer",
						LLMConfidence: "high",
						UserStatus:    agreement.StatusConfirmed,
						UserNotes:     "Verified by reviewer",
						Citation: &agreement.Citation{
							PageNumber: 5,
							Excerpt:    "relevant text",
						},
					},
				},
			},
		},
	}

	docs := []agreement.Document{
		{ID: "doc1", Filename: "contract.pdf", PageCount: 10},
	}

	data, err := exporter.Export(result, docs)
	if err != nil {
		t.Fatalf("Export failed: %v", err)
	}

	if len(data) == 0 {
		t.Error("Expected non-empty PDF data")
	}

	// Check for PDF magic bytes
	if string(data[0:4]) != "%PDF" {
		t.Error("Output does not appear to be a valid PDF file")
	}
}

func TestPDFExportWithOverride(t *testing.T) {
	exporter := NewPDFExporter()

	result := &agreement.AnalysisResult{
		Sections: []agreement.SectionResult{
			{
				ID:    "section1",
				Title: "Test Section",
				Items: []agreement.ItemResult{
					{
						ID:            "item1",
						Prompt:        "Is this correct?",
						LLMAnswer:     "Yes",
						LLMConfidence: "medium",
						UserStatus:    agreement.StatusOverridden,
						UserOverride:  "No, the correct answer is different",
						UserNotes:     "See attachment for details",
					},
				},
			},
		},
	}

	data, err := exporter.Export(result, nil)
	if err != nil {
		t.Fatalf("Export failed: %v", err)
	}

	if len(data) == 0 {
		t.Error("Expected non-empty PDF data")
	}
}
```

**Step 4: Run tests**

```bash
go test ./internal/export/... -v
```

**Step 5: Commit**

```bash
git add internal/export/pdf.go internal/export/pdf_test.go go.mod go.sum
git commit -m "feat(export): add PDF report generation

- Create PDFExporter with formatted report
- Include title page, document list, statistics
- Section-by-section findings with status and notes
- Add unit tests

Task 2 of Phase 4: PDF Report Backend"
```

---

## Task 3: Export API Endpoints

**Files:**
- Modify: `internal/server/handlers.go`
- Modify: `internal/server/server.go`
- Modify: `internal/server/integration_test.go`

**Step 1: Add export handlers**

Add to `internal/server/handlers.go`:
```go
import (
	"github.com/jonmunkholm/contractsummary/internal/export"
)

func (s *Server) handleExportExcel(w http.ResponseWriter, r *http.Request) {
	s.mu.RLock()
	analysis := s.analysis
	docs := s.documents
	s.mu.RUnlock()

	if analysis == nil {
		http.Error(w, "No analysis to export", http.StatusBadRequest)
		return
	}

	exporter := export.NewExcelExporter()
	data, err := exporter.Export(analysis, docs)
	if err != nil {
		http.Error(w, fmt.Sprintf("Export failed: %v", err), http.StatusInternalServerError)
		return
	}

	filename := fmt.Sprintf("contract-analysis-%s.xlsx", time.Now().Format("2006-01-02"))
	w.Header().Set("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=\"%s\"", filename))
	w.Header().Set("Content-Length", fmt.Sprintf("%d", len(data)))
	w.Write(data)
}

func (s *Server) handleExportPDF(w http.ResponseWriter, r *http.Request) {
	s.mu.RLock()
	analysis := s.analysis
	docs := s.documents
	s.mu.RUnlock()

	if analysis == nil {
		http.Error(w, "No analysis to export", http.StatusBadRequest)
		return
	}

	exporter := export.NewPDFExporter()
	data, err := exporter.Export(analysis, docs)
	if err != nil {
		http.Error(w, fmt.Sprintf("Export failed: %v", err), http.StatusInternalServerError)
		return
	}

	filename := fmt.Sprintf("contract-analysis-%s.pdf", time.Now().Format("2006-01-02"))
	w.Header().Set("Content-Type", "application/pdf")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=\"%s\"", filename))
	w.Header().Set("Content-Length", fmt.Sprintf("%d", len(data)))
	w.Write(data)
}
```

**Step 2: Add routes**

Update `internal/server/server.go`:
```go
r.Get("/export/excel", s.handleExportExcel)
r.Get("/export/pdf", s.handleExportPDF)
```

**Step 3: Add tests**

Add to `internal/server/integration_test.go`:
```go
func TestExportExcelEndpoint_NoAnalysis(t *testing.T) {
	srv := New(":8080", nil)

	req := httptest.NewRequest("GET", "/api/export/excel", nil)
	w := httptest.NewRecorder()

	srv.router.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected status 400, got %d", w.Code)
	}
}

func TestExportExcelEndpoint_Success(t *testing.T) {
	srv := New(":8080", nil)

	// Set up mock analysis
	mockClient := &mockLLMClient{
		response: &llm.AnalysisResponse{
			Answer:     "Yes",
			Confidence: "high",
		},
	}
	srv.SetOrchestrator(analysis.New(mockClient))
	srv.SetTemplate(createTestTemplate())

	srv.AddDocument(agreement.Document{
		ID:            "doc-1",
		Filename:      "test.pdf",
		ExtractedText: "Test content",
	})

	// Run analysis
	req := httptest.NewRequest("POST", "/api/analyze", nil)
	w := httptest.NewRecorder()
	srv.router.ServeHTTP(w, req)

	// Export Excel
	req = httptest.NewRequest("GET", "/api/export/excel", nil)
	w = httptest.NewRecorder()
	srv.router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", w.Code)
	}

	contentType := w.Header().Get("Content-Type")
	if contentType != "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet" {
		t.Errorf("unexpected content type: %s", contentType)
	}
}

func TestExportPDFEndpoint_Success(t *testing.T) {
	srv := New(":8080", nil)

	// Set up mock analysis
	mockClient := &mockLLMClient{
		response: &llm.AnalysisResponse{
			Answer:     "Yes",
			Confidence: "high",
		},
	}
	srv.SetOrchestrator(analysis.New(mockClient))
	srv.SetTemplate(createTestTemplate())

	srv.AddDocument(agreement.Document{
		ID:            "doc-1",
		Filename:      "test.pdf",
		ExtractedText: "Test content",
	})

	// Run analysis
	req := httptest.NewRequest("POST", "/api/analyze", nil)
	w := httptest.NewRecorder()
	srv.router.ServeHTTP(w, req)

	// Export PDF
	req = httptest.NewRequest("GET", "/api/export/pdf", nil)
	w = httptest.NewRecorder()
	srv.router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", w.Code)
	}

	contentType := w.Header().Get("Content-Type")
	if contentType != "application/pdf" {
		t.Errorf("unexpected content type: %s", contentType)
	}
}
```

**Step 4: Run tests**

```bash
go test ./internal/server/... -v
```

**Step 5: Commit**

```bash
git add internal/server/
git commit -m "feat(server): add export API endpoints

- GET /api/export/excel - Download Excel file
- GET /api/export/pdf - Download PDF report
- Add integration tests

Task 3 of Phase 4: Export API Endpoints"
```

---

## Task 4: Frontend Export Controls

**Files:**
- Modify: `frontend/src/components/TableView.vue`
- Modify: `frontend/src/App.vue`

**Step 1: Add export buttons to TableView**

Update `frontend/src/components/TableView.vue` template to add export section:
```vue
<div class="table-controls">
  <!-- existing filters -->

  <div class="export-group">
    <button class="export-btn" @click="$emit('export', 'excel')">
      📊 Export Excel
    </button>
    <button class="export-btn" @click="$emit('export', 'pdf')">
      📄 Export PDF
    </button>
  </div>
</div>
```

Add emit:
```javascript
defineEmits(['select-item', 'export'])
```

Add styles:
```css
.export-group {
  display: flex;
  gap: 10px;
  margin-left: auto;
}

.export-btn {
  padding: 8px 16px;
  background: #28a745;
  color: white;
  border: none;
  border-radius: 4px;
  cursor: pointer;
  font-size: 14px;
  display: flex;
  align-items: center;
  gap: 5px;
}

.export-btn:hover {
  background: #218838;
}
```

**Step 2: Add export handler to App.vue**

Update TableView usage in App.vue:
```vue
<TableView
  :analysis="analysis"
  @select-item="selectItem"
  @export="handleExport"
/>
```

Add export function:
```javascript
async function handleExport(format) {
  try {
    const endpoint = format === 'excel' ? '/api/export/excel' : '/api/export/pdf'
    const response = await fetch(endpoint)

    if (!response.ok) {
      throw new Error('Export failed')
    }

    const blob = await response.blob()
    const url = window.URL.createObjectURL(blob)
    const a = document.createElement('a')
    a.href = url
    a.download = `contract-analysis.${format === 'excel' ? 'xlsx' : 'pdf'}`
    document.body.appendChild(a)
    a.click()
    window.URL.revokeObjectURL(url)
    document.body.removeChild(a)
  } catch (e) {
    error.value = 'Export failed: ' + e.message
  }
}
```

**Step 3: Build and verify**

```bash
cd frontend && npm run build && cd ..
go build ./cmd/contractsummary
```

**Step 4: Commit**

```bash
git add frontend/
git commit -m "feat(frontend): add export controls to TableView

- Add Excel and PDF export buttons
- Trigger file download on click
- Style export buttons

Task 4 of Phase 4: Frontend Export Controls"
```

---

## Task 5: End-to-End Export Test

**Files:**
- Manual testing

**Step 1: Rebuild the application**

```bash
./build.sh
```

**Step 2: Test the complete flow**

1. Upload a sample contract PDF
2. Click "Analyze Contracts"
3. Review some items (confirm, override, add notes)
4. Click "Export Excel" - verify download
5. Open Excel file - verify Summary and Details sheets
6. Click "Export PDF" - verify download
7. Open PDF - verify formatted report with all data

**Step 3: Final commit**

```bash
git add .
git commit -m "feat: complete Phase 4 - Export functionality

- Excel export with Summary and Details sheets
- PDF report with formatted findings
- Export API endpoints
- Frontend export controls

Phase 4 complete"
```

---

## Phase 4 Summary

After completing all tasks, the application will:

1. ✅ Accept PDF uploads (Phase 1)
2. ✅ Extract text from PDFs (Phase 1)
3. ✅ Analyze contracts via LLM (Phase 2)
4. ✅ Display results in sortable/filterable table (Phase 3)
5. ✅ Review items with PDF viewer (Phase 3)
6. ✅ Confirm/override with notes (Phase 3)
7. 🆕 Export to Excel with summary and details
8. 🆕 Export to formatted PDF report

**Next:** Phase 5 - Polish & Testing (error handling, cross-platform builds, documentation)
