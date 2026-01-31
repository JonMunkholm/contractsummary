package analysis

import (
	"context"
	"fmt"
	"log"
	"strings"
	"sync"
	"time"

	"github.com/jonmunkholm/contractsummary/internal/agreement"
	"github.com/jonmunkholm/contractsummary/internal/llm"
	"github.com/jonmunkholm/contractsummary/internal/retrieval"
	"github.com/jonmunkholm/contractsummary/internal/template"
)

// ProgressCallback is called during analysis to report progress
type ProgressCallback func(current, total int, message string)

// OrchestratorConfig holds configuration for analysis
type OrchestratorConfig struct {
	TopK           int     // Max pages per query (default: 10)
	MinScore       float64 // Minimum relevance score (default: 0.1)
	UseFullText    bool    // Fall back to full text if retrieval returns empty
	MaxConcurrency int     // Max parallel section workers (default: 5)
	UseBatching    bool    // Use batch API for sections (default: true)
}

// DefaultOrchestratorConfig returns sensible defaults
func DefaultOrchestratorConfig() OrchestratorConfig {
	return OrchestratorConfig{
		TopK:           10,
		MinScore:       0.1,
		UseFullText:    true,
		MaxConcurrency: 5,
		UseBatching:    true,
	}
}

// Orchestrator coordinates the analysis of an agreement against a template
type Orchestrator struct {
	client   llm.Client
	selector *retrieval.Selector
	config   OrchestratorConfig
}

// New creates a new Orchestrator with default config
func New(client llm.Client) *Orchestrator {
	config := DefaultOrchestratorConfig()
	return &Orchestrator{
		client: client,
		selector: retrieval.NewSelector(retrieval.SelectionConfig{
			TopK:     config.TopK,
			MinScore: config.MinScore,
		}),
		config: config,
	}
}

// NewWithConfig creates a new Orchestrator with custom config
func NewWithConfig(client llm.Client, config OrchestratorConfig) *Orchestrator {
	return &Orchestrator{
		client: client,
		selector: retrieval.NewSelector(retrieval.SelectionConfig{
			TopK:     config.TopK,
			MinScore: config.MinScore,
		}),
		config: config,
	}
}

// sectionResult holds the result of processing a single section
type sectionResult struct {
	index   int
	section agreement.AnalysisSection
	err     error
}

// Analyze processes all checklist items in the template against the agreement
// Uses parallel section processing with batched items for performance
func (o *Orchestrator) Analyze(
	ctx context.Context,
	agr *agreement.Agreement,
	tmpl *template.Template,
	progress ProgressCallback,
) (*agreement.AnalysisResult, error) {
	analysisStart := time.Now()

	// Count total items for logging
	totalItems := 0
	for _, section := range tmpl.Sections {
		totalItems += len(section.Items)
	}
	log.Printf("[Analysis] Starting analysis: %d sections, %d items, %d documents",
		len(tmpl.Sections), totalItems, len(agr.Documents))

	// Check if we can use native PDF analysis (all docs have raw PDF data)
	useNativePDF := hasRawPDFData(agr.Documents)

	// Build PDF documents for native analysis
	var pdfDocs []llm.PDFDocument
	if useNativePDF {
		for _, doc := range agr.Documents {
			// Use first 16 chars of SHA-256 as short hash for LLM prompts
			shortHash := ""
			if len(doc.SHA256) >= 16 {
				shortHash = doc.SHA256[:16]
			}
			pdfDocs = append(pdfDocs, llm.PDFDocument{
				Name: doc.Filename,
				Hash: shortHash,
				Data: doc.RawPDF,
			})
			log.Printf("[Analysis] Added document to analysis: %s (hash=%s, size=%d bytes)",
				doc.Filename, shortHash, len(doc.RawPDF))
		}
	}

	log.Printf("[Analysis] Sending %d documents to LLM for analysis", len(pdfDocs))

	var result *agreement.AnalysisResult
	var err error

	// Use parallel processing if batching is enabled
	if o.config.UseBatching && useNativePDF {
		result, err = o.analyzeParallel(ctx, agr, tmpl, pdfDocs, progress)
	} else {
		// Fallback to sequential processing
		result, err = o.analyzeSequential(ctx, agr, tmpl, pdfDocs, useNativePDF, progress)
	}

	// Log overall timing
	analysisDuration := time.Since(analysisStart)
	if err != nil {
		log.Printf("[Analysis] Failed after %v: %v", analysisDuration, err)
	} else {
		failedCount := 0
		if result != nil {
			failedCount = len(result.FailedSections)
		}
		log.Printf("[Analysis] Completed in %v (parallel=%v, failed_sections=%d)",
			analysisDuration, o.config.UseBatching && useNativePDF, failedCount)
	}

	// Extract metadata from analysis results (auto-populate from LLM responses)
	if result != nil && err == nil {
		metadata := o.extractMetadataFromResults(result)
		if metadata != nil {
			result.Metadata = metadata
		}
	}

	return result, err
}

