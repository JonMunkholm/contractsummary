package server

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jonmunkholm/contractsummary/internal/agreement"
	"github.com/jonmunkholm/contractsummary/internal/export"
	"github.com/jonmunkholm/contractsummary/internal/pdf"
)

// validUserStatuses defines the allowed values for user_status
var validUserStatuses = map[string]bool{
	string(agreement.UserStatusPending):    true,
	string(agreement.UserStatusConfirmed):  true,
	string(agreement.UserStatusOverridden): true,
	string(agreement.UserStatusFlagged):    true,
}

// isValidUserStatus checks if the provided status is valid
func isValidUserStatus(status string) bool {
	return validUserStatuses[status]
}

// UploadResponse contains the response after uploading files
type UploadResponse struct {
	Success   bool           `json:"success"`
	Message   string         `json:"message"`
	Documents []DocumentInfo `json:"documents,omitempty"`
	Errors    []string       `json:"errors,omitempty"`
}

// DocumentInfo provides info about an uploaded document
type DocumentInfo struct {
	ID         string `json:"id"`
	Filename   string `json:"filename"`
	PageCount  int    `json:"page_count"`
	TextLength int    `json:"text_length"`
}

func (s *Server) handleUpload(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	if err := r.ParseMultipartForm(32 << 20); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(UploadResponse{
			Success: false,
			Message: "Failed to parse form data",
			Errors:  []string{err.Error()},
		})
		return
	}

	files := r.MultipartForm.File["files"]
	if len(files) == 0 {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(UploadResponse{
			Success: false,
			Message: "No files uploaded",
		})
		return
	}

	// Check memory guardrails
	existingDocs := s.GetDocuments()
	currentPages := 0
	for _, doc := range existingDocs {
		currentPages += doc.PageCount
	}

	// Calculate max upload size from config (default 100MB if not set)
	maxUploadBytes := int64(32 << 20) // 32MB default
	if s.config != nil && s.config.MaxUploadMB > 0 {
		maxUploadBytes = int64(s.config.MaxUploadMB) << 20
	}

	// Check total size of files being uploaded
	var totalSize int64
	for _, fh := range files {
		totalSize += fh.Size
	}
	if totalSize > maxUploadBytes {
		w.WriteHeader(http.StatusRequestEntityTooLarge)
		json.NewEncoder(w).Encode(UploadResponse{
			Success: false,
			Message: fmt.Sprintf("Total upload size (%d MB) exceeds limit (%d MB)",
				totalSize>>20, maxUploadBytes>>20),
		})
		return
	}

	extractor := pdf.NewPdfcpuExtractor()
	var documents []DocumentInfo
	var errors []string

	// Get current document count for ID generation
	docNum := len(existingDocs)

	// Get max pages config (default 500 if not set)
	maxPagesTotal := 500
	if s.config != nil && s.config.MaxPagesTotal > 0 {
		maxPagesTotal = s.config.MaxPagesTotal
	}

	for _, fileHeader := range files {
		// Process each file in a closure to ensure immediate cleanup
		doc, errMsg := func() (*agreement.Document, string) {
			file, err := fileHeader.Open()
			if err != nil {
				return nil, fmt.Sprintf("%s: failed to open", fileHeader.Filename)
			}
			defer file.Close() // Closes immediately when closure returns

			data, err := io.ReadAll(file)
			if err != nil {
				return nil, fmt.Sprintf("%s: failed to read", fileHeader.Filename)
			}

			result, err := extractor.Extract(data)
			if err != nil {
				return nil, fmt.Sprintf("%s: %v", fileHeader.Filename, err)
			}

			// Compute SHA-256 hash for auditability
			hash := sha256.Sum256(data)
			hashStr := hex.EncodeToString(hash[:])

			// Convert pdf.PageText to agreement.PageText
			pages := make([]agreement.PageText, len(result.Pages))
			for i, p := range result.Pages {
				pages[i] = agreement.PageText{
					Number: p.Number,
					Text:   p.Text,
					Source: agreement.TextSource(p.Source),
				}
			}

			docNum++
			return &agreement.Document{
				ID:            fmt.Sprintf("doc-%d", docNum),
				Filename:      fileHeader.Filename,
				Type:          agreement.DocTypeOther,
				ExtractedText: result.Text,
				PageCount:     result.PageCount,
				SHA256:        hashStr,
				Pages:         pages,
				RawPDF:        data,
			}, ""
		}()

		if errMsg != "" {
			errors = append(errors, errMsg)
			continue
		}

		// Check page limit
		if currentPages+doc.PageCount > maxPagesTotal {
			errors = append(errors, fmt.Sprintf("%s: would exceed page limit (%d pages total, limit is %d)",
				doc.Filename, currentPages+doc.PageCount, maxPagesTotal))
			continue
		}
		currentPages += doc.PageCount

		docInfo := DocumentInfo{
			ID:         doc.ID,
			Filename:   doc.Filename,
			PageCount:  doc.PageCount,
			TextLength: len(doc.ExtractedText),
		}

		// Store document in server's in-memory store
		s.AddDocument(*doc)

		documents = append(documents, docInfo)
	}

	success := len(documents) > 0
	message := fmt.Sprintf("Processed %d of %d files", len(documents), len(files))

	if !success {
		w.WriteHeader(http.StatusBadRequest)
	}

	json.NewEncoder(w).Encode(UploadResponse{
		Success:   success,
		Message:   message,
		Documents: documents,
		Errors:    errors,
	})
}

