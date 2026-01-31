package server

import (
	"encoding/json"
	"log"
	"net/http"
	"net/http/pprof"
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

// initLLMClient initializes an LLM client using cascading provider logic:
// Vertex AI -> Anthropic API -> OpenAI API -> nil
func initLLMClient(cfg *config.Config) (llm.Client, string) {
	provider := cfg.GetProvider()
	model := cfg.GetModelForProvider(provider)

	switch provider {
	case config.ProviderVertexAI:
		client, err := llm.NewClaudeClient(cfg.VertexProject, cfg.VertexRegion, model, cfg.CredentialsFile)
		if err != nil {
			log.Printf("Warning: Failed to initialize Vertex AI client: %v", err)
			// Try fallback to Anthropic
			if cfg.AnthropicAPIKey != "" {
				return initAnthropicClient(cfg)
			}
			if cfg.OpenAIAPIKey != "" {
				return initOpenAIClient(cfg)
			}
			return nil, ""
		}
		return client, "Vertex AI (Claude) - " + model

	case config.ProviderAnthropic:
		return initAnthropicClient(cfg)

	case config.ProviderOpenAI:
		return initOpenAIClient(cfg)

	default:
		return nil, ""
	}
}

func initAnthropicClient(cfg *config.Config) (llm.Client, string) {
	model := cfg.GetModelForProvider(config.ProviderAnthropic)
	client, err := llm.NewAnthropicClient(cfg.AnthropicAPIKey, model)
	if err != nil {
		log.Printf("Warning: Failed to initialize Anthropic client: %v", err)
		// Try fallback to OpenAI
		if cfg.OpenAIAPIKey != "" {
			return initOpenAIClient(cfg)
		}
		return nil, ""
	}
	return client, "Anthropic API (Claude) - " + model
}

func initOpenAIClient(cfg *config.Config) (llm.Client, string) {
	model := cfg.GetModelForProvider(config.ProviderOpenAI)
	client, err := llm.NewOpenAIClient(cfg.OpenAIAPIKey, model)
	if err != nil {
		log.Printf("Warning: Failed to initialize OpenAI client: %v", err)
		return nil, ""
	}
	return client, "OpenAI API - " + model
}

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
		// Restrict to localhost only for security (single-user desktop app)
		AllowedOrigins:   []string{"http://localhost:*", "http://127.0.0.1:*"},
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

	// Initialize LLM client using cascading provider logic:
	// Vertex AI -> Anthropic API -> OpenAI API -> error
	if cfg != nil {
		client, providerName := initLLMClient(cfg)
		if client != nil {
			s.orchestrator = analysis.New(client)
			log.Printf("LLM provider initialized: %s", providerName)
		} else {
			log.Println("Warning: No LLM provider configured - analysis will not be available")
			log.Println("Configure one of: vertex_project, anthropic_api_key, or openai_api_key in config.json")
		}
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
		r.Post("/metadata/update", s.handleUpdateMetadata)
		r.Get("/export/excel", s.handleExportExcel)
		r.Get("/export/html", s.handleExportHTML)
		r.Get("/export/pdf", s.handleExportPDFDeprecated) // Deprecated: use /export/html
		r.Post("/session/reset", s.handleSessionReset)
	})

	// Optional pprof endpoints for profiling (disabled by default)
	if s.config != nil && s.config.EnableProfiling {
		log.Println("Profiling enabled: /debug/pprof endpoints available")
		s.router.Route("/debug/pprof", func(r chi.Router) {
			r.Get("/", pprof.Index)
			r.Get("/cmdline", pprof.Cmdline)
			r.Get("/profile", pprof.Profile)
			r.Get("/symbol", pprof.Symbol)
			r.Get("/trace", pprof.Trace)
			r.Get("/heap", pprof.Handler("heap").ServeHTTP)
			r.Get("/goroutine", pprof.Handler("goroutine").ServeHTTP)
			r.Get("/allocs", pprof.Handler("allocs").ServeHTTP)
			r.Get("/block", pprof.Handler("block").ServeHTTP)
			r.Get("/mutex", pprof.Handler("mutex").ServeHTTP)
		})
	}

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

// GetDocuments returns a copy of all stored documents (thread-safe)
func (s *Server) GetDocuments() []agreement.Document {
	s.mu.RLock()
	defer s.mu.RUnlock()
	// Return a copy to prevent race conditions from exposing backing slice
	docs := make([]agreement.Document, len(s.documents))
	copy(docs, s.documents)
	return docs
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