// analyzeParallel processes sections in parallel using batched API calls
func (o *Orchestrator) analyzeParallel(
	ctx context.Context,
	agr *agreement.Agreement,
	tmpl *template.Template,
	pdfDocs []llm.PDFDocument,
	progress ProgressCallback,
) (*agreement.AnalysisResult, error) {
	totalSections := len(tmpl.Sections)

	result := &agreement.AnalysisResult{
		TemplateUsed: tmpl.Name,
		Sections:     make([]agreement.AnalysisSection, totalSections),
	}

	// Create a semaphore to limit concurrency
	sem := make(chan struct{}, o.config.MaxConcurrency)
	resultChan := make(chan sectionResult, totalSections)

	var wg sync.WaitGroup

	// Track completed sections for progress
	var completedMu sync.Mutex
	completed := 0

	// Launch a goroutine for each section
	for i, section := range tmpl.Sections {
		wg.Add(1)
		go func(idx int, sec template.Section) {
			defer wg.Done()

			// Acquire semaphore
			sem <- struct{}{}
			defer func() { <-sem }()

			// Check for context cancellation
			if ctx.Err() != nil {
				resultChan <- sectionResult{index: idx, err: ctx.Err()}
				return
			}

			// Process section with batch API (with timing)
			sectionStart := time.Now()
			analysisSection, err := o.processSectionBatch(ctx, agr, sec, pdfDocs)
			sectionDuration := time.Since(sectionStart)

			// Log section timing
			if err != nil {
				log.Printf("[Section %s] Failed after %v: %v", sec.ID, sectionDuration, err)
			} else {
				log.Printf("[Section %s] Completed in %v (%d items)", sec.ID, sectionDuration, len(sec.Items))
			}

			// Update progress
			completedMu.Lock()
			completed++
			if progress != nil {
				progress(completed, totalSections, fmt.Sprintf("Completed section: %s", sec.Title))
			}
			completedMu.Unlock()

			resultChan <- sectionResult{
				index:   idx,
				section: analysisSection,
				err:     err,
			}
		}(i, section)
	}

	// Close result channel when all goroutines complete
	go func() {
		wg.Wait()
		close(resultChan)
	}()

	// Collect results and track failures
	var failedSections []string
	for res := range resultChan {
		result.Sections[res.index] = res.section

		// Check if this section had any failures
		sectionFailed := res.err != nil
		if !sectionFailed {
			// Also check for per-item errors
			for _, item := range res.section.Items {
				if item.LLMError != "" {
					sectionFailed = true
					break
				}
			}
		}
		if sectionFailed {
			failedSections = append(failedSections, res.section.ID)
		}
	}

	result.PartialFailure = len(failedSections) > 0
	result.FailedSections = failedSections
	result.CompletedAt = time.Now()

	// Return the results even if some sections failed (errors are per-item)
	return result, nil
}

