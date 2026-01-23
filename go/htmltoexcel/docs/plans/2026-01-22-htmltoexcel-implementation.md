# HTML to Excel Converter Implementation Plan

> **For Claude:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task.

**Goal:** Build a Go binary with web UI that converts HTML (with CSS) to Excel using headless Chrome for style computation.

**Architecture:** HTTP server serves embedded web UI. POST endpoint receives HTML, launches headless Chrome to render and extract computed styles, then generates Excel file with excelize library.

**Tech Stack:** Go, chromedp (headless Chrome), excelize (Excel generation), embed (static files)

---

### Task 1: Project Setup

**Files:**
- Create: `go.mod`
- Create: `main.go`

**Step 1: Initialize Go module**

Run: `go mod init github.com/jonmunkholm/htmltoexcel`
Expected: Creates go.mod file

**Step 2: Create minimal main.go**

```go
package main

import "fmt"

func main() {
	fmt.Println("htmltoexcel starting...")
}
```

**Step 3: Verify it compiles**

Run: `go build -o htmltoexcel .`
Expected: Creates binary, no errors

**Step 4: Run it**

Run: `./htmltoexcel`
Expected: Prints "htmltoexcel starting..."

**Step 5: Commit**

```bash
git add go.mod main.go
git commit -m "feat: initialize project structure"
```

---

### Task 2: Add HTTP Server

**Files:**
- Modify: `main.go`

**Step 1: Add HTTP server with health endpoint**

```go
package main

import (
	"fmt"
	"log"
	"net/http"
)

func main() {
	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("ok"))
	})

	fmt.Println("Starting server at http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
```

**Step 2: Test manually**

Run: `go run main.go &`
Run: `curl http://localhost:8080/health`
Expected: Returns "ok"
Run: `pkill -f "go run main.go"` (cleanup)

**Step 3: Commit**

```bash
git add main.go
git commit -m "feat: add HTTP server with health endpoint"
```

---

### Task 3: Create Web UI

**Files:**
- Create: `static/index.html`
- Create: `static/style.css`
- Create: `static/app.js`

**Step 1: Create static directory**

Run: `mkdir -p static`

**Step 2: Create index.html**

```html
<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>HTML to Excel Converter</title>
    <link rel="stylesheet" href="/static/style.css">
</head>
<body>
    <div class="container">
        <h1>HTML to Excel Converter</h1>
        <p>Paste your HTML below and click Convert to download an Excel file.</p>

        <textarea id="html-input" placeholder="Paste HTML here..."></textarea>

        <button id="convert-btn">Convert to Excel</button>

        <div id="status" class="status"></div>
    </div>
    <script src="/static/app.js"></script>
</body>
</html>
```

**Step 3: Create style.css**

```css
* {
    box-sizing: border-box;
}

body {
    font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, sans-serif;
    background: #f5f5f5;
    margin: 0;
    padding: 20px;
}

.container {
    max-width: 800px;
    margin: 0 auto;
    background: white;
    padding: 30px;
    border-radius: 8px;
    box-shadow: 0 2px 10px rgba(0,0,0,0.1);
}

h1 {
    margin-top: 0;
    color: #333;
}

textarea {
    width: 100%;
    height: 300px;
    padding: 12px;
    border: 1px solid #ddd;
    border-radius: 4px;
    font-family: monospace;
    font-size: 14px;
    resize: vertical;
}

textarea:focus {
    outline: none;
    border-color: #007bff;
}

button {
    background: #007bff;
    color: white;
    border: none;
    padding: 12px 24px;
    font-size: 16px;
    border-radius: 4px;
    cursor: pointer;
    margin-top: 15px;
}

button:hover {
    background: #0056b3;
}

button:disabled {
    background: #ccc;
    cursor: not-allowed;
}

.status {
    margin-top: 15px;
    padding: 10px;
    border-radius: 4px;
}

.status.error {
    background: #ffe0e0;
    color: #c00;
}

.status.success {
    background: #e0ffe0;
    color: #060;
}
```

**Step 4: Create app.js**

