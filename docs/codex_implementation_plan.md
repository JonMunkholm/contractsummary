# ContractSummary Implementation Plan (Authoritative Citations + LLM OCR + Filtered Exports)

## Goals
- Authoritative citations with document ID + page number + verbatim excerpt, verified against page text.
- LLM-based OCR for scanned/image-only pages (multimodal) with explicit provenance.
- Retrieval to limit prompt context while considering all documents.
- Two export modes: Export All and Export Current View (filtered), with filter metadata in reports.
- No persistence across sessions; all document content lives in memory only.
- Embedded PDF.js worker (no CDN dependency).

## Non-goals
- Multi-user sessions or authentication.
- Long-term storage of documents, text, or analysis results.
- Full redesign of UI/UX beyond export controls and worker bundling.

## Current State (from code)
- Server is single in-memory session, but frontend “Start New Analysis” does not clear backend state.
- PDF extraction uses pdfcpu; page-level text is produced but discarded (only concatenated text kept).
- LLM analysis uses full concatenated text (all docs) per question.
- Citations are not grounded: LLM is not given page markers and citations always attach to the first document.
- OCR is not present.
- Frontend PDF viewer uses pdfjs worker from CDN.
- Exports include all items and do not track any filter criteria.

## Decisions (approved)
- Keep single-user localhost design.
- Use LLM OCR (multimodal) for scanned pages; mark OCR provenance.
- Retrieval across all docs to limit context.
- Authoritative citations require verbatim excerpts that are validated against page text.
- Two export modes: full and filtered, with export metadata.
- No persistence between sessions.
- Bundle PDF.js worker into the frontend build.

## Workstreams

### 1) Session lifecycle and memory hygiene
**Purpose:** avoid cross-session leakage and manage memory growth.
- Add a backend endpoint to reset session (clear docs + analysis).
- Update UI “Start New Analysis” to call the reset endpoint.
- Consider dropping RawPDF from memory after analysis if PDF viewing is not active, or keep it for viewer only.
- Add explicit memory guardrails (max upload size and max pages per session) if needed.

**Files:**
- `internal/server/server.go`
- `internal/server/handlers.go`
- `frontend/src/App.vue`

### 2) Page-level storage in memory
**Purpose:** store per-page text for verification and retrieval.
- Extend `agreement.Document` to include page-level text with provenance (native vs OCR).
- Preserve `ExtractionResult.Pages` from pdfcpu extraction in memory.

**Files:**
- `internal/agreement/types.go`
- `internal/pdf/pdfcpu_extractor.go`
- `internal/server/handlers.go`

### 3) LLM OCR pipeline (multimodal)
**Purpose:** generate text for image-only pages.
- Render PDF pages to images (per-page) for OCR input to the multimodal LLM.
- Add an LLM OCR client path (separate from analysis) with clear request/response schema.
- OCR only pages with low/no text (threshold-based) to control cost and latency.
- Store OCR text with provenance flag in the page model.

**Key decisions needed (implementation detail):**
- Renderer choice: `pdfium`, `poppler`, `mutool`, or another renderer compatible with Go.
- Image format and resolution settings for OCR quality vs cost.

**Files:**
- `internal/llm` (new multimodal request + response types)
- `internal/pdf` (new render-to-image helper)
- `internal/server/handlers.go` (OCR integration during upload)
- `internal/config/config.go` (new OCR config: enable/disable, model, max pages, resolution)

### 4) Retrieval across all docs
**Purpose:** reduce context size while considering all documents.
- Implement deterministic retrieval to score pages vs each checklist item (keyword/BM25).
- Select top-K pages across all docs; optionally enforce a per-doc minimum if score exceeds a threshold.
- Build prompts with page markers including `doc_id`, `doc_name`, `page_number`.

**Files:**
- `internal/analysis/orchestrator.go` (prompt assembly)
- `internal/analysis` (new retrieval utilities)

### 5) Authoritative citation generation and verification
**Purpose:** ensure citations are defensible.
- Update analysis prompt to request verbatim excerpts and explicit `document_id` + `page_number`.
- Verify excerpt exists in the selected page text (normalized match).
- If mismatch, mark citation `verified=false` or drop citation.
- Store citation verification status.

**Files:**
- `internal/llm/client.go` (response struct includes document_id + page_number + excerpt)
- `internal/analysis/orchestrator.go` (verification + mapping)
- `internal/agreement/types.go` (citation `verified` flag, `doc_name` if needed)

### 6) Export: full + filtered with metadata
**Purpose:** allow user-defined inclusion and preserve audit intent.
- Add two export endpoints: Export All and Export Current View.
- For filtered export, accept filter params (status, confidence, section, sort).
- Include export metadata in Excel/PDF header: filters, sort, timestamp.
- Include citation verification status and document hash (SHA-256) in exports.

**Files:**
- `internal/server/handlers.go`
- `internal/export/excel.go`
- `internal/export/pdf.go`

### 7) PDF worker bundling
**Purpose:** remove CDN dependency.
- Bundle pdfjs worker locally via Vite config.
- Update `usePdfViewer.js` to use bundled worker path.

**Files:**
- `frontend/vite.config.js`
- `frontend/src/composables/usePdfViewer.js`

### 8) Frontend export controls and filter metadata
**Purpose:** support Export All + Export Current View with filter metadata.
- Add a second export button (“Export Current View”).
- Send filter params to the export endpoint (status, confidence, section, sort).

**Files:**
- `frontend/src/components/TableView.vue`
- `frontend/src/App.vue`

### 9) Document hash for auditability
**Purpose:** audit without persistence.
- Compute SHA-256 for each uploaded PDF.
- Store hash in document metadata; include in export outputs.

**Files:**
- `internal/server/handlers.go`
- `internal/agreement/types.go`
- `internal/export/excel.go`
- `internal/export/pdf.go`

### 10) Tests and validation
- Unit tests for retrieval scoring and citation verification.
- Tests for export metadata inclusion and filtered export behavior.
- Tests for OCR page selection thresholds (mocked LLM OCR).

**Files:**
- `internal/analysis/*_test.go`
- `internal/export/*_test.go`
- `internal/server/*_test.go`

## Risks and Mitigations
- **LLM OCR variability:** treat OCR output as source of truth for citations; include provenance in exports.
- **Cost/latency:** OCR only on pages with low/no text; cap OCR pages per session.
- **Context overflow:** retrieval top-K; fallback to include all pages only for small docs.
- **Memory growth:** optional cap on total pages; clear session explicitly.

## Open Implementation Choices
- PDF rendering library for OCR input (pdfium/poppler/mutool) and its platform constraints.
- OCR image resolution targets and max page caps.
- Whether to include raw PDF bytes after analysis (for viewer) or reload from file if retained.

## Rollout Order (suggested)
1) Session reset endpoint + frontend hook.
2) Page-level storage + doc hash.
3) Retrieval + prompt markers.
4) Citation verification and verified flag.
5) Export changes (full + filtered + metadata + hash).
6) PDF worker bundling.
7) LLM OCR pipeline.