// processSectionBatch processes all items in a section with a single batch API call
func (o *Orchestrator) processSectionBatch(
	ctx context.Context,
	agr *agreement.Agreement,
	section template.Section,
	pdfDocs []llm.PDFDocument,
) (agreement.AnalysisSection, error) {
	analysisSection := agreement.AnalysisSection{
		ID:    section.ID,
		Title: section.Title,
		Items: make([]agreement.AnalyzedItem, len(section.Items)),
	}

	// Build batch request
	batchItems := make([]llm.BatchItem, len(section.Items))
	for i, item := range section.Items {
		batchItems[i] = llm.BatchItem{
			ID:         item.ID,
			Prompt:     item.Prompt,
			Guidance:   item.Guidance,
			OutputType: item.OutputType,
		}
	}

	req := llm.BatchPDFAnalysisRequest{
		PDFDocuments: pdfDocs,
		Items:        batchItems,
		SectionTitle: section.Title,
	}

	resp, err := o.client.AnalyzeBatchWithPDF(ctx, req)

	if err != nil {
		// If batch fails, populate all items with error
		for i, item := range section.Items {
			analysisSection.Items[i] = agreement.AnalyzedItem{
				ID:            item.ID,
				Prompt:        item.Prompt,
				UserStatus:    agreement.UserStatusPending,
				LLMAnswer:     "Analysis failed",
				LLMConfidence: agreement.ConfidenceLow,
				LLMError:      err.Error(),
			}
		}
		return analysisSection, nil // Don't propagate error - items have error info
	}

	// Create a map for quick lookup of responses by ID
	respMap := make(map[string]llm.BatchItemResponse)
	for _, r := range resp.Items {
		respMap[r.ID] = r
	}

	// Map responses back to items
	for i, item := range section.Items {
		analysisSection.Items[i] = agreement.AnalyzedItem{
			ID:         item.ID,
			Prompt:     item.Prompt,
			UserStatus: agreement.UserStatusPending,
		}

		if respItem, ok := respMap[item.ID]; ok {
			analysisSection.Items[i].LLMAnswer = respItem.Answer
			analysisSection.Items[i].LLMConfidence = agreement.Confidence(respItem.Confidence)

			if respItem.Citation != nil {
				citation := buildCitationFromResponse(respItem.Citation, agr.Documents)
				if citation != nil {
					analysisSection.Items[i].Citation = citation
				}
			}
		} else {
			// Item not in response - mark as error
			analysisSection.Items[i].LLMAnswer = "No response received"
			analysisSection.Items[i].LLMConfidence = agreement.ConfidenceLow
			analysisSection.Items[i].LLMError = "Item missing from batch response"
		}
	}

	return analysisSection, nil
}

// analyzeSequential is the original sequential processing (fallback)
func (o *Orchestrator) analyzeSequential(
	ctx context.Context,
	agr *agreement.Agreement,
	tmpl *template.Template,
	pdfDocs []llm.PDFDocument,
	useNativePDF bool,
	progress ProgressCallback,
) (*agreement.AnalysisResult, error) {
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

			var resp *llm.AnalysisResponse
			var err error

			if useNativePDF {
				// Use native PDF analysis - send PDFs directly to Claude
				req := llm.PDFAnalysisRequest{
					PDFDocuments: pdfDocs,
					Prompt:       item.Prompt,
					Guidance:     item.Guidance,
					OutputType:   item.OutputType,
				}
				resp, err = o.client.AnalyzeWithPDF(ctx, req)
			} else {
				// Fallback to text-based analysis
				query := item.Prompt + " " + item.Guidance
				selectedPages := o.selector.SelectTopK(query, agr.Documents)

				var contractText string
				if len(selectedPages) > 0 {
					contractText = retrieval.BuildContextWithMarkers(selectedPages)
				} else if o.config.UseFullText {
					contractText = buildFullText(agr.Documents)
				} else {
					contractText = "[No relevant content found in documents]"
				}

				req := llm.AnalysisRequest{
					ContractText: contractText,
					Prompt:       item.Prompt,
					Guidance:     item.Guidance,
					OutputType:   item.OutputType,
				}
				resp, err = o.client.Analyze(ctx, req)
			}

			analyzedItem := agreement.AnalyzedItem{
				ID:         item.ID,
				Prompt:     item.Prompt,
				UserStatus: agreement.UserStatusPending,
				UserNotes:  "",
			}

			if err != nil {
				// Don't fail the whole analysis - surface the error to user
				analyzedItem.LLMAnswer = "Analysis failed"
				analyzedItem.LLMConfidence = agreement.ConfidenceLow
				analyzedItem.LLMError = err.Error()
			} else {
				analyzedItem.LLMAnswer = resp.Answer
				analyzedItem.LLMConfidence = agreement.Confidence(resp.Confidence)

				// Build citation from LLM response
				if resp.Citation != nil {
					citation := buildCitationFromResponse(resp.Citation, agr.Documents)
					if citation != nil {
						analyzedItem.Citation = citation
					}
				}
			}

			analysisSection.Items = append(analysisSection.Items, analyzedItem)
		}

		// Check if this section had any failures
		sectionFailed := false
		for _, item := range analysisSection.Items {
			if item.LLMError != "" {
				sectionFailed = true
				break
			}
		}
		if sectionFailed {
			result.FailedSections = append(result.FailedSections, analysisSection.ID)
		}

		result.Sections = append(result.Sections, analysisSection)
	}

	result.PartialFailure = len(result.FailedSections) > 0
	result.CompletedAt = time.Now()
	return result, nil
}