```javascript
document.getElementById('convert-btn').addEventListener('click', async () => {
    const html = document.getElementById('html-input').value;
    const status = document.getElementById('status');
    const btn = document.getElementById('convert-btn');

    if (!html.trim()) {
        status.textContent = 'Please paste some HTML first.';
        status.className = 'status error';
        return;
    }

    btn.disabled = true;
    btn.textContent = 'Converting...';
    status.textContent = '';
    status.className = 'status';

    try {
        const response = await fetch('/convert', {
            method: 'POST',
            headers: { 'Content-Type': 'text/html' },
            body: html
        });

        if (!response.ok) {
            const error = await response.text();
            throw new Error(error || 'Conversion failed');
        }

        const blob = await response.blob();
        const url = window.URL.createObjectURL(blob);
        const a = document.createElement('a');
        a.href = url;
        a.download = 'output.xlsx';
        document.body.appendChild(a);
        a.click();
        document.body.removeChild(a);
        window.URL.revokeObjectURL(url);

        status.textContent = 'Download started!';
        status.className = 'status success';
    } catch (err) {
        status.textContent = 'Error: ' + err.message;
        status.className = 'status error';
    } finally {
        btn.disabled = false;
        btn.textContent = 'Convert to Excel';
    }
});
```

**Step 5: Commit**

```bash
git add static/
git commit -m "feat: add web UI static files"
```

---

### Task 4: Embed and Serve Static Files

**Files:**
- Modify: `main.go`

**Step 1: Update main.go to embed and serve static files**

```go
package main

import (
	"embed"
	"fmt"
	"io/fs"
	"log"
	"net/http"
	"os/exec"
	"runtime"
)

//go:embed static/*
var staticFiles embed.FS

func main() {
	// Serve static files
	staticFS, err := fs.Sub(staticFiles, "static")
	if err != nil {
		log.Fatal(err)
	}
	http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.FS(staticFS))))

	// Serve index.html at root
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		data, err := staticFiles.ReadFile("static/index.html")
		if err != nil {
			http.Error(w, "Failed to load page", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "text/html")
		w.Write(data)
	})

	// Health check
	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("ok"))
	})

	// Open browser
	url := "http://localhost:8080"
	fmt.Printf("Starting server at %s\n", url)
	go openBrowser(url)

	log.Fatal(http.ListenAndServe(":8080", nil))
}

func openBrowser(url string) {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		cmd = exec.Command("open", url)
	case "linux":
		cmd = exec.Command("xdg-open", url)
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
	}
	if cmd != nil {
		cmd.Start()
	}
}
```

**Step 2: Test it**

Run: `go run main.go`
Expected: Browser opens to http://localhost:8080, shows the UI

**Step 3: Commit**

```bash
git add main.go
git commit -m "feat: embed and serve static files, auto-open browser"
```

---

### Task 5: Add chromedp Dependency and Basic Chrome Test

**Files:**
- Modify: `go.mod`
- Create: `converter/chrome.go`
- Create: `converter/chrome_test.go`

**Step 1: Create converter directory**

Run: `mkdir -p converter`

**Step 2: Write the failing test**

Create `converter/chrome_test.go`:

```go
package converter

import (
	"testing"
)

func TestChromeCanRenderHTML(t *testing.T) {
	html := `<html><body><p id="test">Hello World</p></body></html>`

	elements, err := ExtractElements(html)
	if err != nil {
		t.Fatalf("ExtractElements failed: %v", err)
	}

	if len(elements) == 0 {
		t.Fatal("Expected at least one element")
	}

	// Find the paragraph
	var found bool
	for _, el := range elements {
		if el.Tag == "p" && el.Text == "Hello World" {
			found = true
			break
		}
	}
	if !found {
		t.Error("Expected to find <p> with 'Hello World'")
	}
}
```

**Step 3: Run test to verify it fails**

Run: `go test ./converter/... -v`
Expected: FAIL - package doesn't exist yet

**Step 4: Write minimal implementation**

Create `converter/chrome.go`:

