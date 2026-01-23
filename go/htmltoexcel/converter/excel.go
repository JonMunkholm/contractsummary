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
	inTable := false
	tableStartRow := 0

	for _, el := range elements {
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
