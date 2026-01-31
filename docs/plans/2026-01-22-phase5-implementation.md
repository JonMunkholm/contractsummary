# Phase 5: Polish & Testing - Implementation Plan

> **For Claude:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task.

**Goal:** Finalize the application for production distribution with improved error handling, cross-platform builds, and complete documentation.

**Architecture:** Enhance existing error handling across frontend and backend, add build scripts for Windows/Mac/Linux, and create user documentation.

**Tech Stack:** Go cross-compilation (GOOS/GOARCH), shell scripts, Markdown documentation

---

## Task 1: Error Handling Improvements - Backend

**Files:**
- Modify: `internal/server/handlers.go`
- Modify: `internal/analysis/orchestrator.go`
- Modify: `internal/pdf/extractor.go`
- Create: `internal/server/errors.go`

**Step 1: Create structured error types**

Create `internal/server/errors.go`:
```go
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
```

**Step 2: Update handlers to use structured errors**

Update error responses in `handlers.go` to use `WriteError()` for consistent error format.

**Step 3: Add timeout handling to analysis**

Ensure analysis timeout errors are user-friendly with clear messaging.

**Step 4: Run tests**

```bash
go test ./internal/server/... -v
```

**Step 5: Commit**

```bash
git add internal/server/errors.go internal/server/handlers.go
git commit -m "feat: add structured error handling to API"
```

---

## Task 2: Error Handling Improvements - Frontend

**Files:**
- Modify: `frontend/src/App.vue`
- Create: `frontend/src/components/ErrorMessage.vue`

**Step 1: Create ErrorMessage component**

Create `frontend/src/components/ErrorMessage.vue`:
```vue
<template>
  <div v-if="error" class="error-container" :class="error.severity">
    <div class="error-header">
      <span class="error-icon">⚠️</span>
      <span class="error-title">{{ error.title || 'Error' }}</span>
      <button class="dismiss-btn" @click="$emit('dismiss')">×</button>
    </div>
    <p class="error-message">{{ error.message }}</p>
    <p v-if="error.details" class="error-details">{{ error.details }}</p>
    <button v-if="error.retryable" class="retry-btn" @click="$emit('retry')">
      Try Again
    </button>
  </div>
</template>

<script setup>
defineProps({
  error: { type: Object, default: null }
})
defineEmits(['dismiss', 'retry'])
</script>

<style scoped>
.error-container {
  background: #fff8f8;
  border: 1px solid #f5c6cb;
  border-radius: 8px;
  padding: 16px;
  margin: 20px 0;
}
.error-header {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-bottom: 8px;
}
.error-title {
  font-weight: 600;
  color: #721c24;
  flex: 1;
}
.dismiss-btn {
  background: none;
  border: none;
  font-size: 20px;
  cursor: pointer;
  color: #721c24;
}
.error-message {
  color: #721c24;
  margin: 0;
}
.error-details {
  color: #856404;
  font-size: 13px;
  margin-top: 8px;
}
.retry-btn {
  margin-top: 12px;
  padding: 8px 16px;
  background: #dc3545;
  color: white;
  border: none;
  border-radius: 4px;
  cursor: pointer;
}
.retry-btn:hover {
  background: #c82333;
}
</style>
```

**Step 2: Update App.vue to use ErrorMessage component**

Replace inline error display with the ErrorMessage component and add retry functionality.

**Step 3: Build frontend**

```bash
cd frontend && npm run build
```

**Step 4: Commit**

```bash
git add frontend/src/components/ErrorMessage.vue frontend/src/App.vue
git commit -m "feat: add ErrorMessage component with retry support"
```

---

## Task 3: Loading States & UI Polish

**Files:**
- Modify: `frontend/src/App.vue`
- Modify: `frontend/src/components/TableView.vue`
- Modify: `frontend/src/components/DetailView.vue`

**Step 1: Add loading skeleton for TableView**

Add a loading state while analysis results are being processed.

**Step 2: Add save indicator for DetailView**

Show visual feedback when review is being saved (spinner, then checkmark).

**Step 3: Add unsaved changes warning**

Implement `beforeunload` handler to warn users about unsaved changes.

```javascript
// In App.vue
const hasUnsavedChanges = computed(() => {
  // Check if any items have been modified but not confirmed
  return allItems.value.some(i => i.user_status === 'pending' && i.user_notes)
})

onMounted(() => {
  window.addEventListener('beforeunload', handleBeforeUnload)
})

function handleBeforeUnload(e) {
  if (hasUnsavedChanges.value) {
    e.preventDefault()
    e.returnValue = ''
  }
}
```

**Step 4: Build and test**

```bash
cd frontend && npm run build
```

**Step 5: Commit**

```bash
git add frontend/src/
git commit -m "feat: add loading states and unsaved changes warning"
```

---

## Task 4: Cross-Platform Build Script

**Files:**
- Create: `scripts/build.sh`
- Modify: `build.sh` (rename to `scripts/build-dev.sh`)

**Step 1: Create cross-platform build script**

