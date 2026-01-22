package server

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jonmunkholm/contractsummary/internal/agreement"
	"github.com/jonmunkholm/contractsummary/internal/export"
	"github.com/jonmunkholm/contractsummary/internal/pdf"
)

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

	extractor := pdf.NewPdfcpuExtractor()
	var documents []DocumentInfo
	var errors []string

	// Get current document count for ID generation
	existingDocs := s.GetDocuments()
	docNum := len(existingDocs)

	for _, fileHeader := range files {
		file, err := fileHeader.Open()
		if err != nil {
			errors = append(errors, fmt.Sprintf("%s: failed to open", fileHeader.Filename))
			continue
		}
		defer file.Close()

		data, err := io.ReadAll(file)
		if err != nil {
			errors = append(errors, fmt.Sprintf("%s: failed to read", fileHeader.Filename))
			continue
		}

		result, err := extractor.Extract(data)
		if err != nil {
			errors = append(errors, fmt.Sprintf("%s: %v", fileHeader.Filename, err))
			continue
		}

		docNum++
		doc := agreement.Document{
			ID:            fmt.Sprintf("doc-%d", docNum),
			Filename:      fileHeader.Filename,
			Type:          agreement.DocTypeOther,
			ExtractedText: result.Text,
			PageCount:     result.PageCount,
			RawPDF:        data,
		}

		// Store document in server's in-memory store
		s.AddDocument(doc)

		documents = append(documents, DocumentInfo{
			ID:         doc.ID,
			Filename:   doc.Filename,
			PageCount:  result.PageCount,
			TextLength: len(result.Text),
		})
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
			Message: "Analysis not available - no API key configured",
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

	json.NewEncoder(w).Encode(AnalyzeResponse{
		Success:  true,
		Message:  "Analysis complete",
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

	docs := s.GetDocuments()
	docInfos := make([]DocumentInfo, len(docs))
	for i, doc := range docs {
		docInfos[i] = DocumentInfo{
			ID:         doc.ID,
			Filename:   doc.Filename,
			PageCount:  doc.PageCount,
			TextLength: len(doc.ExtractedText),
		}
	}

	s.mu.RLock()
	analysis := s.analysis
	s.mu.RUnlock()

	resp := StatusResponse{
		DocumentCount:  len(docs),
		Documents:      docInfos,
		HasAnalysis:    analysis != nil,
		Analysis:       analysis,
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
func (s *Server) handleExportExcel(w http.ResponseWriter, r *http.Request) {
	s.mu.RLock()
	analysis := s.analysis
	docs := s.documents
	s.mu.RUnlock()

	if analysis == nil {
		WriteBadRequest(w, "No analysis to export", "Run analysis before exporting")
		return
	}

	exporter := export.NewExcelExporter()
	data, err := exporter.Export(analysis, docs)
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

// handleExportPDF exports analysis results as PDF report
func (s *Server) handleExportPDF(w http.ResponseWriter, r *http.Request) {
	s.mu.RLock()
	analysis := s.analysis
	docs := s.documents
	s.mu.RUnlock()

	if analysis == nil {
		WriteBadRequest(w, "No analysis to export", "Run analysis before exporting")
		return
	}

	exporter := export.NewPDFExporter()
	data, err := exporter.Export(analysis, docs)
	if err != nil {
		WriteServiceError(w, "PDF export failed", err.Error())
		return
	}

	filename := fmt.Sprintf("contract-analysis-%s.pdf", time.Now().Format("2006-01-02"))
	w.Header().Set("Content-Type", "application/pdf")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=\"%s\"", filename))
	w.Header().Set("Content-Length", fmt.Sprintf("%d", len(data)))
	w.Write(data)
}
