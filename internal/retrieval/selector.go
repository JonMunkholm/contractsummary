package retrieval

import (
	"fmt"
	"sort"
	"strings"

	"github.com/jonmunkholm/contractsummary/internal/agreement"
)

// SelectionConfig holds configuration for page selection
type SelectionConfig struct {
	TopK      int     // Maximum pages to return
	MinScore  float64 // Minimum score threshold (0 = no threshold)
	MinPerDoc int     // Minimum pages per document if score exceeds threshold
}

// DefaultSelectionConfig returns sensible defaults
func DefaultSelectionConfig() SelectionConfig {
	return SelectionConfig{
		TopK:      10,
		MinScore:  0.1,
		MinPerDoc: 1,
	}
}

// Selector selects relevant pages for a query
type Selector struct {
	scorer *Scorer
	config SelectionConfig
}

// NewSelector creates a new page selector
func NewSelector(config SelectionConfig) *Selector {
	return &Selector{
		scorer: NewScorer(),
		config: config,
	}
}

// SelectedPage represents a page selected for inclusion in a prompt
type SelectedPage struct {
	DocID      string
	DocName    string
	PageNumber int
	Text       string
	Score      float64
}

// SelectTopK selects the most relevant pages for a query
func (s *Selector) SelectTopK(query string, docs []agreement.Document) []SelectedPage {
	// Convert documents to PageInput format
	var pages []PageInput
	for _, doc := range docs {
		for _, page := range doc.Pages {
			pages = append(pages, PageInput{
				DocID:      doc.ID,
				DocName:    doc.Filename,
				PageNumber: page.Number,
				Text:       page.Text,
			})
		}
	}

	if len(pages) == 0 {
		return nil
	}

	// Score all pages
	scored := s.scorer.ScorePages(query, pages)

	// Sort by score descending
	sort.Slice(scored, func(i, j int) bool {
		return scored[i].Score > scored[j].Score
	})

	// Select top-K with minimum score
	var selected []SelectedPage
	docCount := make(map[string]int)

	for _, ps := range scored {
		if len(selected) >= s.config.TopK {
			break
		}

		// Skip if below minimum score (unless we need minimum per doc)
		if ps.Score < s.config.MinScore {
			// Check if we should include for MinPerDoc
			if s.config.MinPerDoc > 0 && docCount[ps.DocID] < s.config.MinPerDoc && ps.Score >= 0 {
				// Include to meet minimum per document
			} else {
				continue
			}
		}

		selected = append(selected, SelectedPage{
			DocID:      ps.DocID,
			DocName:    ps.DocName,
			PageNumber: ps.PageNumber,
			Text:       ps.Text,
			Score:      ps.Score,
		})
		docCount[ps.DocID]++
	}

	return selected
}

// BuildContextWithMarkers builds a prompt context string with page markers
func BuildContextWithMarkers(pages []SelectedPage) string {
	var sb strings.Builder

	for i, page := range pages {
		if i > 0 {
			sb.WriteString("\n\n")
		}

		// Add page marker
		sb.WriteString(fmt.Sprintf("[Document: %s | Page: %d]\n", page.DocName, page.PageNumber))
		sb.WriteString(page.Text)
	}

	return sb.String()
}
