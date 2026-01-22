package server

import (
	"encoding/json"
	"net/http"
)

// APIError represents a structured API error response
type APIError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Details string `json:"details,omitempty"`
}

// Common error codes
const (
	ErrCodeBadRequest     = "BAD_REQUEST"
	ErrCodeNotFound       = "NOT_FOUND"
	ErrCodeServiceError   = "SERVICE_ERROR"
	ErrCodeValidation     = "VALIDATION_ERROR"
	ErrCodeAnalysisFailed = "ANALYSIS_FAILED"
	ErrCodeNoData         = "NO_DATA"
)

// WriteError writes a structured error response
func WriteError(w http.ResponseWriter, status int, code, message, details string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(APIError{
		Code:    code,
		Message: message,
		Details: details,
	})
}

// WriteBadRequest writes a 400 Bad Request error
func WriteBadRequest(w http.ResponseWriter, message, details string) {
	WriteError(w, http.StatusBadRequest, ErrCodeBadRequest, message, details)
}

// WriteNotFound writes a 404 Not Found error
func WriteNotFound(w http.ResponseWriter, message, details string) {
	WriteError(w, http.StatusNotFound, ErrCodeNotFound, message, details)
}

// WriteServiceError writes a 500 Internal Server Error
func WriteServiceError(w http.ResponseWriter, message, details string) {
	WriteError(w, http.StatusInternalServerError, ErrCodeServiceError, message, details)
}

// WriteServiceUnavailable writes a 503 Service Unavailable error
func WriteServiceUnavailable(w http.ResponseWriter, message, details string) {
	WriteError(w, http.StatusServiceUnavailable, ErrCodeServiceError, message, details)
}