// hasRawPDFData checks if all documents have raw PDF data for native analysis
func hasRawPDFData(docs []agreement.Document) bool {
	if len(docs) == 0 {
		return false
	}
	for _, doc := range docs {
		if len(doc.RawPDF) == 0 {
			return false
		}
	}
	return true
}

// buildFullText concatenates all document text as a fallback
// Uses strings.Builder for O(n) performance instead of O(n²) concatenation
func buildFullText(docs []agreement.Document) string {
	var sb strings.Builder
	for _, doc := range docs {
		sb.WriteString("=== ")
		sb.WriteString(doc.Filename)
		sb.WriteString(" ===\n")
		sb.WriteString(doc.ExtractedText)
		sb.WriteString("\n\n")
	}
	return sb.String()
}

// extractMetadataFromResults parses LLM responses to auto-populate contract metadata
// This extracts structured data from items like 0-4-agreement-overview and 2-1-term
func (o *Orchestrator) extractMetadataFromResults(result *agreement.AnalysisResult) *agreement.ContractMetadata {
	if result == nil || len(result.Sections) == 0 {
		return nil
	}

	metadata := &agreement.ContractMetadata{}

	// Helper to find an item by ID across all sections
	findItem := func(itemID string) *agreement.AnalyzedItem {
		for _, section := range result.Sections {
			for i := range section.Items {
				if section.Items[i].ID == itemID {
					return &section.Items[i]
				}
			}
		}
		return nil
	}

	// Extract from agreement overview (0-4-agreement-overview)
	// This contains: Customer name, arrangement type, contract term, total fixed fees
	if overview := findItem("0-4-agreement-overview"); overview != nil && overview.LLMAnswer != "" {
		answer := overview.LLMAnswer

		// Extract customer name (look for patterns like "Customer: X" or "Customer name: X")
		metadata.ClientName = extractField(answer, []string{
			"customer name:", "customer:", "client:", "client name:",
			"counterparty:", "buyer:", "licensee:",
		})

		// Extract arrangement/contract type
		metadata.ContractType = extractField(answer, []string{
			"arrangement type:", "contract type:", "agreement type:",
			"type:", "nature of arrangement:",
		})

		// Extract total value
		metadata.TotalValue = extractField(answer, []string{
			"total fixed fees:", "total fees:", "total value:",
			"contract value:", "tcv:", "total contract value:",
			"total consideration:", "total amount:",
		})
	}

	// Extract from term section (2-1-term)
	// This contains: effective date, term duration, service period
	if termItem := findItem("2-1-term"); termItem != nil && termItem.LLMAnswer != "" {
		answer := termItem.LLMAnswer

		// Extract effective date
		if metadata.EffectiveDate == "" {
			metadata.EffectiveDate = extractField(answer, []string{
				"effective date:", "commencement date:", "start date:",
				"execution date:", "agreement date:",
			})
		}

		// Extract term dates
		if metadata.TermStart == "" {
			metadata.TermStart = extractField(answer, []string{
				"term start:", "service period start:", "start date:",
				"commencement:", "begins:",
			})
		}
		if metadata.TermEnd == "" {
			metadata.TermEnd = extractField(answer, []string{
				"term end:", "service period end:", "end date:",
				"expires:", "expiration:", "ending:",
			})
		}
	}

	// Extract from fixed consideration (4-1-fixed)
	if fixed := findItem("4-1-fixed"); fixed != nil && fixed.LLMAnswer != "" && metadata.TotalValue == "" {
		metadata.TotalValue = extractField(fixed.LLMAnswer, []string{
			"total:", "amount:", "fees:", "price:", "consideration:",
		})
	}

	// Only return metadata if we extracted at least some fields
	if metadata.ClientName == "" && metadata.ContractType == "" &&
		metadata.TotalValue == "" && metadata.EffectiveDate == "" {
		return nil
	}

	log.Printf("[Metadata] Auto-extracted: client=%q, type=%q, value=%q, effective=%q",
		metadata.ClientName, metadata.ContractType, metadata.TotalValue, metadata.EffectiveDate)

	return metadata
}

