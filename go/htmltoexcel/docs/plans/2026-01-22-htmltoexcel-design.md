# HTML to Excel Converter - Design Document

## Overview

A self-contained Go binary that provides a web UI for converting HTML (with CSS) to Excel files that visually approximate the rendered HTML.

## Requirements

- **Input:** Full HTML including `<style>` tags
- **Output:** Excel file (.xlsx) with approximate visual fidelity
- **UI:** Web interface served by the Go binary
- **Dependency:** Requires Chrome/Chromium installed on user's machine
- **State:** Stateless - no persistence between sessions

## Architecture

```
┌─────────────────────────────────────────┐
│           Go Binary (htmltoexcel)       │
├─────────────────────────────────────────┤
│  HTTP Server (:8080)                    │
│    ├── GET /        → Serves web UI     │
│    └── POST /convert → Returns .xlsx    │
├─────────────────────────────────────────┤
│  Headless Chrome (via chromedp)         │
│    └── Renders HTML, extracts computed  │
│        styles from each element         │
├─────────────────────────────────────────┤
│  Excel Generator (excelize)             │
│    └── Converts elements → Excel cells  │
└─────────────────────────────────────────┘
```

## User Flow

1. Run `./htmltoexcel` - opens browser to `http://localhost:8080`
2. Paste HTML into textarea
3. Click "Convert to Excel"
4. Browser downloads `output.xlsx`
5. Chrome instance closes (stateless)

## Conversion Flow

```
User pastes HTML
       ↓
POST /convert with HTML body
       ↓
Launch headless Chrome, load HTML as data URL
       ↓
Query DOM: for each element, get:
  - Tag name, text content
  - Computed styles (color, font, borders, etc.)
  - Bounding box (position/dimensions)
       ↓
Map to Excel cells with formatting
       ↓
Return .xlsx file as download
       ↓
Chrome instance closes
```

## Supported HTML Elements

| Element | Excel Mapping |
|---------|---------------|
| `<table>` | Excel rows/columns with borders |
| `<h1-h6>` | Bold text, scaled font sizes |
| `<p>`, `<div>` | New row, content in cell |
| `<ul>`, `<ol>` | Each `<li>` on its own row with bullet/number |
| `<a href="...">` | Excel hyperlink |
| `<img src="...">` | URL text in cell |
| `<b>`, `<strong>` | Bold font |
| `<i>`, `<em>` | Italic font |
| `<span>` | Inline text with styles |

## Style Mapping

| CSS Property | Excel Equivalent |
|--------------|------------------|
| `color` | Font color |
| `background-color` | Cell fill |
| `font-weight` | Bold |
| `font-style` | Italic |
| `font-size` | Font size |
| `font-family` | Font name (best match) |
| `border` | Cell borders |
| `text-align` | Horizontal alignment |
| `vertical-align` | Vertical alignment |
| `colspan`, `rowspan` | Merged cells |

## Dependencies

**Go libraries:**
- `github.com/chromedp/chromedp` - Headless Chrome control
- `github.com/xuri/excelize/v2` - Excel file generation
- Standard library: `net/http`, `embed`, `html`

**Runtime:**
- Chrome or Chromium must be installed on user's machine

## Error Handling

| Scenario | Response |
|----------|----------|
| Chrome not found | Clear error message with install instructions |
| Invalid HTML | Best-effort parsing (browsers are forgiving) |
| Conversion timeout | 30 second limit, return error |
| Empty input | Return error prompting user to paste HTML |

## Web UI

Minimal single-page interface:
- Large textarea for pasting HTML
- "Convert to Excel" button
- Status/error message area
- Download triggers automatically on success

## File Structure

```
htmltoexcel/
├── main.go              # Entry point, HTTP server
├── converter/
│   ├── chrome.go        # Headless Chrome interaction
│   ├── parser.go        # DOM traversal, style extraction
│   └── excel.go         # Excel generation
├── static/
│   ├── index.html       # Web UI
│   ├── style.css        # UI styles
│   └── app.js           # UI logic
├── go.mod
└── go.sum
```

## Build & Distribution

```bash
# Build
go build -o htmltoexcel .

# Run
./htmltoexcel
# Opens http://localhost:8080 in default browser

# Distribute
# Copy the single binary - users need Chrome installed
```

## Future Considerations (Out of Scope)

- Image embedding (currently just URL in cell)
- PDF export option
- CLI mode (convert without UI)
- Custom port configuration
