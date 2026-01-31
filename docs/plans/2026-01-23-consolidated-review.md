# ContractSummary - Consolidated Code Review

**Date:** 2026-01-23
**Reviewers:** Claude (comprehensive review), Codex (architectural review)
**Status:** Approved for remediation

---

## Executive Summary

Two independent reviews identified critical architectural issues that must be addressed before production use. The existing `codex_implementation_plan.md` accurately captures most gaps. This document consolidates all findings and serves as the authoritative issue list.

---

## Review Sources

| Source | Focus | Key Strengths |
|--------|-------|---------------|
| Claude Review | Code quality, security, testing, documentation | Caught security issues, dead code, doc discrepancies |
| Codex Review | Architectural correctness against requirements | Caught data flow issues, state management, citation system |
| Implementation Plan | Known gaps and remediation design | Already documented most issues with solutions |

---

## Critical Issues (Blocks Production Use)

### 1. Session State Leaks
**Severity:** High
**Source:** Codex Review
**Location:** `internal/server/server.go:27`, `frontend/src/App.vue:258`

**Problem:** "Start New Analysis" in frontend only clears frontend state. Backend retains documents and analysis in memory until server restart. Users may see stale data from previous sessions.

**Fix:** Add backend reset endpoint, wire frontend to call it.

---

### 2. Citations Always Tied to First Document
**Severity:** High
**Source:** Codex Review
**Location:** `internal/analysis/orchestrator.go:97-101`

**Problem:** Citation `DocumentID` is hardcoded to `"doc-1"`. All citations point to document 1 regardless of actual source. Prompts don't include page markers, so LLM cannot provide accurate citations.

```go
Citation: &agreement.Citation{
    DocumentID: "doc-1",  // HARDCODED
    PageNumber: 1,
    Excerpt:    resp.Excerpt,
}
```

**Fix:** Include page markers in prompts, request document_id + page_number from LLM, verify excerpts against source text.

---

### 3. No Retrieval - Context Overflow on Real Contracts
**Severity:** High
**Source:** Codex Review
**Location:** `internal/analysis/orchestrator.go:34`

**Problem:** Full concatenated text of ALL documents sent for EACH checklist question. Real contracts (50+ pages) will exceed Gemini's context window, causing failures or degraded accuracy.

**Fix:** Implement retrieval (BM25/keyword) to select top-K relevant pages per question.

---

### 4. LLM OCR Pipeline Missing
**Severity:** High
**Source:** Codex Review
**Location:** `internal/pdf/pdfcpu_extractor.go:47,72`

**Problem:** Scanned/image-only PDFs produce empty text. Documentation claims "scanned documents work if they have OCR text" but no OCR library exists. This blocks analysis of common contract formats.

**Fix:** Implement multimodal LLM OCR for pages with low/no text.

---

## High Priority Issues

### 5. Server Binds to All Interfaces
**Severity:** High
**Source:** Codex Review
**Location:** `cmd/contractsummary/main.go:43`, `internal/server/server.go:40`

**Problem:** Server listens on `0.0.0.0` (all interfaces) with CORS allowing any origin. Documents accessible from LAN if host is reachable. "Single-user localhost" not enforced.

**Fix:** Bind to `127.0.0.1` only, restrict CORS to localhost origins.

---

### 6. GetDocuments() Exposes Backing Slice
**Severity:** Medium
**Source:** Codex Review
**Location:** `internal/server/server.go:113`, `internal/server/handlers.go:151`

**Problem:** `GetDocuments()` returns the internal slice, not a copy. Concurrent requests can race or observe partial state despite mutex protection.

```go
func (s *Server) GetDocuments() []agreement.Document {
    s.mu.RLock()
    defer s.mu.RUnlock()
    return s.documents  // Returns backing slice!
}
```

**Fix:** Return a copy of the slice.

---

### 7. Status Taxonomy Inconsistent
**Severity:** Medium
**Source:** Codex Review
**Location:** `frontend/src/components/DetailView.vue:54`, `internal/agreement/types.go:83`, `internal/export/excel.go:40`

**Problem:** UI uses "overridden" status but backend exports only track "flagged". Inconsistent terminology between frontend and backend.

**Fix:** Align status values across frontend, backend types, and exports.

---

### 8. No Filtered Export
**Severity:** Medium
**Source:** Codex Review
**Location:** `frontend/src/components/TableView.vue:31`, `internal/server/handlers.go:343`

**Problem:** Export always includes all items. No way to export only current filtered view. No filter metadata in exports.

