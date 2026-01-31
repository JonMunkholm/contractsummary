# ContractSummary - Implementation Plan (Phase 0-7)

**Date:** 2026-01-23
**Status:** Approved
**Approach:** Iterative delivery, feature branch, full delegation with final PR review
**Branch:** `fix/codex-implementation`

---

## Overview

This plan addresses all issues identified in the consolidated review, following the structure from `codex_implementation_plan.md` with additional items integrated.

**Delivery Model:**
- 8 phases (0-7), each producing a working improved state
- Single feature branch with atomic commits per phase
- Final PR for review when all phases complete

---

## Phase 0: Quick Wins & Cleanup

**Goal:** Low-effort fixes that don't require architectural changes.

### Tasks

| Task | File(s) | Effort |
|------|---------|--------|
| Delete `HelloWorld.vue` | `frontend/src/components/` | 1 min |
| Delete `AnalysisResults.vue` | `frontend/src/components/` | 1 min |
| Delete `internal/server/frontend/` | `internal/server/` | 1 min |
| Remove debug `console.log` | `frontend/src/App.vue:221` | 1 min |
| Clean up unused styles | `frontend/src/style.css` | 5 min |
| Add document SHA-256 hash | `internal/server/handlers.go`, `internal/agreement/types.go` | 15 min |
| Move API key to Authorization header | `internal/llm/vertex.go` | 10 min |
| Fix panic in static handler | `internal/server/static.go` | 5 min |
| Fix file handle exhaustion | `internal/server/handlers.go:70` | 10 min |
| Bind server to localhost only | `cmd/contractsummary/main.go` | 5 min |
| Restrict CORS to localhost | `internal/server/server.go` | 5 min |

### Acceptance Criteria
- [ ] No dead code in frontend
- [ ] No console.log statements in production code
- [ ] Document hash computed and stored on upload
- [ ] API key sent via header, not query param
- [ ] Server only accessible from localhost
- [ ] All existing tests pass

---

## Phase 1: Session Lifecycle

**Goal:** Proper session reset to prevent state leaks between analyses.

### Tasks

| Task | File(s) |
|------|---------|
| Add `POST /api/session/reset` endpoint | `internal/server/handlers.go` |
| Implement `ClearSession()` method | `internal/server/server.go` |
| Wire "Start New Analysis" to reset endpoint | `frontend/src/App.vue` |
| Add memory guardrails (max upload size config) | `internal/config/config.go` |

### Acceptance Criteria
- [ ] "Start New Analysis" clears both frontend AND backend state
- [ ] New upload after reset shows only new documents
- [ ] Config supports `max_upload_mb` and `max_pages` limits
- [ ] Tests verify session isolation

---

## Phase 2: Page-Level Storage

**Goal:** Store per-page text for retrieval and citation verification.

### Tasks

| Task | File(s) |
|------|---------|
| Add `Pages []PageText` to `Document` struct | `internal/agreement/types.go` |
| Add `PageText` struct with `PageNumber`, `Text`, `Source` (native/ocr) | `internal/agreement/types.go` |
| Preserve page-level text from pdfcpu extraction | `internal/pdf/pdfcpu_extractor.go` |
| Store pages in document during upload | `internal/server/handlers.go` |
| Fix `GetDocuments()` to return slice copy | `internal/server/server.go` |
| Update tests for new document structure | `internal/agreement/types_test.go` |

### Acceptance Criteria
- [ ] Each document has per-page text accessible
- [ ] Page text includes provenance (native extraction)
- [ ] `GetDocuments()` returns copy, not backing slice
- [ ] Concurrent access tests pass

---

## Phase 3: Retrieval System

**Goal:** Reduce context size by selecting relevant pages per question.

### Tasks

| Task | File(s) |
|------|---------|
| Create `internal/retrieval/` package | New package |
| Implement BM25/keyword scoring for pages | `internal/retrieval/scorer.go` |
| Add `SelectTopK(query string, pages []PageText, k int)` | `internal/retrieval/selector.go` |
| Update orchestrator to use retrieval | `internal/analysis/orchestrator.go` |
| Build prompts with page markers (`[doc:X page:Y]`) | `internal/analysis/orchestrator.go` |
| Add retrieval config (top_k, min_score) | `internal/config/config.go` |

### Acceptance Criteria
- [ ] Each question receives only top-K relevant pages
- [ ] Prompts include clear page markers with doc ID and page number
- [ ] Config allows tuning top_k (default: 10)
- [ ] Large documents don't exceed context limits
- [ ] Retrieval tests verify scoring and selection

---

## Phase 4: Citation Verification

**Goal:** Authoritative citations with verified excerpts.

### Tasks

| Task | File(s) |
|------|---------|
| Update LLM response schema to include `document_id`, `page_number` | `internal/llm/client.go` |
| Update analysis prompt to request verbatim excerpts | `internal/analysis/orchestrator.go` |
| Implement excerpt verification (normalized match) | `internal/analysis/verifier.go` |
| Add `Verified bool` to `Citation` struct | `internal/agreement/types.go` |
| Mark unverified citations, don't drop them | `internal/analysis/orchestrator.go` |
| Remove hardcoded `"doc-1"` | `internal/analysis/orchestrator.go:97` |

