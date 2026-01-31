package retrieval

import (
	"testing"
)

func TestTokenize(t *testing.T) {
	tests := []struct {
		input    string
		expected []string
	}{
		{"hello world", []string{"hello", "world"}},
		{"Hello, World!", []string{"hello", "world"}},
		{"ASC 606 revenue", []string{"asc", "606", "revenue"}},
		{"a b c", []string{}}, // Single chars filtered
		{"", []string{}},
	}

	for _, tt := range tests {
		result := tokenize(tt.input)
		if len(result) != len(tt.expected) {
			t.Errorf("tokenize(%q) = %v, want %v", tt.input, result, tt.expected)
			continue
		}
		for i, tok := range result {
			if tok != tt.expected[i] {
				t.Errorf("tokenize(%q)[%d] = %q, want %q", tt.input, i, tok, tt.expected[i])
			}
		}
	}
}

func TestScorer_ScorePage(t *testing.T) {
	scorer := NewScorer()

	// Page with matching terms should score higher
	query := "revenue recognition ASC 606"
	relevantPage := "This contract follows ASC 606 revenue recognition standards."
	irrelevantPage := "The weather is nice today."

	relevantScore := scorer.ScorePage(query, relevantPage, 10)
	irrelevantScore := scorer.ScorePage(query, irrelevantPage, 10)

	if relevantScore <= irrelevantScore {
		t.Errorf("Relevant page should score higher: relevant=%.4f, irrelevant=%.4f",
			relevantScore, irrelevantScore)
	}

	// Empty page should score zero
	emptyScore := scorer.ScorePage(query, "", 10)
	if emptyScore != 0 {
		t.Errorf("Empty page should score 0, got %.4f", emptyScore)
	}
}

func TestScorer_ScorePages(t *testing.T) {
	scorer := NewScorer()

	pages := []PageInput{
		{DocID: "doc-1", DocName: "contract.pdf", PageNumber: 1, Text: "This is the master service agreement."},
		{DocID: "doc-1", DocName: "contract.pdf", PageNumber: 2, Text: "Revenue recognition follows ASC 606."},
		{DocID: "doc-2", DocName: "sow.pdf", PageNumber: 1, Text: "Statement of work for consulting services."},
	}

	query := "ASC 606 revenue"
	scores := scorer.ScorePages(query, pages)

	if len(scores) != 3 {
		t.Fatalf("Expected 3 scores, got %d", len(scores))
	}

	// Page 2 of doc-1 should have highest score
	var maxIdx int
	var maxScore float64
	for i, s := range scores {
		if s.Score > maxScore {
			maxScore = s.Score
			maxIdx = i
		}
	}

	if scores[maxIdx].PageNumber != 2 {
		t.Errorf("Expected page 2 to have highest score, got page %d", scores[maxIdx].PageNumber)
	}
}
