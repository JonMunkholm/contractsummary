# ContractSummary

A self-contained desktop tool for revenue accountants to analyze SaaS agreements, MSAs, POs, and related documents against ASC 606 revenue recognition criteria.

## Overview

ContractSummary accepts multiple related PDF documents (one "agreement"), sends them directly to Claude on Vertex AI using native PDF support, analyzes against a configurable checklist, presents results in a dual-view review interface, and exports to Excel and PDF.

**Simple architecture:** PDFs go directly to Claude - no text extraction, no OCR preprocessing. Claude's native PDF capabilities handle the document understanding.

### Screenshots

**Analysis Results** - Review AI-extracted findings with confidence levels and filtering:

![Results Table](docs/screenshots/04-results-table.png)

**Detail View** - Side-by-side PDF viewer with review controls:

![Detail Review](docs/screenshots/05-detail-review.png)

### Key Features

- **Single binary distribution** - No installation, no dependencies, just run
- **Configuration-driven** - Templates define what to extract, not code
- **Team isolation** - Each team maintains their own config/templates
- **Human-in-the-loop** - AI assists, accountant confirms
- **No persistence** - Session-based only, no data saved between sessions

## Quick Start

### Prerequisites

- Go 1.24+
- Node.js 18+
- Google Cloud project with Vertex AI enabled
- Claude model access on Vertex AI (Claude Sonnet 4 recommended)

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

Copy the example config and configure Vertex AI:

```bash
cp config.example.json config.json
```

Edit `config.json`:

```json
{
  "vertex_project": "YOUR_GCP_PROJECT_ID",
  "vertex_region": "us-east5",
  "credentials_file": "your-service-account-key.json",

  "anthropic_api_key": "",
  "openai_api_key": "",

  "model": "claude-sonnet-4-20250514",
  "vertex_model": "claude-sonnet-4@20250514",
  "openai_model": "gpt-4o",

  "default_template": "revenue-asc606",
  "max_upload_mb": 100,
  "max_pages_total": 500
}
```

**LLM Provider Cascade:** The app uses the first available provider:

| Priority | Provider | Config Required | Native PDF |
|----------|----------|-----------------|------------|
| 1 | Vertex AI (Claude) | `vertex_project` + `credentials_file` | ✅ |
| 2 | Anthropic API (Claude) | `anthropic_api_key` | ✅ |
| 3 | OpenAI API (GPT) | `openai_api_key` | ✅ |

**Vertex AI Setup (recommended for enterprise):**

1. Create a service account in GCP Console (IAM & Admin → Service Accounts)
2. Grant it the "Vertex AI User" role
3. Create and download a JSON key
4. Set `credentials_file` in config.json to the key filename
5. Place the key file in the same directory as the binary

**Anthropic API Setup (simplest for testing):**

1. Get an API key from https://console.anthropic.com
2. Set `anthropic_api_key` in config.json

**OpenAI API Setup (alternative):**

1. Get an API key from https://platform.openai.com
2. Set `openai_api_key` in config.json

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
│   ├── pdf/                 # PDF utilities (pdfcpu - optional fallback)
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
| Backend | Go 1.24 | Single binary compilation, embed package |
| Frontend | Vue 3 + Vite | Lightweight SPA, embedded in binary |
| LLM | Claude on Vertex AI | Native PDF support for direct contract analysis |
| PDF Viewing | PDF.js | In-browser PDF rendering for review |
| HTTP Router | chi | Lightweight, idiomatic Go router |
| Excel Export | excelize | Native Go Excel file generation |
| Report Export | HTML | Print-optimized HTML reports (print to PDF from browser) |

## Implementation Status

### Phase 1: Core Setup & PDF Handling ✅

- [x] Go module and project structure
- [x] Config and template loaders
- [x] PDF upload and storage
- [x] HTTP server with API endpoints
- [x] Vue frontend with drag-and-drop upload
- [x] Single binary with embedded frontend

### Phase 2: LLM Integration & Analysis ✅

- [x] LLM client interface with provider abstraction
- [x] Claude on Vertex AI with native PDF support
- [x] Analysis orchestrator with progress callbacks
- [x] API endpoints: `/api/analyze`, `/api/status`
- [x] Frontend progress indicator and results display
- [x] Simplified architecture (PDFs sent directly to Claude)

### Phase 3: Review Interface ✅

