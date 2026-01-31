package export

import (
	"testing"

	"github.com/jonmunkholm/contractsummary/internal/agreement"
)

func TestPDFExport(t *testing.T) {
	exporter := NewPDFExporter()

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
		Sections: []agreement.AnalysisSection{
			{
				ID:    "section1",
				Title: "Test Section",
				Items: []agreement.AnalyzedItem{
					{
						ID:            "item1",
						Prompt:        "Is this correct?",
						LLMAnswer:     "Yes",
						LLMConfidence: agreement.ConfidenceMedium,
						UserStatus:    agreement.UserStatusFlagged,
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

func TestPDFExportEmptyResult(t *testing.T) {
	exporter := NewPDFExporter()

	result := &agreement.AnalysisResult{
		Sections: []agreement.AnalysisSection{},
	}

	data, err := exporter.Export(result, nil)
	if err != nil {
		t.Fatalf("Export failed: %v", err)
	}

	if len(data) == 0 {
		t.Error("Expected non-empty PDF data even for empty results")
	}

	// Check for PDF magic bytes
	if string(data[0:4]) != "%PDF" {
		t.Error("Output does not appear to be a valid PDF file")
	}
}

func TestPDFExportMultipleSections(t *testing.T) {
	exporter := NewPDFExporter()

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

	docs := []agreement.Document{
		{ID: "doc1", Filename: "msa.pdf", PageCount: 15},
		{ID: "doc2", Filename: "sow.pdf", PageCount: 8},
	}

	data, err := exporter.Export(result, docs)
	if err != nil {
		t.Fatalf("Export failed: %v", err)
	}

	if len(data) == 0 {
		t.Error("Expected non-empty PDF data")
	}
}