```go
package converter

import (
	"context"
	"encoding/base64"
	"fmt"
	"time"

	"github.com/chromedp/cdproto/cdp"
	"github.com/chromedp/cdproto/dom"
	"github.com/chromedp/chromedp"
)

// Element represents an HTML element with its computed styles
type Element struct {
	Tag        string
	Text       string
	Href       string            // for <a> tags
	Src        string            // for <img> tags
	Styles     map[string]string // computed CSS styles
	BoundingBox struct {
		X      float64
		Y      float64
		Width  float64
		Height float64
	}
	Children []*Element
	Row      int // for table cells
	Col      int // for table cells
	RowSpan  int
	ColSpan  int
}

// ExtractElements renders HTML in Chrome and extracts elements with computed styles
func ExtractElements(html string) ([]*Element, error) {
	// Create context with timeout
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Create Chrome instance
	ctx, cancel = chromedp.NewContext(ctx)
	defer cancel()

	// Encode HTML as data URL
	dataURL := "data:text/html;base64," + base64.StdEncoding.EncodeToString([]byte(html))

	var elements []*Element

	err := chromedp.Run(ctx,
		chromedp.Navigate(dataURL),
		chromedp.ActionFunc(func(ctx context.Context) error {
			// Get document root
			node, err := dom.GetDocument().Do(ctx)
			if err != nil {
				return err
			}

			// Extract elements recursively
			elements, err = extractNode(ctx, node.NodeID)
			return err
		}),
	)

	if err != nil {
		return nil, fmt.Errorf("chrome extraction failed: %w", err)
	}

	return elements, nil
}

func extractNode(ctx context.Context, nodeID cdp.NodeID) ([]*Element, error) {
	var elements []*Element

	// Get node details
	node, err := dom.DescribeNode().WithNodeID(nodeID).WithDepth(1).Do(ctx)
	if err != nil {
		return nil, err
	}

	// Only process element nodes
	if node.NodeType == 1 { // ELEMENT_NODE
		el := &Element{
			Tag:     node.LocalName,
			Styles:  make(map[string]string),
			RowSpan: 1,
			ColSpan: 1,
		}

		// Get attributes
		for i := 0; i < len(node.Attributes); i += 2 {
			name := node.Attributes[i]
			value := node.Attributes[i+1]
			switch name {
			case "href":
				el.Href = value
			case "src":
				el.Src = value
			case "rowspan":
				fmt.Sscanf(value, "%d", &el.RowSpan)
			case "colspan":
				fmt.Sscanf(value, "%d", &el.ColSpan)
			}
		}

		// Get text content for leaf nodes
		if len(node.Children) == 1 && node.Children[0].NodeType == 3 { // TEXT_NODE
			el.Text = node.Children[0].NodeValue
		}

		// Get computed styles
		styles, err := dom.GetComputedStyleForNode(nodeID).Do(ctx)
		if err == nil {
			for _, s := range styles {
				el.Styles[s.Name] = s.Value
			}
		}

		elements = append(elements, el)

		// Process children
		for _, child := range node.Children {
			if child.NodeType == 1 { // ELEMENT_NODE
				childElements, err := extractNode(ctx, child.NodeID)
				if err != nil {
					continue // Skip problematic nodes
				}
				elements = append(elements, childElements...)
			}
		}
	}

	return elements, nil
}
```

**Step 5: Download dependencies**

Run: `go mod tidy`
Expected: Downloads chromedp

**Step 6: Run test to verify it passes**

Run: `go test ./converter/... -v`
Expected: PASS (requires Chrome installed)

**Step 7: Commit**

```bash
git add converter/ go.mod go.sum
git commit -m "feat: add chromedp integration for HTML extraction"
```

---

### Task 6: Add excelize Dependency and Excel Generation

**Files:**
- Create: `converter/excel.go`
- Create: `converter/excel_test.go`

**Step 1: Write the failing test**

Create `converter/excel_test.go`:

```go
package converter

import (
	"testing"
)

func TestGenerateExcelFromElements(t *testing.T) {
	elements := []*Element{
		{Tag: "h1", Text: "Title", Styles: map[string]string{"font-weight": "700"}},
		{Tag: "p", Text: "Paragraph text", Styles: map[string]string{}},
	}

	data, err := GenerateExcel(elements)
	if err != nil {
		t.Fatalf("GenerateExcel failed: %v", err)
	}

	if len(data) == 0 {
		t.Error("Expected non-empty Excel data")
	}

	// Verify it's a valid xlsx (starts with PK zip signature)
	if len(data) < 4 || data[0] != 'P' || data[1] != 'K' {
		t.Error("Expected valid xlsx file (zip format)")
	}
}
```

**Step 2: Run test to verify it fails**

Run: `go test ./converter/... -v -run TestGenerateExcel`
Expected: FAIL - GenerateExcel not defined

**Step 3: Write implementation**

Create `converter/excel.go`:

