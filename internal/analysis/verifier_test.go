package analysis

import "testing"

func TestVerifyExcerpt(t *testing.T) {
	tests := []struct {
		name       string
		excerpt    string
		sourceText string
		want       bool
	}{
		{
			name:       "exact match",
			excerpt:    "revenue recognition",
			sourceText: "This contract follows revenue recognition standards.",
			want:       true,
		},
		{
			name:       "case insensitive",
			excerpt:    "Revenue Recognition",
			sourceText: "this contract follows revenue recognition standards.",
			want:       true,
		},
		{
			name:       "whitespace normalized",
			excerpt:    "revenue   recognition",
			sourceText: "follows revenue recognition standards",
			want:       true,
		},
		{
			name:       "not found",
			excerpt:    "lease accounting",
			sourceText: "This contract follows revenue recognition standards.",
			want:       false,
		},
		{
			name:       "empty excerpt",
			excerpt:    "",
			sourceText: "Some text",
			want:       false,
		},
		{
			name:       "empty source",
			excerpt:    "something",
			sourceText: "",
			want:       false,
		},
		{
			name:       "partial match in longer text",
			excerpt:    "ASC 606 requirements",
			sourceText: "The contract must comply with ASC 606 requirements as outlined in the master agreement.",
			want:       true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := VerifyExcerpt(tt.excerpt, tt.sourceText)
			if got != tt.want {
				t.Errorf("VerifyExcerpt(%q, %q) = %v, want %v",
					tt.excerpt, tt.sourceText, got, tt.want)
			}
		})
	}
}

func TestNormalize(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{"Hello World", "hello world"},
		{"  multiple   spaces  ", "multiple spaces"},
		{"UPPERCASE", "uppercase"},
		{"tabs\tand\nnewlines", "tabs and newlines"},
	}

	for _, tt := range tests {
		got := normalize(tt.input)
		if got != tt.want {
			t.Errorf("normalize(%q) = %q, want %q", tt.input, got, tt.want)
		}
	}
}
