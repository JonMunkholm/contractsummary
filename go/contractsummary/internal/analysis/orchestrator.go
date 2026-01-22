package analysis

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/jonmunkholm/contractsummary/internal/agreement"
	"github.com/jonmunkholm/contractsummary/internal/llm"
	"github.com/jonmunkholm/contractsummary/internal/template"
)

// ProgressCallback is called during analysis to report progress
type ProgressCallback func(current, total int, message string)

// Orchestrator coordinates the analysis of an agreement against a template
type Orchestrator struct {
	client llm.Client
}

// New creates a new Orchestrator
func New(client llm.Client) *Orchestrator {
	return &Orchestrator{client: client}
}

// Analyze processes all checklist items in the template against the agreement
func (o *Orchestrator) Analyze(
	ctx context.Context,
	agr *agreement.Agreement,
	tmpl *template.Template,
	progress ProgressCallback,
) (*agreement.AnalysisResult, error) {
	// Combine all document text
	var contractText strings.Builder
	for _, doc := range agr.Documents {
		contractText.WriteString(fmt.Sprintf("=== %s ===\n", doc.Filename))
		contractText.WriteString(doc.ExtractedText)
		contractText.WriteString("\n\n")
	}

	fullText := contractText.String()

	// Count total items for progress
	totalItems := 0
	for _, section := range tmpl.Sections {
		totalItems += len(section.Items)
	}

	result := &agreement.AnalysisResult{
		TemplateUsed: tmpl.Name,
		Sections:     make([]agreement.AnalysisSection, 0, len(tmpl.Sections)),
	}

	currentItem := 0
	for _, section := range tmpl.Sections {
		analysisSection := agreement.AnalysisSection{
			ID:    section.ID,
			Title: section.Title,
			Items: make([]agreement.AnalyzedItem, 0, len(section.Items)),
		}

		for _, item := range section.Items {
			currentItem++
			if progress != nil {
				progress(currentItem, totalItems, fmt.Sprintf("Analyzing: %s", item.Prompt))
			}

			// Call LLM for this item
			req := llm.AnalysisRequest{
				ContractText: fullText,
				Prompt:       item.Prompt,
				Guidance:     item.Guidance,
				OutputType:   item.OutputType,
			}

			resp, err := o.client.Analyze(ctx, req)
			if err != nil {
				// Don't fail the whole analysis - mark as low confidence
				resp = &llm.AnalysisResponse{
					Answer:     "Error analyzing",
					Confidence: "low",
					Reasoning:  fmt.Sprintf("Analysis failed: %v", err),
				}
			}

			analyzedItem := agreement.AnalyzedItem{
				ID:            item.ID,
				Prompt:        item.Prompt,
				LLMAnswer:     resp.Answer,
				LLMConfidence: agreement.Confidence(resp.Confidence),
				UserStatus:    agreement.UserStatusPending,
				UserNotes:     "",
				UserOverride:  "",
			}

			if resp.Citation != nil {
				// Find the first document ID as default
				docID := ""
				if len(agr.Documents) > 0 {
					docID = agr.Documents[0].ID
				}
				analyzedItem.Citation = &agreement.Citation{
					DocumentID: docID,
					PageNumber: resp.Citation.PageNumber,
					Excerpt:    resp.Citation.Excerpt,
				}
			}

			analysisSection.Items = append(analysisSection.Items, analyzedItem)
		}

		result.Sections = append(result.Sections, analysisSection)
	}

	result.CompletedAt = time.Now()
	return result, nil
}
