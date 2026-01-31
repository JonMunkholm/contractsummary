package retrieval

import (
	"math"
	"strings"
	"unicode"
)

// BM25Params holds the parameters for BM25 scoring
type BM25Params struct {
	K1 float64 // Term frequency saturation (typically 1.2-2.0)
	B  float64 // Length normalization (typically 0.75)
}

// DefaultBM25Params returns standard BM25 parameters
func DefaultBM25Params() BM25Params {
	return BM25Params{K1: 1.5, B: 0.75}
}

// Scorer implements BM25-based relevance scoring
type Scorer struct {
	params BM25Params
}

// NewScorer creates a new BM25 scorer
func NewScorer() *Scorer {
	return &Scorer{params: DefaultBM25Params()}
}

// NewScorerWithParams creates a scorer with custom parameters
func NewScorerWithParams(params BM25Params) *Scorer {
	return &Scorer{params: params}
}

// PageScore represents a scored page
type PageScore struct {
	DocID      string
	DocName    string
	PageNumber int
	Text       string
	Score      float64
}

// ScorePage calculates BM25 score for a page against a query
func (s *Scorer) ScorePage(query, pageText string, avgDocLength float64) float64 {
	queryTerms := tokenize(query)
	pageTerms := tokenize(pageText)

	if len(pageTerms) == 0 {
		return 0
	}

	// Count term frequencies in page
	termFreq := make(map[string]int)
	for _, term := range pageTerms {
		termFreq[term]++
	}

	docLen := float64(len(pageTerms))
	score := 0.0

	for _, queryTerm := range queryTerms {
		tf := float64(termFreq[queryTerm])
		if tf == 0 {
			continue
		}

		// BM25 term score
		// tf * (k1 + 1) / (tf + k1 * (1 - b + b * docLen/avgDocLen))
		numerator := tf * (s.params.K1 + 1)
		denominator := tf + s.params.K1*(1-s.params.B+s.params.B*docLen/avgDocLength)
		termScore := numerator / denominator

		// Simple IDF approximation (we don't have corpus statistics)
		// Use log(2) as baseline IDF for matching terms
		idf := math.Log(2)

		score += termScore * idf
	}

	return score
}

// ScorePages scores multiple pages and returns sorted results
func (s *Scorer) ScorePages(query string, pages []PageInput) []PageScore {
	if len(pages) == 0 {
		return nil
	}

	// Calculate average document length
	totalLen := 0
	for _, p := range pages {
		totalLen += len(tokenize(p.Text))
	}
	avgDocLen := float64(totalLen) / float64(len(pages))
	if avgDocLen == 0 {
		avgDocLen = 1 // Avoid division by zero
	}

	// Score each page
	scores := make([]PageScore, len(pages))
	for i, p := range pages {
		scores[i] = PageScore{
			DocID:      p.DocID,
			DocName:    p.DocName,
			PageNumber: p.PageNumber,
			Text:       p.Text,
			Score:      s.ScorePage(query, p.Text, avgDocLen),
		}
	}

	return scores
}

// PageInput represents a page to be scored
type PageInput struct {
	DocID      string
	DocName    string
	PageNumber int
	Text       string
}

// tokenize splits text into lowercase tokens
func tokenize(text string) []string {
	text = strings.ToLower(text)
	var tokens []string
	var current strings.Builder

	for _, r := range text {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			current.WriteRune(r)
		} else if current.Len() > 0 {
			token := current.String()
			// Skip very short tokens
			if len(token) >= 2 {
				tokens = append(tokens, token)
			}
			current.Reset()
		}
	}

	// Don't forget last token
	if current.Len() >= 2 {
		tokens = append(tokens, current.String())
	}

	return tokens
}
