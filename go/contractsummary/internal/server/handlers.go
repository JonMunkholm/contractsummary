package server

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/jonmunkholm/contractsummary/internal/agreement"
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

	for i, fileHeader := range files {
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

		doc := agreement.Document{
			ID:            fmt.Sprintf("doc-%d", i+1),
			Filename:      fileHeader.Filename,
			Type:          agreement.DocTypeOther,
			ExtractedText: result.Text,
			PageCount:     result.PageCount,
			RawPDF:        data,
		}

		_ = doc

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