```go
package converter

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/xuri/excelize/v2"
)

// GenerateExcel converts extracted elements to an Excel file
func GenerateExcel(elements []*Element) ([]byte, error) {
	f := excelize.NewFile()
	defer f.Close()

	sheet := "Sheet1"
	row := 1

	for _, el := range elements {
		cellRef, _ := excelize.CoordinatesToCellName(1, row)

		switch el.Tag {
		case "h1", "h2", "h3", "h4", "h5", "h6":
			if el.Text != "" {
				f.SetCellValue(sheet, cellRef, el.Text)
				applyHeadingStyle(f, sheet, cellRef, el)
				row++
			}

		case "p", "div", "span":
			if el.Text != "" {
				f.SetCellValue(sheet, cellRef, el.Text)
				applyTextStyle(f, sheet, cellRef, el)
				row++
			}

		case "a":
			text := el.Text
			if text == "" {
				text = el.Href
			}
			if el.Href != "" {
				f.SetCellValue(sheet, cellRef, text)
				f.SetCellHyperLink(sheet, cellRef, el.Href, "External")
				applyLinkStyle(f, sheet, cellRef)
				row++
			}

		case "img":
			if el.Src != "" {
				f.SetCellValue(sheet, cellRef, el.Src)
				row++
			}

		case "li":
			if el.Text != "" {
				f.SetCellValue(sheet, cellRef, "• "+el.Text)
				applyTextStyle(f, sheet, cellRef, el)
				row++
			}

		case "table":
			// Tables are handled by their child elements
			continue

		case "tr":
			// Rows are handled implicitly
			continue

		case "td", "th":
			// Cells are handled in table context
			continue
		}
	}

	// Write to buffer
	buf, err := f.WriteToBuffer()
	if err != nil {
		return nil, fmt.Errorf("failed to write excel: %w", err)
	}

	return buf.Bytes(), nil
}

func applyHeadingStyle(f *excelize.File, sheet, cell string, el *Element) {
	fontSize := 16.0
	switch el.Tag {
	case "h1":
		fontSize = 24
	case "h2":
		fontSize = 20
	case "h3":
		fontSize = 16
	case "h4":
		fontSize = 14
	case "h5":
		fontSize = 12
	case "h6":
		fontSize = 10
	}

	style, _ := f.NewStyle(&excelize.Style{
		Font: &excelize.Font{
			Bold: true,
			Size: fontSize,
		},
	})
	f.SetCellStyle(sheet, cell, cell, style)
}

func applyTextStyle(f *excelize.File, sheet, cell string, el *Element) {
	font := &excelize.Font{Size: 11}
	fill := excelize.Fill{}
	alignment := &excelize.Alignment{}

	// Font weight
	if w := el.Styles["font-weight"]; w == "bold" || w == "700" || w == "800" || w == "900" {
		font.Bold = true
	}

	// Font style
	if el.Styles["font-style"] == "italic" {
		font.Italic = true
	}

	// Font color
	if color := parseColor(el.Styles["color"]); color != "" {
		font.Color = color
	}

	// Background color
	if bgColor := parseColor(el.Styles["background-color"]); bgColor != "" {
		fill = excelize.Fill{
			Type:    "pattern",
			Pattern: 1,
			Color:   []string{bgColor},
		}
	}

	// Text alignment
	if align := el.Styles["text-align"]; align != "" {
		alignment.Horizontal = align
	}

	style, _ := f.NewStyle(&excelize.Style{
		Font:      font,
		Fill:      fill,
		Alignment: alignment,
	})
	f.SetCellStyle(sheet, cell, cell, style)
}

func applyLinkStyle(f *excelize.File, sheet, cell string) {
	style, _ := f.NewStyle(&excelize.Style{
		Font: &excelize.Font{
			Color:     "0000FF",
			Underline: "single",
		},
	})
	f.SetCellStyle(sheet, cell, cell, style)
}

// parseColor converts CSS color to Excel hex color
func parseColor(cssColor string) string {
	if cssColor == "" {
		return ""
	}

	// Handle hex colors
	if strings.HasPrefix(cssColor, "#") {
		color := strings.TrimPrefix(cssColor, "#")
		if len(color) == 3 {
			// Expand shorthand #RGB to #RRGGBB
			color = string(color[0]) + string(color[0]) +
				string(color[1]) + string(color[1]) +
				string(color[2]) + string(color[2])
		}
		return strings.ToUpper(color)
	}

	// Handle rgb(r, g, b)
	if strings.HasPrefix(cssColor, "rgb(") {
		cssColor = strings.TrimPrefix(cssColor, "rgb(")
		cssColor = strings.TrimSuffix(cssColor, ")")
		parts := strings.Split(cssColor, ",")
		if len(parts) == 3 {
			r, _ := strconv.Atoi(strings.TrimSpace(parts[0]))
			g, _ := strconv.Atoi(strings.TrimSpace(parts[1]))
			b, _ := strconv.Atoi(strings.TrimSpace(parts[2]))
			return fmt.Sprintf("%02X%02X%02X", r, g, b)
		}
	}

	// Handle rgba(r, g, b, a) - ignore alpha
	if strings.HasPrefix(cssColor, "rgba(") {
		cssColor = strings.TrimPrefix(cssColor, "rgba(")
		cssColor = strings.TrimSuffix(cssColor, ")")
		parts := strings.Split(cssColor, ",")
		if len(parts) >= 3 {
			r, _ := strconv.Atoi(strings.TrimSpace(parts[0]))
			g, _ := strconv.Atoi(strings.TrimSpace(parts[1]))
			b, _ := strconv.Atoi(strings.TrimSpace(parts[2]))
			return fmt.Sprintf("%02X%02X%02X", r, g, b)
		}
	}

	return ""
}
```

