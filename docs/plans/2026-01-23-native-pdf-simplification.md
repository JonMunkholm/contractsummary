# ContractSummary - Native PDF Simplification Plan

**Date:** 2026-01-23
**Status:** Approved
**Goal:** Simplify architecture by leveraging Claude's native PDF support

---

## Background

A comprehensive code review identified that the current architecture has unnecessary complexity stemming from a text-extraction approach that predates Claude's native PDF support:

**Current Flow (Complex):**
```
PDF → pdfcpu text extraction → BM25 page selection → text with markers → Claude → guess document from page number
```

**Problems with current approach:**
1. Citation document attribution fails for multi-document analyses (LLM only returns page number)
2. Fuzzy verification marks non-verbatim quotes as "verified"
3. OCR pipeline adds complexity when Claude can read PDFs natively
4. Fallback path sends text without page markers but prompt claims they exist
5. `AnalyzeWithPDF()` is implemented but never wired up

**New Flow (Simplified):**
```
PDF → Claude directly (native PDF) → Claude references actual pages and documents
```

---

## Architecture Changes

### What Gets Removed

| Component | Reason |
|-----------|--------|
| `internal/pdf/ocr_service.go` | Claude reads PDFs natively, no separate OCR needed |
| `internal/llm/pdf_ocr.go` | Same as above |
| OCR config in `config.go` | No longer needed |
| Fuzzy verification in `verifier.go` | Require exact match only |
| `BuildContextMetadata()` in `selector.go` | Never used, dead code |
| `OutputFolder` in config | Never used |
| `APIKey` in config | Legacy, deprecated |

### What Gets Changed

| Component | Change |
|-----------|--------|
| `internal/analysis/orchestrator.go` | Use `AnalyzeWithPDF()` instead of text-based `Analyze()` |
| `internal/llm/client.go` | Update `Citation` struct to include `DocumentName` |
| `internal/llm/claude.go` | Update prompt to request document name in citations |
| `internal/analysis/verifier.go` | Remove fuzzy matching, exact match only |
| `frontend/src/components/DetailView.vue` | Support document switching based on citation |
| `frontend/src/components/TableView.vue` | Add "Export All" button |

### What Gets Kept

| Component | Reason |
|-----------|--------|
| BM25 retrieval | Optional optimization for very large document sets |
| pdfcpu text extraction | Fallback for context building if needed |
| PDF.js viewer | Still needed for displaying PDFs in browser |
| Export functionality | Core feature, just needs minor fixes |

---

## Implementation Phases

### Phase 1: Wire Up Native PDF Support

**Goal:** Use Claude's native PDF capabilities for analysis.

| Task | File(s) |
|------|---------|
| Update `Client` interface to include `AnalyzeWithPDF` | `internal/llm/client.go` |
| Update `Citation` struct to include `DocumentName` field | `internal/llm/client.go` |
| Update Claude prompt to request document name in citations | `internal/llm/claude.go` |
| Update orchestrator to call `AnalyzeWithPDF` with PDF data | `internal/analysis/orchestrator.go` |
| Pass raw PDF bytes through analysis pipeline | `internal/analysis/orchestrator.go` |

**Acceptance Criteria:**
- [ ] Analysis uses native PDF support
- [ ] Citations include document name from LLM
- [ ] Tests pass with native PDF flow

### Phase 2: Simplify Citation Verification

**Goal:** Remove fuzzy matching, require exact citations.

| Task | File(s) |
|------|---------|
| Remove `VerifyExcerptFuzzy()` function | `internal/analysis/verifier.go` |
| Update orchestrator to use exact match only | `internal/analysis/orchestrator.go` |
| Update citation building to use document name from LLM | `internal/analysis/orchestrator.go` |

**Acceptance Criteria:**
- [ ] Only exact matches marked as verified
- [ ] No fuzzy threshold configuration
- [ ] Citation document ID comes from LLM, not guessed

### Phase 3: Remove OCR Pipeline

**Goal:** Eliminate unnecessary OCR complexity.

| Task | File(s) |
|------|---------|
| Remove `internal/pdf/ocr_service.go` | Delete file |
| Remove `internal/llm/pdf_ocr.go` | Delete file |
| Remove OCR tests | Delete test files |
| Remove OCR config from `config.go` | `internal/config/config.go` |
| Remove OCR initialization from server | `internal/server/server.go` |
| Remove OCR handling from upload handler | `internal/server/handlers.go` |
| Update `config.example.json` | Remove OCR section |

