package export

import (
	"testing"

	"github.com/jonmunkholm/contractsummary/internal/agreement"
)

func TestExcelExport(t *testing.T) {
	exporter := NewExcelExporter()

	result := &agreement.AnalysisResult{
		Sections: []agreement.AnalysisSection{
			{
				ID:    "section1",
				Title: "Test Section",
				Items: []agreement.AnalyzedItem{
					{
						ID:            "item1",
						Prompt:        "Test question?",
						LLMAnswer:     "Test answer",
						LLMConfidence: agreement.ConfidenceHigh,
						UserStatus:    agreement.UserStatusConfirmed,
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
		Sections: []agreement.AnalysisSection{},
	}

	data, err := exporter.Export(result, nil)
	if err != nil {
		t.Fatalf("Export failed: %v", err)
	}

	if len(data) == 0 {
		t.Error("Expected non-empty Excel data even for empty results")
	}
}

func TestExcelExportWithCitation(t *testing.T) {
	exporter := NewExcelExporter()

	result := &agreement.AnalysisResult{
		Sections: []agreement.AnalysisSection{
			{
				ID:    "section1",
				Title: "Test Section",
				Items: []agreement.AnalyzedItem{
					{
						ID:            "item1",
						Prompt:        "Test question?",
						LLMAnswer:     "Test answer",
						LLMConfidence: agreement.ConfidenceMedium,
						UserStatus:    agreement.UserStatusPending,
						Citation: &agreement.Citation{
							DocumentID: "doc1",
							PageNumber: 5,
							Excerpt:    "relevant text here",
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
		t.Error("Expected non-empty Excel data")
	}
}

func TestExcelExportMultipleSections(t *testing.T) {
	exporter := NewExcelExporter()

	result := &agreement.AnalysisResult{
		Sections: []agreement.AnalysisSection{
			{
				ID:    "section1",
				Title: "Contract Identification",
				Items: []agreement.AnalyzedItem{
					{ID: "item1", Prompt: "Q1?", LLMAnswer: "A1", LLMConfidence: agreement.ConfidenceHigh, UserStatus: agreement.UserStatusConfirmed},
					{ID: "item2", Prompt: "Q2?", LLMAnswer: "A2", LLMConfidence: agreement.ConfidenceLow, UserStatus: agreement.UserStatusPending},
				},
			},
			{
				ID:    "section2",
				Title: "Performance Obligations",
				Items: []agreement.AnalyzedItem{
					{ID: "item3", Prompt: "Q3?", LLMAnswer: "A3", LLMConfidence: agreement.ConfidenceMedium, UserStatus: agreement.UserStatusFlagged, UserOverride: "Corrected answer"},
				},
			},
		},
	}

	data, err := exporter.Export(result, nil)
	if err != nil {
		t.Fatalf("Export failed: %v", err)
	}

	if len(data) == 0 {
		t.Error("Expected non-empty Excel data")
	}
}