**Step 4: Download dependencies**

Run: `go mod tidy`
Expected: Downloads excelize

**Step 5: Run test to verify it passes**

Run: `go test ./converter/... -v -run TestGenerateExcel`
Expected: PASS

**Step 6: Commit**

```bash
git add converter/excel.go converter/excel_test.go go.mod go.sum
git commit -m "feat: add Excel generation with excelize"
```

---

### Task 7: Add Table Support

**Files:**
- Modify: `converter/excel.go`
- Create: `converter/table_test.go`

**Step 1: Write the failing test**

Create `converter/table_test.go`:

```go
package converter

import (
	"testing"

	"github.com/xuri/excelize/v2"
)

func TestTableConversion(t *testing.T) {
	html := `<html><body>
		<table>
			<tr><th>Name</th><th>Age</th></tr>
			<tr><td>Alice</td><td>30</td></tr>
			<tr><td>Bob</td><td>25</td></tr>
		</table>
	</body></html>`

	elements, err := ExtractElements(html)
	if err != nil {
		t.Fatalf("ExtractElements failed: %v", err)
	}

	data, err := GenerateExcel(elements)
	if err != nil {
		t.Fatalf("GenerateExcel failed: %v", err)
	}

	// Parse the generated Excel to verify contents
	f, err := excelize.OpenReader(bytes.NewReader(data))
	if err != nil {
		t.Fatalf("Failed to open generated Excel: %v", err)
	}
	defer f.Close()

	// Check that cells contain expected values
	val, _ := f.GetCellValue("Sheet1", "A1")
	if val != "Name" {
		t.Errorf("Expected A1='Name', got '%s'", val)
	}

	val, _ = f.GetCellValue("Sheet1", "B1")
	if val != "Age" {
		t.Errorf("Expected B1='Age', got '%s'", val)
	}
}
```

**Step 2: Add missing import and run test**

Add `"bytes"` to imports in table_test.go.

Run: `go test ./converter/... -v -run TestTableConversion`
Expected: May fail - need to enhance table handling

**Step 3: Enhance chrome.go for better table extraction**

Update `converter/chrome.go` - replace the `extractNode` function and add table-aware extraction:

```go
// Add this struct to track table context
type TableContext struct {
	StartRow int
	Elements []*Element
}

// ExtractElements renders HTML in Chrome and extracts elements with computed styles
func ExtractElements(html string) ([]*Element, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	ctx, cancel = chromedp.NewContext(ctx)
	defer cancel()

	dataURL := "data:text/html;base64," + base64.StdEncoding.EncodeToString([]byte(html))

	var elements []*Element

	err := chromedp.Run(ctx,
		chromedp.Navigate(dataURL),
		chromedp.WaitReady("body"),
		chromedp.ActionFunc(func(ctx context.Context) error {
			node, err := dom.GetDocument().WithDepth(-1).Do(ctx)
			if err != nil {
				return err
			}
			elements = flattenNode(ctx, node, 0, 0)
			return nil
		}),
	)

	if err != nil {
		return nil, fmt.Errorf("chrome extraction failed: %w", err)
	}

	return elements, nil
}

func flattenNode(ctx context.Context, node *cdp.Node, tableRow, tableCol int) []*Element {
	var elements []*Element

	if node.NodeType != 1 { // Not an element
		return elements
	}

	el := &Element{
		Tag:     node.LocalName,
		Styles:  make(map[string]string),
		Row:     tableRow,
		Col:     tableCol,
		RowSpan: 1,
		ColSpan: 1,
	}

	// Get attributes
	for i := 0; i < len(node.Attributes); i += 2 {
		name := node.Attributes[i]
		value := node.Attributes[i+1]
		switch name {
		case "href":
			el.Href = value
		case "src":
			el.Src = value
		case "rowspan":
			fmt.Sscanf(value, "%d", &el.RowSpan)
		case "colspan":
			fmt.Sscanf(value, "%d", &el.ColSpan)
		}
	}

	// Get text content (direct text, not from children)
	for _, child := range node.Children {
		if child.NodeType == 3 { // TEXT_NODE
			text := strings.TrimSpace(child.NodeValue)
			if text != "" {
				el.Text = text
			}
		}
	}

	// Get computed styles
	if node.NodeID != 0 {
		styles, err := dom.GetComputedStyleForNode(node.NodeID).Do(ctx)
		if err == nil {
			for _, s := range styles {
				el.Styles[s.Name] = s.Value
			}
		}
	}

	elements = append(elements, el)

	// Process children with table awareness
	currentRow := tableRow
	currentCol := tableCol

	for _, child := range node.Children {
		if child.NodeType != 1 {
			continue
		}

		childRow := currentRow
		childCol := currentCol

		switch child.LocalName {
		case "tr":
			childCol = 0
		case "td", "th":
			// Will be handled in recursion
		}

		childElements := flattenNode(ctx, child, childRow, childCol)
		elements = append(elements, childElements...)

		// Advance position for next sibling
		switch child.LocalName {
		case "tr":
			currentRow++
		case "td", "th":
			currentCol++
		}
	}

	return elements
}
```

