# ContractSummary

A self-contained desktop tool for revenue accountants to analyze SaaS agreements, MSAs, POs, and related documents against ASC 606 revenue recognition criteria.

## Overview

ContractSummary accepts multiple related PDF documents (one "agreement"), uses Vertex AI to extract and analyze against a configurable checklist, presents results in a dual-view review interface, and exports to Excel and PDF.

### Key Features

- **Single binary distribution** - No installation, no dependencies, just run
- **Configuration-driven** - Templates define what to extract, not code
- **Team isolation** - Each team maintains their own config/templates
- **Human-in-the-loop** - AI assists, accountant confirms
- **No persistence** - Session-based only, no data saved between sessions

## Quick Start

### Prerequisites

- Go 1.22+
- Node.js 18+
- Vertex AI API key (for LLM analysis - Phase 2+)

### Build

```bash
./build.sh
```

This compiles the Vue frontend and embeds it into a single Go binary.

### Run

```bash
./contractsummary
```

The browser opens automatically to `http://localhost:8080`.

### Configuration

Copy the example config and add your API key:

```bash
cp config.example.json config.json
```

Edit `config.json`:

```json
{
  "api_key": "YOUR_VERTEX_AI_API_KEY",
  "default_template": "revenue-asc606",
  "output_folder": "./exports",
  "model": "gemini-1.5-pro"
}
```

## Project Structure

```
contractsummary/
├── cmd/contractsummary/     # Application entry point
│   └── main.go
├── internal/
│   ├── agreement/           # Agreement, Document, Analysis types
│   ├── analysis/            # Analysis orchestrator
│   ├── config/              # Config loader
│   ├── export/              # Excel and PDF export (excelize, gofpdf)
│   ├── llm/                 # LLM client interface + Vertex AI impl
│   ├── pdf/                 # PDF text extraction (pdfcpu)
│   ├── server/              # HTTP server + embedded frontend
│   └── template/            # Template loader
├── frontend/                # Vue 3 + Vite
│   ├── src/
│   │   ├── components/
│   │   │   ├── FileUpload.vue
│   │   │   ├── AnalysisProgress.vue
│   │   │   ├── TableView.vue      # Filterable results table
│   │   │   └── DetailView.vue     # Item review with PDF viewer
│   │   ├── composables/
│   │   │   └── usePdfViewer.js    # PDF.js integration
│   │   └── App.vue
│   └── dist/                # Built frontend (copied to internal/server/)
├── templates/
│   └── revenue-asc606.json  # ASC 606 checklist template
├── config.example.json      # Example configuration
└── build.sh                 # Build script
```

## Technology Stack

| Layer | Technology | Purpose |
|-------|------------|---------|
| Backend | Go 1.22 | Single binary compilation, embed package |
| Frontend | Vue 3 + Vite | Lightweight SPA, embedded in binary |
| PDF Parsing | pdfcpu | Native Go PDF text extraction |
| PDF Viewing | PDF.js | In-browser PDF rendering |
| HTTP Router | chi | Lightweight, idiomatic Go router |
| LLM | Vertex AI (Gemini 1.5 Pro) | Long context window for contract analysis |
| Excel Export | excelize | Native Go Excel file generation |
| PDF Export | gofpdf | Native Go PDF report generation |

## Implementation Status

### Phase 1: Core Setup & PDF Processing ✅

- [x] Go module and project structure
- [x] Config and template loaders
- [x] PDF text extraction
- [x] HTTP server with API endpoints
- [x] Vue frontend with drag-and-drop upload
- [x] Single binary with embedded frontend

### Phase 2: LLM Integration & Analysis ✅

- [x] LLM client interface with provider abstraction
- [x] Vertex AI (Gemini 1.5 Pro) implementation
- [x] Analysis orchestrator with progress callbacks
- [x] API endpoints: `/api/analyze`, `/api/status`
- [x] Frontend progress indicator and results display
- [x] End-to-end integration tests

### Phase 3: Review Interface ✅

- [x] TableView with filtering (status, confidence, section) and sorting
- [x] DetailView with side-by-side PDF viewer and review controls
- [x] PDF.js integration for in-browser document viewing
- [x] Citation click-to-navigate to source page
- [x] Confirm/Override status controls with notes field
- [x] Keyboard navigation (Arrow keys, Escape)
- [x] API endpoints: `/api/pdf/{docID}`, `/api/review/update`

**Current capability:** Upload PDFs → analyze → review in table/detail views → view PDF citations → confirm/override with notes → export to Excel or PDF

### Phase 4: Export ✅

- [x] Excel generation with excelize (Summary + Details sheets)
- [x] PDF report generation with gofpdf
- [x] Export API endpoints: `/api/export/excel`, `/api/export/pdf`
- [x] Frontend export controls with blob download

### Phase 5: Polish & Testing ✅

- [x] Structured API error handling with retry support
- [x] Frontend ErrorMessage component with dismiss/retry
- [x] Loading states and unsaved changes warning
- [x] Cross-platform build script (Linux, macOS, Windows)
- [x] Version flag (`-version`)
- [x] User documentation (docs/USER_GUIDE.md)
- [x] Template documentation (docs/TEMPLATE_GUIDE.md)
- [x] Smoke test script

**MVP Complete!** Production-ready for distribution.

## Templates

Templates define what to extract from contracts. The default template (`revenue-asc606.json`) covers ASC 606 revenue recognition:

1. **Contract Identification** - Approval, payment terms, commercial substance
2. **Performance Obligations** - Distinct goods/services, licenses, support
3. **Transaction Price** - Fixed/variable consideration, financing components

Teams can create custom templates for different purposes (lease accounting, procurement review, etc.).

## Team Isolation Model

Each team maintains their own deployment:

```
📁 Revenue Accounting/
   ├── contractsummary.exe
   ├── config.json          ← Team's API key
   └── templates/
       └── revenue-asc606.json

📁 Lease Accounting/
   ├── contractsummary.exe  ← Same binary
   ├── config.json          ← Different API key
   └── templates/
       └── leases-asc842.json
```

Benefits:
- Billing tracked per team (separate API keys)
- Teams own their templates
- Independent rollout and iteration

## Development

### Run frontend in dev mode (with hot reload)

```bash
cd frontend
npm run dev
```

Vite proxies `/api` requests to the Go backend on port 8080.

### Run Go backend only

```bash
go run ./cmd/contractsummary
```

### Run tests

```bash
go test ./...
```

## License

Internal tool - not for distribution.
