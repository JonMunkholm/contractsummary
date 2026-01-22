package pdf

import (
	"testing"
)

func TestExtractionResultStructure(t *testing.T) {
	result := ExtractionResult{
		Text:      "Sample extracted text from page 1",
		PageCount: 5,
		Pages: []PageText{
			{Number: 1, Text: "Page 1 content"},
			{Number: 2, Text: "Page 2 content"},
		},
	}

	if result.PageCount != 5 {
		t.Errorf("expected PageCount 5, got %d", result.PageCount)
	}
	if len(result.Pages) != 2 {
		t.Errorf("expected 2 pages, got %d", len(result.Pages))
	}
	if result.Pages[0].Number != 1 {
		t.Errorf("expected page number 1, got %d", result.Pages[0].Number)
	}
}
