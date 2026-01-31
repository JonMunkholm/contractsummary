# ContractSummary: Code Quality Improvement Plan

**Created:** 2026-01-25
**Updated:** 2026-01-25
**Status:** Complete (All 4 Phases)
**Reviews:** Claude Code Quality Review, Codex Code Quality Review
**Framework:** Rob Pike's 5 Programming Rules

---

## Executive Summary

This document outlines prioritized improvements identified through code quality reviews. The improvements focus on **resilience**, **data integrity**, and **operational reliability** rather than performance optimization (per Pike's Rule 2: measure first).

### Key Findings

| Category | Critical | High | Medium | Low |
|----------|----------|------|--------|-----|
| Error Handling | 1 | 1 | - | - |
| Data Integrity | - | 1 | - | - |
| Concurrency | - | 1 | - | - |
| API Design | - | - | 3 | 2 |
| Code Cleanup | - | - | - | 2 |

### Phase Overview

| Phase | Focus | Issues | Estimated Scope |
|-------|-------|--------|-----------------|
| Phase 1 | Resilience | P0-1, P0-2 | Backend retry + failure propagation |
| Phase 2 | Integrity | P1-1, P1-2 | Citation identity + race conditions |
| Phase 3 | Polish | P2-1 through P2-3 | API consistency + UX |
| Phase 4 | Housekeeping | P3/P4 items | Instrumentation + cleanup |

---

## Phase 1: Resilience

**Goal:** Ensure the system handles transient failures gracefully and communicates partial failures to users.

**Dependencies:** None (can start immediately)

---

### P0-1: Implement LLM Retry Policy

**Severity:** Critical
**Source:** Codex Review
**Risk:** Transient API failures (429, 5xx, network) cause permanent analysis failures

#### Problem

LLM API calls fail permanently on any error. The code at `internal/llm/claude.go:153-166` returns immediately on failure:

```go
resp, err := c.httpClient.Do(httpReq)
if err != nil {
    return nil, fmt.Errorf("request failed: %w", err)  // No retry
}
```

This is problematic because:
- 429 (rate limit) errors are common and recoverable
- 5xx errors are typically transient
- Network blips happen regularly
- Users see "Analysis failed" for recoverable issues

#### Solution

Implement a shared retry helper with exponential backoff.

#### Retry Policy Specification

**Retryable Conditions:**
- Network errors: timeouts, DNS failures, connection reset, TLS handshake errors
- HTTP status codes: 429, 500, 502, 503, 504
- Request timeouts (existing 180s timeout)

**Non-Retryable Conditions:**
- 400, 401, 403, 404, 422 (validation/auth/config errors)
- JSON parse failures from model response
- Context cancellations (`ctx.Done()`)

**Attempt Limits:**
- Max attempts: 3 total (initial + 2 retries)
- Same limit for batch requests

**Backoff Strategy:**
- Base delay: 500ms
- Backoff factor: 2x
- Jitter: ±30%
- Example delays: ~500ms, ~1s, ~2s (with jitter)

**Observability:**
- Log: provider name, attempt number, status code, error class, elapsed time
- On final failure: log with `retry_exhausted: true`

#### Files to Modify

| File | Changes |
|------|---------|
| `internal/llm/retry.go` | **NEW** - Shared retry helper |
| `internal/llm/claude.go` | Wrap `sendRequest()` and `sendBatchRequest()` |
| `internal/llm/types.go` | Add retry config types if needed |

#### Implementation Outline

```go
// internal/llm/retry.go

package llm

import (
    "context"
    "errors"
    "log"
    "math/rand"
    "net"
    "time"
)

// RetryConfig configures retry behavior for LLM requests
type RetryConfig struct {
    MaxAttempts   int           // Total attempts (including initial)
    BaseDelay     time.Duration // Initial delay before first retry
    BackoffFactor float64       // Multiplier for each subsequent retry
    JitterPercent float64       // Random jitter (0.30 = ±30%)
}

// DefaultRetryConfig returns production-ready retry settings
func DefaultRetryConfig() RetryConfig {
    return RetryConfig{
        MaxAttempts:   3,
        BaseDelay:     500 * time.Millisecond,
        BackoffFactor: 2.0,
        JitterPercent: 0.30,
    }
}

// isRetryableStatus returns true for transient HTTP status codes
func isRetryableStatus(statusCode int) bool {
    switch statusCode {
    case 429, 500, 502, 503, 504:
        return true
    default:
        return false
    }
}

// isNetworkError returns true for transient network errors
func isNetworkError(err error) bool {
    if err == nil {
        return false
    }
    // Check for common network error types
    var netErr net.Error
    if errors.As(err, &netErr) {
        return netErr.Timeout() || netErr.Temporary()
    }
    // Add other network error checks as needed
    return false
}

// calculateDelay returns the delay for a given attempt with jitter
func calculateDelay(cfg RetryConfig, attempt int) time.Duration {
    delay := float64(cfg.BaseDelay)
    for i := 1; i < attempt; i++ {
        delay *= cfg.BackoffFactor
    }
    // Apply jitter
    jitter := delay * cfg.JitterPercent * (2*rand.Float64() - 1)
    return time.Duration(delay + jitter)
}

// RetryableFunc is a function that returns a result, HTTP status code, and error
type RetryableFunc[T any] func() (T, int, error)

// WithRetry executes fn with retry logic according to cfg
func WithRetry[T any](ctx context.Context, cfg RetryConfig, provider string, fn RetryableFunc[T]) (T, error) {
    var lastErr error
    var zero T
    startTime := time.Now()

    for attempt := 1; attempt <= cfg.MaxAttempts; attempt++ {
        // Check context before each attempt
        if ctx.Err() != nil {
            return zero, ctx.Err()
        }

        result, statusCode, err := fn()

        if err == nil {
            if attempt > 1 {
                log.Printf("[%s] Request succeeded on attempt %d/%d (total: %v)",
                    provider, attempt, cfg.MaxAttempts, time.Since(startTime))
            }
            return result, nil
        }

        lastErr = err

        // Determine if we should retry
        shouldRetry := isRetryableStatus(statusCode) || isNetworkError(err)

        if !shouldRetry {
            log.Printf("[%s] Non-retryable error (status %d): %v",
                provider, statusCode, err)
            return zero, err
        }

        // Don't sleep after the last attempt
        if attempt < cfg.MaxAttempts {
            delay := calculateDelay(cfg, attempt)
            log.Printf("[%s] Attempt %d/%d failed (status %d): %v. Retrying in %v",
                provider, attempt, cfg.MaxAttempts, statusCode, err, delay)

            select {
            case <-time.After(delay):
                // Continue to next attempt
            case <-ctx.Done():
                return zero, ctx.Err()
            }
        }
    }

    log.Printf("[%s] Request failed after %d attempts (total: %v) retry_exhausted=true: %v",
        provider, cfg.MaxAttempts, time.Since(startTime), lastErr)

    return zero, lastErr
}
```

#### Testing Requirements

- [ ] Unit tests for `isRetryableStatus()` with all status codes
- [ ] Unit tests for `calculateDelay()` verifying backoff progression
- [ ] Unit tests for `WithRetry()` with mock functions
- [ ] Integration test: simulate 429 then success
- [ ] Integration test: verify non-retryable errors fail immediately
- [ ] Integration test: verify context cancellation stops retries

#### Acceptance Criteria

- [ ] Transient failures (429, 5xx) are retried up to 3 times
- [ ] Non-retryable errors fail immediately without retry
- [ ] Context cancellation stops retry loop
- [ ] All retry attempts are logged with timing information
- [ ] Existing tests continue to pass

---

### P0-2: Propagate Partial-Failure Flag in Analysis

**Severity:** Critical
**Source:** Codex Review
**Risk:** Silent partial failures — users see "Analysis complete" with missing data

#### Problem

`analyzeParallel()` in `internal/analysis/orchestrator.go:175-186` always returns `nil` error, even when sections fail:

```go
var firstErr error
for res := range resultChan {
    if res.err != nil && firstErr == nil {
        firstErr = res.err
    }
    result.Sections[res.index] = res.section  // Zero-value if failed
}

result.CompletedAt = time.Now()
return result, nil  // Always nil error!
```

Users see "Analysis complete" but some sections may have zero-value data or per-item errors that aren't surfaced prominently.

#### Solution

Add a `PartialFailure` flag to `AnalysisResult` and surface it in the API response.

#### Files to Modify

| File | Changes |
|------|---------|
| `internal/agreement/types.go` | Add `PartialFailure` and `FailureDetails` fields |
| `internal/analysis/orchestrator.go` | Set flag when any section fails |
| `internal/server/handlers.go` | Include flag in response |
| `frontend/src/components/*.vue` | Show "Partial results" banner |

#### Implementation Outline

**1. Update AnalysisResult type:**

```go
// internal/agreement/types.go

type AnalysisResult struct {
    TemplateUsed   string            `json:"template_used"`
    Metadata       *ContractMetadata `json:"metadata,omitempty"`
    Sections       []AnalysisSection `json:"sections"`
    CompletedAt    time.Time         `json:"completed_at"`

    // New fields for partial failure handling
    PartialFailure bool     `json:"partial_failure"`           // True if any section/item failed
    FailedSections []string `json:"failed_sections,omitempty"` // IDs of sections with failures
    RetryExhausted bool     `json:"retry_exhausted,omitempty"` // True if retries were exhausted
}
```

**2. Update orchestrator:**

```go
// internal/analysis/orchestrator.go - analyzeParallel()

// Collect results
var failedSections []string
for res := range resultChan {
    if res.err != nil {
        failedSections = append(failedSections, res.section.ID)
    }
    // Also check for per-item errors
    for _, item := range res.section.Items {
        if item.LLMError != "" {
            if !contains(failedSections, res.section.ID) {
                failedSections = append(failedSections, res.section.ID)
            }
            break
        }
    }
    result.Sections[res.index] = res.section
}

result.PartialFailure = len(failedSections) > 0
result.FailedSections = failedSections
result.CompletedAt = time.Now()

return result, nil  // Still return result, flag indicates partial failure
```

**3. Update API response:**

```go
// internal/server/handlers.go - handleAnalyze()

message := "Analysis complete"
if result.PartialFailure {
    message = fmt.Sprintf("Analysis complete with partial failures (%d sections affected)",
        len(result.FailedSections))
}

json.NewEncoder(w).Encode(AnalyzeResponse{
    Success:  true,  // Request succeeded, even if analysis is partial
    Message:  message,
    Analysis: result,
})
```

**4. Update frontend:**

```vue
<!-- Show banner when partial failure -->
<div v-if="analysis?.partial_failure" class="partial-failure-banner">
  <span class="warning-icon">⚠</span>
  <span>Some sections failed to analyze. Review flagged items below.</span>
</div>
```

#### Testing Requirements

- [ ] Unit test: all sections succeed → `PartialFailure = false`
- [ ] Unit test: one section fails → `PartialFailure = true`, section ID in list
- [ ] Unit test: per-item LLM error → section flagged
- [ ] Integration test: API response includes partial failure info
- [ ] Frontend test: banner appears when `partial_failure = true`

#### Acceptance Criteria

- [ ] `PartialFailure` flag accurately reflects analysis state
- [ ] `FailedSections` lists all affected section IDs
- [ ] API response message indicates partial failure
- [ ] Frontend displays warning banner for partial failures
- [ ] Existing tests continue to pass

---

## Phase 2: Integrity

**Goal:** Ensure citation evidence is correctly attributed and concurrent operations don't corrupt data.

**Dependencies:** Phase 1 should be complete (retry policy affects citation creation)

---

### P1-1: Use SHA-256 Hash for Citation Identity

**Severity:** High
**Source:** Codex Review (improved from Claude recommendation)
**Risk:** Citations attributed to wrong document — undermines audit integrity

#### Problem

`buildCitationFromResponse()` in `internal/analysis/orchestrator.go:401-434` matches citations by filename and falls back to `docs[0]`:

```go
// Current: Match by filename (fragile)
for _, doc := range docs {
    if doc.Filename == llmCitation.DocumentName {
        citation.DocumentID = doc.ID
        break
    }
}

// Fallback: Use first document (silent misattribution)
if citation.DocumentID == "" && len(docs) > 0 {
    citation.DocumentID = docs[0].ID
}
```

**Problems:**
- Duplicate filenames cause wrong attribution
- LLM might return slightly different filename
- Silent fallback hides attribution failures

#### Solution

Use SHA-256 hash (already computed on upload) as the stable document identifier in citations.

#### Files to Modify

| File | Changes |
|------|---------|
| `internal/llm/types.go` | Add `DocumentHash` to `Citation` struct |
| `internal/llm/claude.go` | Update prompts to request document hash |
| `internal/analysis/orchestrator.go` | Match by hash first, filename second |
| `frontend/src/components/DetailView.vue` | Use `document_id` to load correct PDF |

#### Implementation Outline

**1. Update LLM Citation type:**

```go
// internal/llm/types.go

type Citation struct {
    DocumentName string `json:"document_name"`           // For display
    DocumentHash string `json:"document_hash,omitempty"` // First 16 chars of SHA-256
    PageNumber   int    `json:"page_number"`
    Excerpt      string `json:"excerpt"`
}
```

**2. Update LLM prompts:**

```go
// internal/llm/claude.go - buildPDFPrompt()

// Include hash in document list
// DOCUMENTS PROVIDED:
// - contract.pdf (hash: a1b2c3d4e5f67890)
// - amendment.pdf (hash: 98f7e6d5c4b3a210)

// Update citation format in prompt:
// "citation": {
//   "document_name": "<filename>",
//   "document_hash": "<first 16 chars of hash from list above>",
//   "page_number": <int>,
//   "excerpt": "<verbatim quote>"
// }
```

**3. Update citation matching:**

```go
// internal/analysis/orchestrator.go - buildCitationFromResponse()

func buildCitationFromResponse(llmCitation *llm.Citation, docs []agreement.Document) *agreement.Citation {
    if llmCitation == nil {
        return nil
    }

    citation := &agreement.Citation{
        Excerpt:    llmCitation.Excerpt,
        PageNumber: llmCitation.PageNumber,
        Verified:   false,
    }

    // Strategy 1: Match by hash (most reliable)
    if llmCitation.DocumentHash != "" {
        for _, doc := range docs {
            if strings.HasPrefix(doc.SHA256, llmCitation.DocumentHash) {
                citation.DocumentID = doc.ID
                break
            }
        }
    }

    // Strategy 2: Match by filename (fallback)
    if citation.DocumentID == "" && llmCitation.DocumentName != "" {
        for _, doc := range docs {
            if doc.Filename == llmCitation.DocumentName {
                citation.DocumentID = doc.ID
                break
            }
        }
    }

    // Strategy 3: Log and use first document (last resort)
    if citation.DocumentID == "" && len(docs) > 0 {
        log.Printf("WARN: Citation could not be matched to document (name=%s, hash=%s), using first document",
            llmCitation.DocumentName, llmCitation.DocumentHash)
        citation.DocumentID = docs[0].ID
    }

    // Verify excerpt if document found
    if citation.DocumentID != "" {
        citation.Verified = verifyCitationExcerpt(citation, docs)
    }

    return citation
}
```

**4. Update frontend to load correct PDF:**

```javascript
// frontend/src/components/DetailView.vue

// Current: Always loads documents[0]
const currentDocument = computed(() => props.documents[0])

// Target: Load document matching citation
const currentDocument = computed(() => {
    const citedDocId = props.item.citation?.document_id
    if (citedDocId) {
        return props.documents.find(d => d.id === citedDocId) || props.documents[0]
    }
    return props.documents[0]
})
```

#### Testing Requirements

- [ ] Unit test: hash match succeeds
- [ ] Unit test: hash mismatch falls back to filename
- [ ] Unit test: both mismatch logs warning and uses first doc
- [ ] Unit test: duplicate filenames resolved by hash
- [ ] Integration test: end-to-end citation with hash
- [ ] Frontend test: correct PDF loads for citation

#### Acceptance Criteria

- [ ] LLM prompts include document hashes
- [ ] Citations matched by hash first, then filename
- [ ] Fallback to first document is logged
- [ ] Frontend loads correct PDF for multi-document citations
- [ ] Existing citation verification still works

---

### P1-2: Fix Race Condition in Export/Status Handlers

**Severity:** High
**Source:** Both Reviews
**Risk:** Concurrent requests can cause inconsistent exports or panics

#### Problem

Export handlers copy pointer/slice references under lock, then use data after unlocking:

```go
// internal/server/handlers.go:487-490
func (s *Server) handleExportExcel(w http.ResponseWriter, r *http.Request) {
    s.mu.RLock()
    analysis := s.analysis  // Pointer copy, not deep copy
    docs := s.documents     // Slice header copy, not contents
    s.mu.RUnlock()

    // ... uses analysis and docs after unlock
    // If handleSessionReset() runs here, data is cleared mid-export
}
```

**Affected handlers:**
- `handleExportExcel` (line 486)
- `handleExportPDF` (line 520)
- `handleStatus` (line 273)

#### Solution

Hold the read lock through the entire operation, or deep-copy data under lock.

**Option A: Hold lock through serialization (simpler)**

```go
func (s *Server) handleExportExcel(w http.ResponseWriter, r *http.Request) {
    s.mu.RLock()
    defer s.mu.RUnlock()

    if s.analysis == nil {
        WriteBadRequest(w, "No analysis to export", "...")
        return
    }

    // Export while holding lock
    data, err := exporter.ExportFiltered(s.analysis, s.documents, filter)
    // ...
}
```

**Option B: Deep copy (better for long operations)**

```go
func (s *Server) handleExportExcel(w http.ResponseWriter, r *http.Request) {
    // Deep copy under lock
    s.mu.RLock()
    analysis := deepCopyAnalysis(s.analysis)
    docs := deepCopyDocs(s.documents)
    s.mu.RUnlock()

    if analysis == nil {
        WriteBadRequest(w, "No analysis to export", "...")
        return
    }

    // Use copies safely
    data, err := exporter.ExportFiltered(analysis, docs, filter)
    // ...
}
```

#### Recommendation

Use **Option A** (hold lock) for this application because:
- Desktop app with single user — low contention
- Export operations are fast (< 1 second typically)
- Simpler implementation, fewer bugs

#### Files to Modify

| File | Changes |
|------|---------|
| `internal/server/handlers.go` | Update lock scope in export/status handlers |

#### Testing Requirements

- [ ] Race detector test: concurrent export + reset
- [ ] Race detector test: concurrent export + review update
- [ ] Verify exports complete successfully under contention

#### Acceptance Criteria

- [ ] No race conditions detected by `go test -race`
- [ ] Concurrent operations don't corrupt data
- [ ] Export operations complete successfully

---

## Phase 3: Polish

**Goal:** Improve API consistency and user experience.

**Dependencies:** Phases 1-2 should be complete

---

### P2-1: Fix Endpoint Name/Content Mismatch

**Severity:** Medium
**Source:** Codex Review
**Risk:** API confusion — `/api/export/pdf` returns HTML

#### Problem

```go
// internal/server/handlers.go:538
func (s *Server) handleExportPDF(w http.ResponseWriter, r *http.Request) {
    // ...
    exporter := export.NewHTMLExporter()  // Returns HTML!
    w.Header().Set("Content-Type", "text/html; charset=utf-8")
}
```

The function name, endpoint name, and actual behavior are mismatched.

#### Solution

Either:
- **Option A:** Rename to `/api/export/html` and update handler name
- **Option B:** Add `/api/export/html` alias, keep `/api/export/pdf` for compatibility
- **Option C:** Implement actual PDF export using the existing `export/pdf.go`

#### Recommendation

**Option B** for backwards compatibility:
1. Add `/api/export/html` as the canonical endpoint
2. Keep `/api/export/pdf` as deprecated alias (log warning on use)
3. Document the change

#### Files to Modify

| File | Changes |
|------|---------|
| `internal/server/server.go` | Add `/api/export/html` route |
| `internal/server/handlers.go` | Rename handler, add deprecation log |

#### Acceptance Criteria

- [ ] `/api/export/html` returns HTML content
- [ ] `/api/export/pdf` logs deprecation warning, returns HTML
- [ ] Documentation updated

---

### P2-2: Validate user_status Input

**Severity:** Medium
**Source:** Both Reviews
**Risk:** Invalid status values corrupt filtering/export logic

#### Problem

```go
// internal/server/handlers.go:353
s.analysis.Sections[i].Items[j].UserStatus = agreement.UserStatus(req.UserStatus)
// No validation — any string is accepted
```

#### Solution

Validate against allowed values before assignment.

```go
// internal/server/handlers.go

var validStatuses = map[string]bool{
    string(agreement.UserStatusPending):    true,
    string(agreement.UserStatusConfirmed):  true,
    string(agreement.UserStatusOverridden): true,
    string(agreement.UserStatusFlagged):    true,
}

func (s *Server) handleUpdateReview(w http.ResponseWriter, r *http.Request) {
    // ... decode request ...

    if !validStatuses[req.UserStatus] {
        w.WriteHeader(http.StatusBadRequest)
        json.NewEncoder(w).Encode(UpdateReviewResponse{
            Success: false,
            Message: fmt.Sprintf("Invalid status '%s'. Must be one of: pending, confirmed, overridden, flagged",
                req.UserStatus),
        })
        return
    }

    // ... proceed with update ...
}
```

#### Files to Modify

| File | Changes |
|------|---------|
| `internal/server/handlers.go` | Add validation before status assignment |

#### Acceptance Criteria

- [ ] Invalid status values return 400 Bad Request
- [ ] Error message lists valid options
- [ ] Valid status values continue to work

---

### P2-3: Fix Optimistic Save Indicator in Frontend

**Severity:** Medium
**Source:** Codex Review
**Risk:** Users believe save succeeded when it may have failed

#### Problem

```javascript
// frontend/src/components/DetailView.vue:267
async function saveReview() {
    saving.value = true
    emit('save', { ... })  // Fire-and-forget

    await new Promise(resolve => setTimeout(resolve, 500))
    saving.value = false
    saveSuccess.value = true  // Always shows success!
}
```

#### Solution

Await actual save result before showing success.

```javascript
// Option 1: Use callback prop
const props = defineProps({
    // ...
    onSave: { type: Function, required: true }  // Returns Promise
})

async function saveReview() {
    saving.value = true
    saveError.value = null

    try {
        await props.onSave({
            id: props.item.id,
            sectionId: props.item.sectionId,
            user_status: localStatus.value,
            user_override: localOverride.value,
            user_notes: localNotes.value
        })
        saveSuccess.value = true
        setTimeout(() => { saveSuccess.value = false }, 2000)
    } catch (e) {
        saveError.value = e.message || 'Failed to save'
    } finally {
        saving.value = false
    }
}
```

#### Files to Modify

| File | Changes |
|------|---------|
| `frontend/src/components/DetailView.vue` | Await save result |
| `frontend/src/App.vue` | Pass save handler that returns Promise |

#### Acceptance Criteria

- [ ] Success shown only after backend confirms
- [ ] Error state shown on failure
- [ ] User can retry on failure

---

## Phase 4: Housekeeping

**Goal:** Improve observability and clean up minor issues.

**Dependencies:** Can be done anytime, but lower priority than Phases 1-3

---

### P3-1: Add Timing Instrumentation

**Severity:** Low
**Source:** Both Reviews
**Risk:** Cannot validate optimizations or diagnose performance issues

#### Scope

- Add optional `pprof` endpoint (disabled by default)
- Log wall-clock time for LLM calls
- Log batch size and section processing time

#### Files to Modify

| File | Changes |
|------|---------|
| `internal/server/server.go` | Optional pprof endpoint |
| `internal/llm/claude.go` | Log request timing |
| `internal/analysis/orchestrator.go` | Log section timing |
| `internal/config/config.go` | Add `EnableProfiling` option |

---

### P3-2: Update Error Message for Multi-Provider Support

**Severity:** Low
**Source:** Codex Review
**Risk:** Misleading error message

#### Problem

```go
// internal/server/handlers.go:197
Message: "Analysis not available - Vertex AI not configured (set vertex_project in config.json)"
```

This references only Vertex AI despite multi-provider support.

#### Solution

```go
Message: "Analysis not available - no LLM provider configured (check config.json)"
```

---

### P4-1: Remove Dead ScoreForMin Field

**Severity:** Trivial
**Source:** Claude Review

`SelectionConfig.ScoreForMin` is defined but never used. Remove it.

**Files:** `internal/retrieval/selector.go`

---

### P4-2: Use strings.Builder in buildFullText

**Severity:** Trivial
**Source:** Claude Review

O(n²) string concatenation in fallback path. Use `strings.Builder` for linear performance.

**Files:** `internal/analysis/orchestrator.go`

---

## Implementation Checklist

### Phase 1: Resilience ✅ COMPLETE
- [x] P0-1: Implement retry policy
  - [x] Create `internal/llm/retry.go`
  - [x] Update `internal/llm/claude.go`
  - [x] Add unit tests (`internal/llm/retry_test.go`)
  - [x] Add integration tests
- [x] P0-2: Partial failure flag
  - [x] Update `internal/agreement/types.go`
  - [x] Update `internal/analysis/orchestrator.go`
  - [x] Update `internal/server/handlers.go`
  - [x] Update frontend components (`App.vue`)
  - [x] Add tests

### Phase 2: Integrity ✅ COMPLETE
- [x] P1-1: SHA-256 citation identity
  - [x] Update `internal/llm/client.go` (Citation & PDFDocument structs)
  - [x] Update `internal/llm/claude.go` (prompts include hashes)
  - [x] Update `internal/llm/anthropic.go` and `openai.go`
  - [x] Update `internal/analysis/orchestrator.go` (hash-first matching)
  - [x] Update `internal/llm/client_test.go`
- [x] P1-2: Fix race condition
  - [x] Update `internal/server/handlers.go` (hold RLock through entire operation)
  - [x] Add race detector tests (`go test -race ./...` passes)

### Phase 3: Polish ✅ COMPLETE
- [x] P2-1: Endpoint name mismatch
  - [x] Added `/api/export/html` as canonical endpoint
  - [x] Kept `/api/export/pdf` as deprecated alias with warning log
  - [x] Updated frontend to use `/api/export/html`
- [x] P2-2: Validate user_status
  - [x] Added `isValidUserStatus()` validation function
  - [x] Returns 400 Bad Request with valid options on invalid input
- [x] P2-3: Fix save indicator
  - [x] Changed from event emission to Promise-returning callback
  - [x] DetailView now awaits actual save result
  - [x] Added error state display with retry button

### Phase 4: Housekeeping ✅ COMPLETE
- [x] P3-1: Timing instrumentation
  - [x] Added `EnableProfiling` option to config
  - [x] Added optional pprof endpoints at `/debug/pprof/*`
  - [x] Added timing logs for analysis and section processing in orchestrator
- [x] P3-2: Update error message
  - [x] Changed from "Vertex AI not configured" to "no LLM provider configured"
  - [x] Updated integration test expectations
- [x] P4-1: Remove dead field
  - [x] Removed unused `ScoreForMin` from `SelectionConfig` struct
- [x] P4-2: strings.Builder
  - [x] Updated `buildFullText()` to use `strings.Builder` for O(n) performance

---

## Appendix: Review Sources

### Claude Code Quality Review
- Focus: Algorithm simplicity, data modeling, Pike's rules alignment
- Key findings: BM25 sophistication, data model praise, minor code smells

### Codex Code Quality Review
- Focus: Error handling, failure modes, operational reliability
- Key findings: Missing retry logic, silent partial failures, race conditions

### Combined Assessment
Both reviews identified the race condition and citation issues. Codex found critical gaps in error handling that Claude missed. Claude provided deeper algorithm analysis. The combined priority list incorporates findings from both.
