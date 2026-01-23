package converter

import (
	"bytes"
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