- [x] TableView with filtering (status, confidence, section) and sorting
- [x] DetailView with side-by-side PDF viewer and review controls
- [x] PDF.js integration for in-browser document viewing
- [x] Citation click-to-navigate to source page
- [x] Confirm/Override status controls with notes field
- [x] Keyboard navigation (Arrow keys, Escape)
- [x] API endpoints: `/api/pdf/{docID}`, `/api/review/update`, `/api/metadata/update`

**Current capability:** Upload PDFs → analyze → review in table/detail views → view PDF citations → confirm/override with notes → add contract metadata → export to Excel or PDF

### Phase 4: Export ✅

- [x] Excel generation with excelize (5-sheet workbook):
  - Document Inventory sheet
  - Agreement Overview sheet
  - ASC 606 Assessment sheet (5-step model summary)
  - Checklist Details sheet (all items with answers)
  - Flags & Open Items sheet (items requiring attention)
- [x] HTML report generation (print-optimized, form-style layout):
  - ASC 606 5-step model structure with sub-sections
  - Deal Header with business context
  - Standardized result indicators (Found/Not found/Ambiguous/Flag)
  - Flagged Items and Open Questions section
  - Print-to-PDF from browser
- [x] Export API endpoints: `/api/export/excel`, `/api/export/html` (HTML report)
- [x] Frontend export controls with blob download
- [x] Contract metadata form (client, dates, value, workflow tracking)
- [x] Professional styling with section headers and color-coded status

### Phase 5: Polish & Testing ✅

- [x] Structured API error handling with retry support
- [x] Frontend ErrorMessage component with dismiss/retry
- [x] Loading states and unsaved changes warning
- [x] Cross-platform build script (Linux, macOS, Windows)
- [x] Version flag (`-version`)
- [x] User documentation (docs/USER_GUIDE.md)
- [x] Template documentation (docs/TEMPLATE_GUIDE.md)
- [x] Smoke test script

### Phase 6: Performance Optimization ✅

- [x] Parallel section processing with configurable concurrency (default: 5 workers)
- [x] Batch API calls - all items in a section sent in single request
- [x] ~20x performance improvement (97 sequential calls → 19 parallel batches)
- [x] Graceful fallback to sequential processing when needed

**MVP Complete!** Production-ready for distribution.

## Templates

Templates define what to extract from contracts. The default template (`revenue-asc606.json`) provides comprehensive ASC 606 coverage with 20 sections and 106 checklist items:

0. **Document Inventory** - Document list, missing documents, precedence hierarchy
1. **Contract Validity** - Approval, commitment, rights identification
2. **Contract Combination & Modifications** - Related arrangements, amendments
3. **Performance Obligations** - Distinct goods/services, series guidance
4. **Transaction Price** - Variable consideration, constraints, allocation
5. **Revenue Recognition Timing** - Point-in-time vs. over time criteria
6. **Contract Costs** - Incremental costs, fulfillment costs
7. **Licensing & IP** - License types, royalties, renewals
8. **Principal vs Agent** - Control indicators, gross vs net
9. **Bill-and-Hold** - Substantive reasons, custody, delivery
10. **Warranties** - Service-type vs assurance warranties
11. **Customer Options** - Material rights, loyalty programs
12. **Non-Cash Consideration** - Fair value measurement
13. **Breakage & Prepayments** - Unused rights, gift cards
14. **Significant Financing** - Time value adjustments
15. **Returns & Refunds** - Variable consideration, constraints
16. **Consignment** - Control transfer indicators
17. **Presentation & Disclosure** - Contract assets/liabilities
18. **Transition & Adoption** - Method selection, adjustments
19. **Emerging Issues** - Crypto, subscriptions, usage-based

Teams can create custom templates for different purposes (lease accounting, procurement review, etc.).

## Team Isolation Model

Each team maintains their own deployment:

```
📁 Revenue Accounting/
   ├── contractsummary.exe
   ├── config.json              ← Team's GCP project
   ├── service-account-key.json ← Team's credentials
   └── templates/
       └── revenue-asc606.json

📁 Lease Accounting/
   ├── contractsummary.exe      ← Same binary
   ├── config.json              ← Different GCP project
   ├── service-account-key.json ← Different credentials
   └── templates/
       └── leases-asc842.json
```

Benefits:
- Billing tracked per team (separate GCP projects)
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