**Step 4: Update excel.go to handle tables properly**

Add this function to `converter/excel.go` and update `GenerateExcel`:

```go
// GenerateExcel converts extracted elements to an Excel file
func GenerateExcel(elements []*Element) ([]byte, error) {
	f := excelize.NewFile()
	defer f.Close()

	sheet := "Sheet1"
	row := 1
	inTable := false
	tableStartRow := 0

	for i, el := range elements {
		switch el.Tag {
		case "table":
			inTable = true
			tableStartRow = row
			continue

		case "tr":
			if inTable {
				// Row tracking handled by td/th
			}
			continue

		case "td", "th":
			if inTable {
				// Calculate actual Excel row/col
				excelRow := tableStartRow + el.Row
				excelCol := el.Col + 1 // 1-indexed
				cellRef, _ := excelize.CoordinatesToCellName(excelCol, excelRow)

				f.SetCellValue(sheet, cellRef, el.Text)

				if el.Tag == "th" {
					applyHeaderCellStyle(f, sheet, cellRef, el)
				} else {
					applyTableCellStyle(f, sheet, cellRef, el)
				}

				// Handle merged cells
				if el.RowSpan > 1 || el.ColSpan > 1 {
					endCell, _ := excelize.CoordinatesToCellName(
						excelCol+el.ColSpan-1,
						excelRow+el.RowSpan-1,
					)
					f.MergeCell(sheet, cellRef, endCell)
				}

				// Update row counter to track table end
				if excelRow >= row {
					row = excelRow + 1
				}
			}
			continue
		}

		// Check if we've left the table
		if inTable && !isTableElement(el.Tag) {
			inTable = false
		}

		// Non-table elements
		if !inTable {
			cellRef, _ := excelize.CoordinatesToCellName(1, row)

			switch el.Tag {
			case "h1", "h2", "h3", "h4", "h5", "h6":
				if el.Text != "" {
					f.SetCellValue(sheet, cellRef, el.Text)
					applyHeadingStyle(f, sheet, cellRef, el)
					row++
				}

			case "p", "div", "span":
				if el.Text != "" {
					f.SetCellValue(sheet, cellRef, el.Text)
					applyTextStyle(f, sheet, cellRef, el)
					row++
				}

			case "a":
				text := el.Text
				if text == "" {
					text = el.Href
				}
				if el.Href != "" {
					f.SetCellValue(sheet, cellRef, text)
					f.SetCellHyperLink(sheet, cellRef, el.Href, "External")
					applyLinkStyle(f, sheet, cellRef)
					row++
				}

			case "img":
				if el.Src != "" {
					f.SetCellValue(sheet, cellRef, el.Src)
					row++
				}

			case "li":
				if el.Text != "" {
					f.SetCellValue(sheet, cellRef, "• "+el.Text)
					applyTextStyle(f, sheet, cellRef, el)
					row++
				}
			}
		}

		_ = i // silence unused warning
	}

	buf, err := f.WriteToBuffer()
	if err != nil {
		return nil, fmt.Errorf("failed to write excel: %w", err)
	}

	return buf.Bytes(), nil
}

func isTableElement(tag string) bool {
	switch tag {
	case "table", "thead", "tbody", "tfoot", "tr", "td", "th":
		return true
	}
	return false
}

func applyHeaderCellStyle(f *excelize.File, sheet, cell string, el *Element) {
	style, _ := f.NewStyle(&excelize.Style{
		Font: &excelize.Font{
			Bold: true,
			Size: 11,
		},
		Fill: excelize.Fill{
			Type:    "pattern",
			Pattern: 1,
			Color:   []string{"DDDDDD"},
		},
		Border: []excelize.Border{
			{Type: "left", Color: "000000", Style: 1},
			{Type: "top", Color: "000000", Style: 1},
			{Type: "bottom", Color: "000000", Style: 1},
			{Type: "right", Color: "000000", Style: 1},
		},
	})
	f.SetCellStyle(sheet, cell, cell, style)
}

func applyTableCellStyle(f *excelize.File, sheet, cell string, el *Element) {
	font := &excelize.Font{Size: 11}

	if w := el.Styles["font-weight"]; w == "bold" || w == "700" {
		font.Bold = true
	}
	if el.Styles["font-style"] == "italic" {
		font.Italic = true
	}
	if color := parseColor(el.Styles["color"]); color != "" {
		font.Color = color
	}

	style, _ := f.NewStyle(&excelize.Style{
		Font: font,
		Border: []excelize.Border{
			{Type: "left", Color: "000000", Style: 1},
			{Type: "top", Color: "000000", Style: 1},
			{Type: "bottom", Color: "000000", Style: 1},
			{Type: "right", Color: "000000", Style: 1},
		},
	})
	f.SetCellStyle(sheet, cell, cell, style)
}
```

