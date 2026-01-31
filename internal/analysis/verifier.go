package analysis

import (
	"strings"
	"unicode"
)

// VerifyExcerpt checks if an excerpt exists in the source text
// Uses normalized matching to handle minor formatting differences
func VerifyExcerpt(excerpt, sourceText string) bool {
	if excerpt == "" || sourceText == "" {
		return false
	}

	// Normalize both strings
	normalizedExcerpt := normalize(excerpt)
	normalizedSource := normalize(sourceText)

	// Check for substring match
	return strings.Contains(normalizedSource, normalizedExcerpt)
}

// normalize removes extra whitespace and converts to lowercase
func normalize(s string) string {
	// Convert to lowercase
	s = strings.ToLower(s)

	// Replace all whitespace sequences with single space
	var result strings.Builder
	inWhitespace := false

	for _, r := range s {
		if unicode.IsSpace(r) {
			if !inWhitespace {
				result.WriteRune(' ')
				inWhitespace = true
			}
		} else {
			result.WriteRune(r)
			inWhitespace = false
		}
	}

	return strings.TrimSpace(result.String())
}
