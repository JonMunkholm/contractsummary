package agreement

import (
	"testing"
	"time"
)

func TestAgreementStructure(t *testing.T) {
	now := time.Now()
	agreement := Agreement{
		ID:        "test-123",
		Name:      "Acme Corp Deal",
		CreatedAt: now,
		Status:    StatusProcessing,
		Documents: []Document{
			{
				ID:            "doc-1",
				Filename:      "contract.pdf",
				Type:          DocTypeMSA,
				ExtractedText: "Sample text",
				PageCount:     10,
			},
		},
	}

	if agreement.ID != "test-123" {
		t.Errorf("unexpected ID: %s", agreement.ID)
	}
	if agreement.Status != StatusProcessing {
		t.Errorf("unexpected Status: %s", agreement.Status)
	}
	if len(agreement.Documents) != 1 {
		t.Errorf("expected 1 document, got %d", len(agreement.Documents))
	}
	if agreement.Documents[0].Type != DocTypeMSA {
		t.Errorf("unexpected document type: %s", agreement.Documents[0].Type)
	}
}

func TestDocumentTypes(t *testing.T) {
	types := []DocumentType{DocTypeMSA, DocTypeSOW, DocTypePO, DocTypeAmendment, DocTypeOther}
	expected := []string{"MSA", "SOW", "PO", "Amendment", "Other"}

	for i, dt := range types {
		if string(dt) != expected[i] {
			t.Errorf("expected %s, got %s", expected[i], dt)
		}
	}
}

func TestAgreementStatuses(t *testing.T) {
	statuses := []AgreementStatus{StatusProcessing, StatusReview, StatusComplete}
	expected := []string{"processing", "review", "complete"}

	for i, s := range statuses {
		if string(s) != expected[i] {
			t.Errorf("expected %s, got %s", expected[i], s)
		}
	}
}