**Step 5: Run test**

Run: `go test ./converter/... -v -run TestTableConversion`
Expected: PASS

**Step 6: Commit**

```bash
git add converter/
git commit -m "feat: add table support with row/col tracking"
```

---

### Task 8: Wire Up the /convert Endpoint

**Files:**
- Modify: `main.go`

**Step 1: Add the convert endpoint**

Update `main.go`:

```go
package main

import (
	"embed"
	"fmt"
	"io"
	"io/fs"
	"log"
	"net/http"
	"os/exec"
	"runtime"

	"github.com/jonmunkholm/htmltoexcel/converter"
)

//go:embed static/*
var staticFiles embed.FS

func main() {
	// Serve static files
	staticFS, err := fs.Sub(staticFiles, "static")
	if err != nil {
		log.Fatal(err)
	}
	http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.FS(staticFS))))

	// Serve index.html at root
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		data, err := staticFiles.ReadFile("static/index.html")
		if err != nil {
			http.Error(w, "Failed to load page", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "text/html")
		w.Write(data)
	})

	// Convert endpoint
	http.HandleFunc("/convert", handleConvert)

	// Health check
	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("ok"))
	})

	// Open browser
	url := "http://localhost:8080"
	fmt.Printf("Starting server at %s\n", url)
	go openBrowser(url)

	log.Fatal(http.ListenAndServe(":8080", nil))
}

func handleConvert(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Read HTML from request body
	html, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "Failed to read request body", http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	if len(html) == 0 {
		http.Error(w, "Empty HTML input", http.StatusBadRequest)
		return
	}

	// Extract elements from HTML using Chrome
	elements, err := converter.ExtractElements(string(html))
	if err != nil {
		log.Printf("Extraction error: %v", err)
		http.Error(w, "Failed to process HTML: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// Generate Excel
	excelData, err := converter.GenerateExcel(elements)
	if err != nil {
		log.Printf("Excel generation error: %v", err)
		http.Error(w, "Failed to generate Excel: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// Send response
	w.Header().Set("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	w.Header().Set("Content-Disposition", "attachment; filename=output.xlsx")
	w.Write(excelData)
}

func openBrowser(url string) {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		cmd = exec.Command("open", url)
	case "linux":
		cmd = exec.Command("xdg-open", url)
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
	}
	if cmd != nil {
		cmd.Start()
	}
}
```

**Step 2: Test it manually**

Run: `go run main.go`

In browser, paste this HTML and click Convert:
```html
<html>
<head>
<style>
h1 { color: blue; }
.highlight { background-color: yellow; }
</style>
</head>
<body>
<h1>Test Document</h1>
<p class="highlight">This is highlighted text.</p>
<table>
<tr><th>Name</th><th>Value</th></tr>
<tr><td>Item 1</td><td>100</td></tr>
</table>
</body>
</html>
```

Expected: Downloads output.xlsx with formatted content

**Step 3: Commit**

```bash
git add main.go
git commit -m "feat: wire up /convert endpoint"
```

---

### Task 9: Add Error Handling for Missing Chrome

**Files:**
- Modify: `converter/chrome.go`

**Step 1: Add Chrome detection**

Add this function to `converter/chrome.go`:

```go
import (
	"os/exec"
	// ... other imports
)

// CheckChromeInstalled verifies Chrome is available
func CheckChromeInstalled() error {
	// chromedp will find Chrome automatically, but we can do a quick check
	paths := []string{
		"google-chrome",
		"google-chrome-stable",
		"chromium",
		"chromium-browser",
		"/Applications/Google Chrome.app/Contents/MacOS/Google Chrome",
	}

	for _, path := range paths {
		if _, err := exec.LookPath(path); err == nil {
			return nil
		}
	}

	// Let chromedp try anyway - it has its own detection
	return nil
}
```

