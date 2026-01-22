package server

import (
	"encoding/json"
	"log"
	"net/http"
	"sync"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	"github.com/jonmunkholm/contractsummary/internal/agreement"
	"github.com/jonmunkholm/contractsummary/internal/analysis"
	"github.com/jonmunkholm/contractsummary/internal/config"
	"github.com/jonmunkholm/contractsummary/internal/llm"
	"github.com/jonmunkholm/contractsummary/internal/template"
)

// Server holds the HTTP server configuration
type Server struct {
	addr         string
	router       *chi.Mux
	config       *config.Config
	orchestrator *analysis.Orchestrator
	template     *template.Template

	// In-memory storage for current session
	mu        sync.RWMutex
	documents []agreement.Document
	analysis  *agreement.AnalysisResult
}

// New creates a new Server instance
func New(addr string, cfg *config.Config) *Server {
	r := chi.NewRouter()

	// Middleware
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{"*"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Content-Type"},
		AllowCredentials: false,
		MaxAge:           300,
	}))

	s := &Server{
		addr:      addr,
		router:    r,
		config:    cfg,
		documents: make([]agreement.Document, 0),
	}

	// Initialize LLM client and orchestrator if API key is present
	if cfg != nil && cfg.APIKey != "" {
		llmClient := llm.NewVertexClient(cfg.APIKey, cfg.Model)
		s.orchestrator = analysis.New(llmClient)
		log.Printf("LLM client initialized with model: %s", cfg.Model)
	} else {
		log.Println("Warning: No API key configured - analysis will not be available")
	}

	// Load default template
	if cfg != nil && cfg.DefaultTemplate != "" {
		tmpl, err := template.Load("templates/" + cfg.DefaultTemplate + ".json")
		if err != nil {
			log.Printf("Warning: Could not load template %s: %v", cfg.DefaultTemplate, err)
		} else {
			s.template = tmpl
			log.Printf("Loaded template: %s (%d sections)", tmpl.Name, len(tmpl.Sections))
		}
	}

	s.routes()
	return s
}

func (s *Server) routes() {
	// API routes
	s.router.Route("/api", func(r chi.Router) {
		r.Get("/health", s.handleHealth)
		r.Post("/upload", s.handleUpload)
		r.Post("/analyze", s.handleAnalyze)
		r.Get("/status", s.handleStatus)
		r.Get("/pdf/{docID}", s.handlePDF)
		r.Post("/review/update", s.handleUpdateReview)
		r.Get("/export/excel", s.handleExportExcel)
		r.Get("/export/pdf", s.handleExportPDF)
	})

	// Serve frontend for all other routes
	s.router.Handle("/*", staticHandler())
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}

// Start begins listening for HTTP requests
func (s *Server) Start() error {
	return http.ListenAndServe(s.addr, s.router)
}

// AddDocument adds a document to the in-memory store
func (s *Server) AddDocument(doc agreement.Document) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.documents = append(s.documents, doc)
}

// GetDocuments returns all stored documents
func (s *Server) GetDocuments() []agreement.Document {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.documents
}

// ClearSession clears all stored documents and analysis
func (s *Server) ClearSession() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.documents = make([]agreement.Document, 0)
	s.analysis = nil
}

// SetOrchestrator sets the analysis orchestrator (for testing)
func (s *Server) SetOrchestrator(o *analysis.Orchestrator) {
	s.orchestrator = o
}

// SetTemplate sets the analysis template (for testing)
func (s *Server) SetTemplate(t *template.Template) {
	s.template = t
}