### Acceptance Criteria
- [ ] Citations include correct document ID (not hardcoded)
- [ ] Citations include correct page number from LLM
- [ ] Excerpts verified against source page text
- [ ] Unverified citations marked as `verified: false`
- [ ] Frontend displays verification status
- [ ] Tests verify citation accuracy

---

## Phase 5: Export Improvements

**Goal:** Filtered exports with metadata and consistent status taxonomy.

### Tasks

| Task | File(s) |
|------|---------|
| Align status taxonomy: use `pending`, `confirmed`, `flagged`, `overridden` | `internal/agreement/types.go`, `frontend/` |
| Add `GET /api/export/excel?filter=...` with filter params | `internal/server/handlers.go` |
| Add `GET /api/export/pdf?filter=...` with filter params | `internal/server/handlers.go` |
| Include filter metadata in export header | `internal/export/excel.go`, `internal/export/pdf.go` |
| Include document hashes in exports | `internal/export/excel.go`, `internal/export/pdf.go` |
| Include citation verification status in exports | `internal/export/excel.go`, `internal/export/pdf.go` |
| Add "Export Current View" button to frontend | `frontend/src/components/TableView.vue` |
| Surface LLM errors properly (not masked as low-confidence) | `internal/server/handlers.go` |

### Acceptance Criteria
- [ ] Status values consistent across frontend, backend, exports
- [ ] "Export All" exports all items
- [ ] "Export Current View" exports filtered items only
- [ ] Exports include: filter criteria, timestamp, document hashes
- [ ] Exports include citation verification status
- [ ] LLM errors shown to user with actionable message
- [ ] Tests verify filtered export behavior

---

## Phase 6: PDF Worker Bundling

**Goal:** Remove CDN dependency for PDF.js worker.

### Tasks

| Task | File(s) |
|------|---------|
| Configure Vite to bundle pdfjs worker | `frontend/vite.config.js` |
| Update worker path in composable | `frontend/src/composables/usePdfViewer.js` |
| Verify worker loads from local bundle | Manual test |
| Update build script if needed | `scripts/build.sh` |

### Acceptance Criteria
- [ ] PDF viewer works without internet connection
- [ ] No CDN requests in network tab
- [ ] Worker bundled in `dist/assets/`
- [ ] Build size increase is reasonable (<500KB)

---

## Phase 7: LLM OCR Pipeline

**Goal:** Extract text from scanned/image-only pages using multimodal LLM.

### Tasks

| Task | File(s) |
|------|---------|
| Add OCR config (enable, model, max_pages, resolution) | `internal/config/config.go` |
| Implement page-to-image renderer | `internal/pdf/renderer.go` |
| Add multimodal OCR request/response types | `internal/llm/ocr.go` |
| Implement OCR client using Gemini Vision | `internal/llm/ocr.go` |
| Detect low-text pages (threshold-based) | `internal/pdf/pdfcpu_extractor.go` |
| Integrate OCR into upload flow | `internal/server/handlers.go` |
| Store OCR text with `source: "ocr"` provenance | `internal/agreement/types.go` |
| Add OCR progress feedback to frontend | `frontend/src/App.vue` |

### Open Decisions (to resolve during implementation)
- PDF renderer library: `pdfium`, `poppler`, `mutool`, or Go-native
- Image resolution for OCR (150 DPI vs 300 DPI)
- Max pages to OCR per session

### Acceptance Criteria
- [ ] Scanned PDFs produce text via OCR
- [ ] OCR text marked with provenance
- [ ] OCR only runs on pages with insufficient text
- [ ] OCR can be disabled via config
- [ ] Cost controlled via max_pages config
- [ ] Tests verify OCR integration (mocked LLM)

---

## Documentation Updates

After all phases complete:

| Document | Update |
|----------|--------|
| README.md | Update Go version to 1.24, document new config options |
| User Guide | Remove keyboard shortcuts claim, document OCR, document filtered exports |
| config.example.json | Add new config fields |

---

## Testing Strategy

Each phase includes:
1. Unit tests for new functions
2. Update existing tests for changed signatures
3. Integration test for the phase's main feature
4. Manual smoke test before moving to next phase

---

## Rollback Plan

Each phase is a separate commit. If issues found:
1. Revert the phase's commit
2. Fix on branch
3. Re-apply

---

## Success Metrics

| Metric | Target |
|--------|--------|
| All existing tests pass | 100% |
| New test coverage for changes | >80% |
| No critical/high issues remaining | 0 |
| Documentation accurate | 100% |
| Build size increase | <1MB |

---

## Timeline

Not estimated per instructions. Phases are ordered by dependency, not duration.

**Dependency Graph:**
```
Phase 0 (cleanup)
    ↓
Phase 1 (session)
    ↓
Phase 2 (page storage) ──→ Phase 6 (PDF worker)
    ↓
Phase 3 (retrieval)
    ↓
Phase 4 (citations)
    ↓
Phase 5 (exports)
    ↓
Phase 7 (OCR) ← can start after Phase 2
```

Phase 6 and 7 can run in parallel with 3-5 if needed.