// extractField tries to extract a value following any of the given labels
func extractField(text string, labels []string) string {
	lowerText := strings.ToLower(text)

	for _, label := range labels {
		idx := strings.Index(lowerText, label)
		if idx == -1 {
			continue
		}

		// Find the value after the label
		start := idx + len(label)
		if start >= len(text) {
			continue
		}

		// Skip whitespace
		for start < len(text) && (text[start] == ' ' || text[start] == '\t') {
			start++
		}

		// Find end of value (newline, period followed by space, or next label-like pattern)
		end := start
		for end < len(text) {
			ch := text[end]
			// Stop at newline
			if ch == '\n' || ch == '\r' {
				break
			}
			// Stop at period followed by space (end of sentence)
			if ch == '.' && end+1 < len(text) && text[end+1] == ' ' {
				break
			}
			// Stop at comma followed by space followed by capital letter (likely new field)
			if ch == ',' && end+2 < len(text) && text[end+1] == ' ' && text[end+2] >= 'A' && text[end+2] <= 'Z' {
				break
			}
			end++
		}

		value := strings.TrimSpace(text[start:end])
		// Clean up trailing punctuation
		value = strings.TrimRight(value, ".,;:")

		if value != "" && len(value) < 200 { // Sanity check on length
			return value
		}
	}

	return ""
}

// buildCitationFromResponse creates a citation from LLM response
// Uses hash-first matching for reliable document identification
func buildCitationFromResponse(llmCitation *llm.Citation, docs []agreement.Document) *agreement.Citation {
	if llmCitation == nil {
		return nil
	}

	citation := &agreement.Citation{
		Excerpt:    llmCitation.Excerpt,
		PageNumber: llmCitation.PageNumber,
		Verified:   false,
	}

	// Debug: Log what the LLM returned
	log.Printf("[Citation] LLM returned: name=%q, hash=%q, page=%d",
		llmCitation.DocumentName, llmCitation.DocumentHash, llmCitation.PageNumber)

	// Debug: Log available documents
	for _, doc := range docs {
		shortHash := ""
		if len(doc.SHA256) >= 16 {
			shortHash = doc.SHA256[:16]
		}
		log.Printf("[Citation] Available doc: id=%q, name=%q, hash_prefix=%q",
			doc.ID, doc.Filename, shortHash)
	}

	var matchedDoc *agreement.Document

	// Strategy 1: Match by hash (most reliable)
	if llmCitation.DocumentHash != "" {
		for i := range docs {
			if strings.HasPrefix(docs[i].SHA256, llmCitation.DocumentHash) {
				matchedDoc = &docs[i]
				citation.DocumentID = docs[i].ID
				log.Printf("[Citation] Matched by hash: %s -> %s", llmCitation.DocumentHash, docs[i].ID)
				break
			}
		}
	}

	// Strategy 2: Match by filename (fallback)
	if citation.DocumentID == "" && llmCitation.DocumentName != "" {
		for i := range docs {
			if docs[i].Filename == llmCitation.DocumentName {
				matchedDoc = &docs[i]
				citation.DocumentID = docs[i].ID
				log.Printf("[Citation] Matched by filename: %s -> %s", llmCitation.DocumentName, docs[i].ID)
				break
			}
		}
	}

	// Strategy 3: Use first document (last resort, with warning)
	if citation.DocumentID == "" && len(docs) > 0 {
		log.Printf("WARN: Citation could not be matched to document (name=%q, hash=%q), using first document %s",
			llmCitation.DocumentName, llmCitation.DocumentHash, docs[0].ID)
		matchedDoc = &docs[0]
		citation.DocumentID = docs[0].ID
	}

	// Verify excerpt against page text if document was found
	if matchedDoc != nil && llmCitation.PageNumber > 0 && llmCitation.PageNumber <= len(matchedDoc.Pages) {
		pageText := matchedDoc.Pages[llmCitation.PageNumber-1].Text
		if llmCitation.Excerpt != "" && pageText != "" {
			citation.Verified = VerifyExcerpt(llmCitation.Excerpt, pageText)
		}
	}

	log.Printf("[Citation] Final result: document_id=%q, page=%d, verified=%v",
		citation.DocumentID, citation.PageNumber, citation.Verified)

	return citation
}