Create `scripts/build.sh`:
```bash
#!/bin/bash
set -e

VERSION=${1:-"dev"}
BUILD_DIR="dist"

echo "Building ContractSummary v${VERSION}..."

# Build frontend
echo "Building frontend..."
cd frontend
npm ci
npm run build
cd ..

# Copy frontend to embed directory
echo "Copying frontend to server..."
rm -rf internal/server/frontend
cp -r frontend/dist internal/server/frontend

# Build for each platform
echo "Building binaries..."
mkdir -p ${BUILD_DIR}

# Linux AMD64
echo "  - Linux (amd64)..."
GOOS=linux GOARCH=amd64 go build -ldflags "-X main.Version=${VERSION}" \
  -o ${BUILD_DIR}/contractsummary-linux-amd64 ./cmd/contractsummary

# Linux ARM64
echo "  - Linux (arm64)..."
GOOS=linux GOARCH=arm64 go build -ldflags "-X main.Version=${VERSION}" \
  -o ${BUILD_DIR}/contractsummary-linux-arm64 ./cmd/contractsummary

# macOS AMD64
echo "  - macOS (amd64)..."
GOOS=darwin GOARCH=amd64 go build -ldflags "-X main.Version=${VERSION}" \
  -o ${BUILD_DIR}/contractsummary-darwin-amd64 ./cmd/contractsummary

# macOS ARM64 (Apple Silicon)
echo "  - macOS (arm64)..."
GOOS=darwin GOARCH=arm64 go build -ldflags "-X main.Version=${VERSION}" \
  -o ${BUILD_DIR}/contractsummary-darwin-arm64 ./cmd/contractsummary

# Windows AMD64
echo "  - Windows (amd64)..."
GOOS=windows GOARCH=amd64 go build -ldflags "-X main.Version=${VERSION}" \
  -o ${BUILD_DIR}/contractsummary-windows-amd64.exe ./cmd/contractsummary

echo ""
echo "Build complete! Binaries in ${BUILD_DIR}/"
ls -lh ${BUILD_DIR}/
```

**Step 2: Make script executable**

```bash
chmod +x scripts/build.sh
```

**Step 3: Test build script**

```bash
./scripts/build.sh 1.0.0
```

**Step 4: Verify binaries exist**

```bash
ls -la dist/
```

**Step 5: Commit**

```bash
git add scripts/build.sh
git commit -m "feat: add cross-platform build script"
```

---

## Task 5: Version Flag in Main

**Files:**
- Modify: `cmd/contractsummary/main.go`

**Step 1: Add version flag**

Update `main.go` to support `-version` flag:
```go
package main

import (
	"flag"
	"fmt"
	"os"
	// ... existing imports
)

var Version = "dev"

func main() {
	versionFlag := flag.Bool("version", false, "Print version and exit")
	flag.Parse()

	if *versionFlag {
		fmt.Printf("ContractSummary v%s\n", Version)
		os.Exit(0)
	}

	// ... rest of main
}
```

**Step 2: Test version flag**

```bash
go run ./cmd/contractsummary -version
```

**Step 3: Commit**

```bash
git add cmd/contractsummary/main.go
git commit -m "feat: add -version flag"
```

---

## Task 6: User Documentation

**Files:**
- Modify: `README.md`
- Create: `docs/USER_GUIDE.md`
- Create: `docs/TEMPLATE_GUIDE.md`

**Step 1: Create User Guide**

Create `docs/USER_GUIDE.md` with:
- Installation instructions (download binary, add config)
- Quick start workflow
- UI walkthrough with screenshots placeholders
- Export options explanation
- Troubleshooting section

**Step 2: Create Template Guide**

Create `docs/TEMPLATE_GUIDE.md` with:
- Template JSON structure
- How to create custom templates
- Example templates for different use cases
- Prompt engineering tips for better LLM results

**Step 3: Update README**

- Mark Phase 5 as complete
- Add links to documentation
- Add release/download section

**Step 4: Commit**

```bash
git add README.md docs/USER_GUIDE.md docs/TEMPLATE_GUIDE.md
git commit -m "docs: add user guide and template guide"
```

---

## Task 7: Final Integration Test

**Files:**
- Create: `scripts/smoke-test.sh`

**Step 1: Create smoke test script**

Create `scripts/smoke-test.sh`:
```bash
#!/bin/bash
set -e

echo "Running ContractSummary smoke tests..."

# Build
echo "1. Building..."
go build -o /tmp/contractsummary ./cmd/contractsummary

# Start server in background
echo "2. Starting server..."
/tmp/contractsummary &
SERVER_PID=$!
sleep 2

# Test health endpoint
echo "3. Testing health endpoint..."
curl -s http://localhost:8080/api/health | grep -q "ok"
echo "   ✅ Health check passed"

# Test status endpoint
echo "4. Testing status endpoint..."
curl -s http://localhost:8080/api/status | grep -q "document_count"
echo "   ✅ Status check passed"

# Cleanup
echo "5. Cleaning up..."
kill $SERVER_PID 2>/dev/null || true
rm /tmp/contractsummary

echo ""
echo "✅ All smoke tests passed!"
```

**Step 2: Make executable and run**

```bash
chmod +x scripts/smoke-test.sh
./scripts/smoke-test.sh
```

**Step 3: Commit**

```bash
git add scripts/smoke-test.sh
git commit -m "test: add smoke test script"
```

---

## Task 8: Final README Update & Tag

**Step 1: Update README with Phase 5 completion**

Mark Phase 5 complete in README.md.

**Step 2: Run all tests**

```bash
go test ./... -v
cd frontend && npm run build
```

**Step 3: Final commit**

```bash
git add README.md
git commit -m "docs: mark Phase 5 complete - v1.0.0 ready"
```

**Step 4: Create release tag**

```bash
git tag -a v1.0.0 -m "Version 1.0.0 - MVP Complete"
```

---

## Deliverables Checklist

- [ ] Structured API error handling
- [ ] Frontend ErrorMessage component with retry
- [ ] Loading states and unsaved changes warning
- [ ] Cross-platform build script (Linux, macOS, Windows)
- [ ] Version flag (`-version`)
- [ ] User documentation (USER_GUIDE.md)
- [ ] Template documentation (TEMPLATE_GUIDE.md)
- [ ] Smoke test script
- [ ] v1.0.0 release tag