// AnalyzeResponse contains the response from analysis
type AnalyzeResponse struct {
	Success  bool                      `json:"success"`
	Message  string                    `json:"message"`
	Analysis *agreement.AnalysisResult `json:"analysis,omitempty"`
}

func (s *Server) handleAnalyze(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	// Check if orchestrator is available
	if s.orchestrator == nil {
		w.WriteHeader(http.StatusServiceUnavailable)
		json.NewEncoder(w).Encode(AnalyzeResponse{
			Success: false,
			Message: "Analysis not available - no LLM provider configured (check config.json)",
		})
		return
	}

	// Check if template is loaded
	if s.template == nil {
		w.WriteHeader(http.StatusServiceUnavailable)
		json.NewEncoder(w).Encode(AnalyzeResponse{
			Success: false,
			Message: "Analysis not available - no template loaded",
		})
		return
	}

	// Get uploaded documents
	docs := s.GetDocuments()
	if len(docs) == 0 {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(AnalyzeResponse{
			Success: false,
			Message: "No documents uploaded - please upload PDFs first",
		})
		return
	}

	// Create agreement from documents
	agr := &agreement.Agreement{
		ID:        fmt.Sprintf("agreement-%d", time.Now().Unix()),
		Name:      "Contract Analysis",
		CreatedAt: time.Now(),
		Status:    agreement.StatusProcessing,
		Documents: docs,
	}

	// Run analysis with timeout
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Minute)
	defer cancel()

	result, err := s.orchestrator.Analyze(ctx, agr, s.template, nil)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(AnalyzeResponse{
			Success: false,
			Message: fmt.Sprintf("Analysis failed: %v", err),
		})
		return
	}

	// Store analysis result
	s.mu.Lock()
	s.analysis = result
	s.mu.Unlock()

	// Build response message reflecting partial failure status
	message := "Analysis complete"
	if result.PartialFailure {
		message = fmt.Sprintf("Analysis complete with partial failures (%d sections affected)",
			len(result.FailedSections))
	}

	json.NewEncoder(w).Encode(AnalyzeResponse{
		Success:  true,
		Message:  message,
		Analysis: result,
	})
}

// StatusResponse contains the current session status
type StatusResponse struct {
	DocumentCount  int                       `json:"document_count"`
	Documents      []DocumentInfo            `json:"documents"`
	HasAnalysis    bool                      `json:"has_analysis"`
	Analysis       *agreement.AnalysisResult `json:"analysis,omitempty"`
	TemplateLoaded bool                      `json:"template_loaded"`
	TemplateName   string                    `json:"template_name,omitempty"`
	APIConfigured  bool                      `json:"api_configured"`
}

func (s *Server) handleStatus(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	// Hold lock through entire operation to prevent race with session reset
	s.mu.RLock()
	defer s.mu.RUnlock()

	// Copy document info (without raw PDF data) under lock
	docInfos := make([]DocumentInfo, len(s.documents))
	for i, doc := range s.documents {
		docInfos[i] = DocumentInfo{
			ID:         doc.ID,
			Filename:   doc.Filename,
			PageCount:  doc.PageCount,
			TextLength: len(doc.ExtractedText),
		}
	}

	resp := StatusResponse{
		DocumentCount:  len(s.documents),
		Documents:      docInfos,
		HasAnalysis:    s.analysis != nil,
		Analysis:       s.analysis,
		TemplateLoaded: s.template != nil,
		APIConfigured:  s.orchestrator != nil,
	}

	if s.template != nil {
		resp.TemplateName = s.template.Name
	}

	json.NewEncoder(w).Encode(resp)
}

