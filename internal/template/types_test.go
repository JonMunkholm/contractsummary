package template

import (
	"testing"
)

func TestTemplateStructure(t *testing.T) {
	tmpl := Template{
		Name:        "Revenue Recognition (ASC 606)",
		Description: "SaaS/MSA contract analysis",
		Version:     "1.0",
		Sections: []Section{
			{
				ID:    "contract_identification",
				Title: "1. Contract Identification",
				Items: []ChecklistItem{
					{
						ID:         "approval_commitment",
						Prompt:     "Is there approval?",
						Guidance:   "Look for signatures",
						OutputType: "yes_no_na",
						Required:   true,
					},
				},
			},
		},
	}

	if tmpl.Name != "Revenue Recognition (ASC 606)" {
		t.Errorf("unexpected Name: %s", tmpl.Name)
	}
	if len(tmpl.Sections) != 1 {
		t.Errorf("expected 1 section, got %d", len(tmpl.Sections))
	}
	if len(tmpl.Sections[0].Items) != 1 {
		t.Errorf("expected 1 item, got %d", len(tmpl.Sections[0].Items))
	}
	if tmpl.Sections[0].Items[0].Required != true {
		t.Error("expected Required to be true")
	}
}

func TestLoadTemplate(t *testing.T) {
	tmpl, err := Load("testdata/valid_template.json")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if tmpl.Name != "Test Template" {
		t.Errorf("expected Name 'Test Template', got '%s'", tmpl.Name)
	}
	if len(tmpl.Sections) != 1 {
		t.Errorf("expected 1 section, got %d", len(tmpl.Sections))
	}
}

func TestLoadTemplateNotFound(t *testing.T) {
	_, err := Load("nonexistent.json")
	if err == nil {
		t.Error("expected error for nonexistent file")
	}
}