**Fix:** Add "Export Current View" option, include filter metadata in exports.

---

### 9. PDF Worker from CDN
**Severity:** Medium
**Source:** Both Reviews
**Location:** `frontend/src/composables/usePdfViewer.js:4`

**Problem:** PDF.js worker loaded from external CDN. Creates runtime dependency, potential security/availability risk.

**Fix:** Bundle worker locally via Vite config.

---

### 10. API Key in Query Parameter
**Severity:** Medium
**Source:** Claude Review
**Location:** `internal/llm/vertex.go:28`

**Problem:** Gemini API key passed in URL query parameter. May be logged in server logs, proxy logs, browser history.

**Fix:** Use Authorization header instead.

---

## Medium Priority Issues

### 11. File Handle Exhaustion in Upload Loop
**Severity:** Low
**Source:** Codex Review
**Location:** `internal/server/handlers.go:70`

**Problem:** File handles deferred inside loop. Many files in single request could exhaust file descriptors before any are closed.

**Fix:** Close files immediately after reading, or process sequentially.

---

### 12. Panic in Static Handler
**Severity:** Medium
**Source:** Claude Review
**Location:** `internal/server/static.go:12`

**Problem:** Handler panics if embedded frontend assets missing. Should return error gracefully.

**Fix:** Return error or serve fallback page.

---

### 13. Silent PDF Extraction Failure
**Severity:** Medium
**Source:** Claude Review
**Location:** `internal/pdf/pdfcpu_extractor.go`

**Problem:** Returns empty text with nil error when extraction fails. Masks real problems.

**Fix:** Return error or clear status indicator.

---

### 14. LLM Errors Masked as Low-Confidence
**Severity:** Medium
**Source:** Claude Review
**Location:** `internal/server/handlers.go:178-185`

**Problem:** API rate limiting, auth failures converted to "Error analyzing" with low confidence. Users don't see real problem.

**Fix:** Surface LLM errors to user with actionable message.

---

## Low Priority Issues (Cleanup)

### 15. Dead Code - HelloWorld.vue
**Source:** Both Reviews
**Location:** `frontend/src/components/HelloWorld.vue`
**Action:** Delete (44 lines)

### 16. Dead Code - AnalysisResults.vue
**Source:** Both Reviews
**Location:** `frontend/src/components/AnalysisResults.vue`
**Action:** Delete (145 lines)

### 17. Unused Directory
**Source:** Codex Review
**Location:** `internal/server/frontend/`
**Action:** Delete (only `internal/server/dist/` is used)

### 18. Debug Console.log
**Source:** Claude Review
**Location:** `frontend/src/App.vue:221`
**Action:** Remove `console.log('Show citation:', citation)`

### 19. Unused Styles
**Source:** Claude Review
**Location:** `frontend/src/style.css`
**Action:** Clean up unused global styles

---

## Documentation Discrepancies

| Claim | Reality | Action |
|-------|---------|--------|
| README: "Go 1.22+" | go.mod requires 1.24.0 | Update README |
| User Guide: Keyboard shortcuts (←/→/Esc) | Not implemented | Remove from docs or implement |
| User Guide: "Scanned documents work" | No OCR library | Clarify limitation or implement OCR |
| Undocumented: 5-minute analysis timeout | Code has timeout | Document it |

---

## What's Working Well

- **Architecture:** Clean package separation, interface-based design
- **Testing:** Comprehensive unit and integration tests, all passing
- **Go Idioms:** Proper error handling, mutex usage, context propagation
- **Frontend:** Modern Vue 3 stack, good UX patterns
- **Build System:** Multi-platform builds, single-binary distribution
- **Error Utilities:** Centralized HTTP error responses

---

## Alignment with Implementation Plan

The `codex_implementation_plan.md` already addresses issues 1-4, 7-9 with detailed workstreams. Additional items from this review to incorporate:

| Issue | Plan Coverage | Action |
|-------|---------------|--------|
| #5 Localhost binding | Not covered | Add to Workstream 1 |
| #6 GetDocuments race | Not covered | Add to Workstream 2 |
| #10 API key header | Not covered | Add to Phase 0 |
| #11 File handles | Not covered | Add to Phase 0 |
| #12 Panic in static | Not covered | Add to Phase 0 |
| #13 Silent extraction | Covered by OCR workstream | Workstream 3 |
| #14 LLM error surface | Not covered | Add to Workstream 5 |
| #15-19 Cleanup | Partially covered | Add to Phase 0 |

---

## Next Steps

See `2026-01-23-implementation-plan.md` for the phased remediation approach.