// UpdateReviewRequest contains the data to update a review item
type UpdateReviewRequest struct {
	SectionID    string `json:"section_id"`
	ItemID       string `json:"item_id"`
	UserStatus   string `json:"user_status"`
	UserOverride string `json:"user_override"`
	UserNotes    string `json:"user_notes"`
}

// UpdateReviewResponse contains the result of updating a review
type UpdateReviewResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
}

func (s *Server) handleUpdateReview(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	var req UpdateReviewRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(UpdateReviewResponse{
			Success: false,
			Message: "Invalid request body",
		})
		return
	}

	// Validate user_status
	if !isValidUserStatus(req.UserStatus) {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(UpdateReviewResponse{
			Success: false,
			Message: fmt.Sprintf("Invalid status '%s'. Must be one of: pending, confirmed, overridden, flagged", req.UserStatus),
		})
		return
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	if s.analysis == nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(UpdateReviewResponse{
			Success: false,
			Message: "No analysis to update",
		})
		return
	}

	// Find and update the item
	found := false
	for i := range s.analysis.Sections {
		if s.analysis.Sections[i].ID == req.SectionID {
			for j := range s.analysis.Sections[i].Items {
				if s.analysis.Sections[i].Items[j].ID == req.ItemID {
					s.analysis.Sections[i].Items[j].UserStatus = agreement.UserStatus(req.UserStatus)
					s.analysis.Sections[i].Items[j].UserOverride = req.UserOverride
					s.analysis.Sections[i].Items[j].UserNotes = req.UserNotes
					found = true
					break
				}
			}
		}
	}

	if !found {
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(UpdateReviewResponse{
			Success: false,
			Message: "Item not found",
		})
		return
	}

	json.NewEncoder(w).Encode(UpdateReviewResponse{
		Success: true,
		Message: "Review updated",
	})
}

// UpdateMetadataRequest contains the contract metadata to update
type UpdateMetadataRequest struct {
	ClientName    string `json:"client_name"`
	ContractTitle string `json:"contract_title"`
	ContractType  string `json:"contract_type"`
	EffectiveDate string `json:"effective_date"`
	TermStart     string `json:"term_start"`
	TermEnd       string `json:"term_end"`
	TotalValue    string `json:"total_value"`
	Currency      string `json:"currency"`
	PreparedBy    string `json:"prepared_by"`
	PreparedDate  string `json:"prepared_date"`
	ReviewedBy    string `json:"reviewed_by"`
	ReviewedDate  string `json:"reviewed_date"`
	Notes         string `json:"notes"`
}

// UpdateMetadataResponse contains the result of updating metadata
type UpdateMetadataResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
}

// handleUpdateMetadata updates the contract metadata
func (s *Server) handleUpdateMetadata(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	var req UpdateMetadataRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(UpdateMetadataResponse{
			Success: false,
			Message: "Invalid request body",
		})
		return
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	if s.analysis == nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(UpdateMetadataResponse{
			Success: false,
			Message: "No analysis to update",
		})
		return
	}

	// Initialize metadata if nil
	if s.analysis.Metadata == nil {
		s.analysis.Metadata = &agreement.ContractMetadata{}
	}

	// Update all metadata fields
	s.analysis.Metadata.ClientName = req.ClientName
	s.analysis.Metadata.ContractTitle = req.ContractTitle
	s.analysis.Metadata.ContractType = req.ContractType
	s.analysis.Metadata.EffectiveDate = req.EffectiveDate
	s.analysis.Metadata.TermStart = req.TermStart
	s.analysis.Metadata.TermEnd = req.TermEnd
	s.analysis.Metadata.TotalValue = req.TotalValue
	s.analysis.Metadata.Currency = req.Currency
	s.analysis.Metadata.PreparedBy = req.PreparedBy
	s.analysis.Metadata.PreparedDate = req.PreparedDate
	s.analysis.Metadata.ReviewedBy = req.ReviewedBy
	s.analysis.Metadata.ReviewedDate = req.ReviewedDate
	s.analysis.Metadata.Notes = req.Notes

	json.NewEncoder(w).Encode(UpdateMetadataResponse{
		Success: true,
		Message: "Metadata updated",
	})
}