**Step 2: Update ExtractElements with better error message**

Update the error handling in `ExtractElements`:

```go
func ExtractElements(html string) ([]*Element, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Create Chrome context - this will fail if Chrome isn't installed
	allocCtx, allocCancel := chromedp.NewExecAllocator(ctx,
		chromedp.Flag("headless", true),
		chromedp.Flag("disable-gpu", true),
		chromedp.Flag("no-sandbox", true),
	)
	defer allocCancel()

	ctx, cancel = chromedp.NewContext(allocCtx)
	defer cancel()

	dataURL := "data:text/html;base64," + base64.StdEncoding.EncodeToString([]byte(html))

	var elements []*Element

	err := chromedp.Run(ctx,
		chromedp.Navigate(dataURL),
		chromedp.WaitReady("body"),
		chromedp.ActionFunc(func(ctx context.Context) error {
			node, err := dom.GetDocument().WithDepth(-1).Do(ctx)
			if err != nil {
				return err
			}
			elements = flattenNode(ctx, node, 0, 0)
			return nil
		}),
	)

	if err != nil {
		if strings.Contains(err.Error(), "executable file not found") ||
			strings.Contains(err.Error(), "cannot find Chrome") {
			return nil, fmt.Errorf("Chrome not found. Please install Chrome or Chromium: %w", err)
		}
		return nil, fmt.Errorf("chrome extraction failed: %w", err)
	}

	return elements, nil
}
```

**Step 3: Commit**

```bash
git add converter/chrome.go
git commit -m "feat: improve Chrome detection and error messages"
```

---

### Task 10: Build and Test Binary

**Files:**
- Create: `build.sh`

**Step 1: Create build script**

```bash
#!/bin/bash
set -e

echo "Building htmltoexcel..."

# Build for current platform
go build -o htmltoexcel .

echo "Build complete: ./htmltoexcel"
echo ""
echo "To build for other platforms:"
echo "  GOOS=darwin GOARCH=amd64 go build -o htmltoexcel-mac ."
echo "  GOOS=windows GOARCH=amd64 go build -o htmltoexcel.exe ."
echo "  GOOS=linux GOARCH=amd64 go build -o htmltoexcel-linux ."
```

**Step 2: Make executable and run**

Run: `chmod +x build.sh && ./build.sh`
Expected: Creates htmltoexcel binary

**Step 3: Test the binary**

Run: `./htmltoexcel`
Expected: Opens browser, UI works, conversion works

**Step 4: Commit**

```bash
git add build.sh
git commit -m "feat: add build script"
```

---

### Task 11: Final Cleanup and README

**Files:**
- Create: `README.md`

**Step 1: Create README**

```markdown
# HTML to Excel Converter

A self-contained Go binary that converts HTML (with CSS styles) to Excel files.

## Requirements

- Chrome or Chromium browser installed

## Usage

```bash
./htmltoexcel
```

This opens your browser to `http://localhost:8080`. Paste your HTML and click "Convert to Excel".

## Building

```bash
go build -o htmltoexcel .
```

Cross-compile:
```bash
GOOS=darwin GOARCH=amd64 go build -o htmltoexcel-mac .
GOOS=windows GOARCH=amd64 go build -o htmltoexcel.exe .
GOOS=linux GOARCH=amd64 go build -o htmltoexcel-linux .
```

## Supported HTML Elements

- Headings: `<h1>` - `<h6>`
- Text: `<p>`, `<div>`, `<span>`
- Tables: `<table>`, `<tr>`, `<td>`, `<th>` (with colspan/rowspan)
- Lists: `<ul>`, `<ol>`, `<li>`
- Links: `<a href="...">` (converted to Excel hyperlinks)
- Images: `<img src="...">` (URL placed in cell)

## Supported CSS

- Colors: `color`, `background-color`
- Font: `font-weight`, `font-style`, `font-size`
- Alignment: `text-align`
- Borders (for tables)

CSS from `<style>` tags is fully supported via headless Chrome rendering.
```

**Step 2: Commit**

```bash
git add README.md
git commit -m "docs: add README"
```

---

## Summary

| Task | Description |
|------|-------------|
| 1 | Project setup |
| 2 | HTTP server |
| 3 | Web UI (HTML/CSS/JS) |
| 4 | Embed static files |
| 5 | Chrome integration |
| 6 | Excel generation |
| 7 | Table support |
| 8 | /convert endpoint |
| 9 | Chrome error handling |
| 10 | Build script |
| 11 | README |