**Acceptance Criteria:**
- [ ] No OCR-related code remains
- [ ] Config no longer has OCR settings
- [ ] Upload handler simplified

### Phase 4: UI Improvements

**Goal:** Fix frontend gaps identified in review.

| Task | File(s) |
|------|---------|
| Add document switching based on citation.DocumentID | `frontend/src/components/DetailView.vue` |
| Add "Export All" button alongside filtered export | `frontend/src/components/TableView.vue` |
| Remove or implement `showCitation` function | `frontend/src/App.vue` |
| Add zoom controls to PDF viewer (or remove dead code) | `frontend/src/components/DetailView.vue`, `usePdfViewer.js` |

**Acceptance Criteria:**
- [ ] PDF viewer shows correct document for citation
- [ ] Users can export all or filtered results explicitly
- [ ] No dead UI code remains

### Phase 5: Dead Code Cleanup

**Goal:** Remove unused code identified in review.

| Task | File(s) |
|------|---------|
| Remove `BuildContextMetadata()` | `internal/retrieval/selector.go` |
| Remove `OutputFolder` from config | `internal/config/config.go` |
| Remove `APIKey` from config | `internal/config/config.go` |
| Remove `UserStatusFlagged` or complete migration | `internal/agreement/types.go`, exports |
| Update tests for removed code | Various |

**Acceptance Criteria:**
- [ ] No dead code remains
- [ ] All tests pass
- [ ] Config is minimal and all fields are used

### Phase 6: Documentation Update

**Goal:** Align all documentation with new architecture.

| Task | File(s) |
|------|---------|
| Update README.md with new architecture | `README.md` |
| Update USER_GUIDE.md (fix data clearing claim, config example) | `docs/USER_GUIDE.md` |
| Update config.example.json | `config.example.json` |
| Archive old implementation plans | `docs/plans/` |

**Acceptance Criteria:**
- [ ] README reflects native PDF approach
- [ ] USER_GUIDE is accurate
- [ ] Config example matches actual options
- [ ] Old plans marked as historical

---

## Export Hash Improvement

**Separate from main simplification but worth addressing:**

Currently hashes are truncated in exports (16 chars in Excel, 32 in PDF). For audit purposes, consider showing full SHA-256 or providing a separate audit report with full hashes.

**Decision needed:** Is truncated hash acceptable or should exports include full hash?

---

## BM25 Retrieval: Keep or Remove?

The BM25 retrieval system is well-implemented and could be valuable for:
- Very large documents that exceed Claude's context limit
- Cost optimization (sending less data)

**Recommendation:** Keep BM25 as optional, disabled by default. Use it only when total PDF size exceeds a configurable threshold (e.g., 50 pages).

**Configuration:**
```json
{
  "use_retrieval": false,
  "retrieval_threshold_pages": 50,
  "retrieval_top_k": 10
}
```

---

## Testing Strategy

1. **Unit tests:** Update for new signatures, remove OCR tests
2. **Integration tests:** Verify native PDF flow end-to-end
3. **Manual testing:** Upload multi-document agreement, verify citations point to correct documents

---

## Rollback Plan

Each phase is a separate commit. If native PDF support causes issues:
1. Revert to text-based flow
2. Keep OCR as fallback for scanned documents
3. Debug and retry

---

## Success Metrics

| Metric | Target |
|--------|--------|
| Lines of code removed | >500 |
| OCR-related files removed | 4+ |
| Citation accuracy (multi-doc) | 100% correct document attribution |
| All tests pass | 100% |
| Documentation accurate | 100% |

---

## Open Questions

1. **Full hashes in exports?** - Should we show full SHA-256 for audit purposes?
2. **BM25 default?** - Should retrieval be enabled or disabled by default?
3. **Progress feedback?** - Worth implementing actual progress percentages or keep indeterminate?

---

## Dependencies

```
Phase 1 (Native PDF)
    ↓
Phase 2 (Citation Verification)
    ↓
Phase 3 (Remove OCR)
    ↓
Phase 4 (UI) ←── can start after Phase 2
    ↓
Phase 5 (Cleanup)
    ↓
Phase 6 (Documentation)
```

Phases 4 and 5 can run in parallel once Phase 2 is complete.