// handlePDF serves the raw PDF for a given document ID
func (s *Server) handlePDF(w http.ResponseWriter, r *http.Request) {
	docID := chi.URLParam(r, "docID")

	// Find document
	docs := s.GetDocuments()
	var doc *agreement.Document
	for i := range docs {
		if docs[i].ID == docID {
			doc = &docs[i]
			break
		}
	}

	if doc == nil {
		WriteNotFound(w, "Document not found", fmt.Sprintf("No document with ID: %s", docID))
		return
	}

	if len(doc.RawPDF) == 0 {
		WriteNotFound(w, "PDF data not available", "Document exists but has no PDF data")
		return
	}

	// Return the raw PDF for frontend PDF.js to render
	w.Header().Set("Content-Type", "application/pdf")
	w.Header().Set("Content-Disposition", fmt.Sprintf("inline; filename=\"%s\"", doc.Filename))
	w.Header().Set("Content-Length", fmt.Sprintf("%d", len(doc.RawPDF)))
	w.Write(doc.RawPDF)
}

// handleExportExcel exports analysis results as Excel file
// Accepts query params: status, confidence, section for filtering
func (s *Server) handleExportExcel(w http.ResponseWriter, r *http.Request) {
	// Hold read lock through entire operation to prevent race with session reset
	s.mu.RLock()
	defer s.mu.RUnlock()

	if s.analysis == nil {
		WriteBadRequest(w, "No analysis to export", "Run analysis before exporting")
		return
	}

	// Parse filter parameters
	filter := export.ExportFilter{
		Status:     r.URL.Query().Get("status"),
		Confidence: r.URL.Query().Get("confidence"),
		SectionID:  r.URL.Query().Get("section"),
	}

	exporter := export.NewExcelExporter()
	data, err := exporter.ExportFiltered(s.analysis, s.documents, filter)
	if err != nil {
		WriteServiceError(w, "Excel export failed", err.Error())
		return
	}

	filename := fmt.Sprintf("contract-analysis-%s.xlsx", time.Now().Format("2006-01-02"))
	w.Header().Set("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=\"%s\"", filename))
	w.Header().Set("Content-Length", fmt.Sprintf("%d", len(data)))
	w.Write(data)
}

// handleExportHTML exports analysis results as HTML report
// Accepts query params: status, confidence, section for filtering
func (s *Server) handleExportHTML(w http.ResponseWriter, r *http.Request) {
	// Hold read lock through entire operation to prevent race with session reset
	s.mu.RLock()
	defer s.mu.RUnlock()

	if s.analysis == nil {
		WriteBadRequest(w, "No analysis to export", "Run analysis before exporting")
		return
	}

	// Parse filter parameters
	filter := export.ExportFilter{
		Status:     r.URL.Query().Get("status"),
		Confidence: r.URL.Query().Get("confidence"),
		SectionID:  r.URL.Query().Get("section"),
	}

	exporter := export.NewHTMLExporter()
	data, err := exporter.ExportFiltered(s.analysis, s.documents, filter)
	if err != nil {
		WriteServiceError(w, "HTML export failed", err.Error())
		return
	}

	filename := fmt.Sprintf("contract-summary-%s.html", time.Now().Format("2006-01-02"))
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=\"%s\"", filename))
	w.Header().Set("Content-Length", fmt.Sprintf("%d", len(data)))
	w.Write(data)
}

// handleExportPDFDeprecated is a deprecated alias for handleExportHTML
// Deprecated: Use /api/export/html instead. This endpoint returns HTML, not PDF.
func (s *Server) handleExportPDFDeprecated(w http.ResponseWriter, r *http.Request) {
	log.Printf("DEPRECATED: /api/export/pdf endpoint called - use /api/export/html instead (returns HTML, not PDF)")
	s.handleExportHTML(w, r)
}

// SessionResetResponse contains the result of resetting the session
type SessionResetResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
}

// handleSessionReset clears all documents and analysis from the current session
func (s *Server) handleSessionReset(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	s.ClearSession()

	json.NewEncoder(w).Encode(SessionResetResponse{
		Success: true,
		Message: "Session cleared successfully",
	})
}
