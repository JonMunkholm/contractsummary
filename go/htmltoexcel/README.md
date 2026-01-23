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
