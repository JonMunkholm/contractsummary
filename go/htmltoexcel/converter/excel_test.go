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
