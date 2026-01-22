# Phase 3: Review Interface - Implementation Plan

> **For Claude:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task.

**Goal:** Build a dual-view review interface where accountants can review analysis results, navigate between items, view source citations in PDFs, and override/confirm AI findings.

**Architecture:** Vue frontend with two primary views - TableView for overview/filtering and DetailView for item-by-item review with PDF viewer. Backend serves PDF pages and maintains review state in memory.

**Tech Stack:** Vue 3, PDF.js for in-browser PDF rendering, chi router for new API endpoints

---

## Task 1: Table View Component

**Files:**
- Create: `frontend/src/components/TableView.vue`
- Modify: `frontend/src/App.vue`

**Step 1: Create TableView component with basic structure**

Create `frontend/src/components/TableView.vue`:
```vue
<template>
  <div class="table-view">
    <div class="table-controls">
      <div class="filter-group">
        <label>Filter by Status:</label>
        <select v-model="filterStatus">
          <option value="">All</option>
          <option value="pending">Pending</option>
          <option value="confirmed">Confirmed</option>
          <option value="overridden">Overridden</option>
        </select>
      </div>
      <div class="filter-group">
        <label>Filter by Confidence:</label>
        <select v-model="filterConfidence">
          <option value="">All</option>
          <option value="high">High</option>
          <option value="medium">Medium</option>
          <option value="low">Low</option>
        </select>
      </div>
      <div class="filter-group">
        <label>Section:</label>
        <select v-model="filterSection">
          <option value="">All Sections</option>
          <option v-for="section in sections" :key="section.id" :value="section.id">
            {{ section.title }}
          </option>
        </select>
      </div>
    </div>

    <table class="results-table">
      <thead>
        <tr>
          <th @click="sortBy('section')">Section</th>
          <th @click="sortBy('prompt')">Question</th>
          <th @click="sortBy('answer')">Answer</th>
          <th @click="sortBy('confidence')">Confidence</th>
          <th @click="sortBy('status')">Status</th>
          <th>Actions</th>
        </tr>
      </thead>
      <tbody>
        <tr v-for="item in filteredItems" :key="item.id"
            :class="['item-row', item.llm_confidence]"
            @click="$emit('select-item', item)">
          <td>{{ item.sectionTitle }}</td>
          <td class="prompt-cell">{{ item.prompt }}</td>
          <td class="answer-cell">{{ truncate(item.llm_answer, 50) }}</td>
          <td>
            <span :class="['confidence-badge', item.llm_confidence]">
              {{ item.llm_confidence }}
            </span>
          </td>
          <td>
            <span :class="['status-badge', item.user_status]">
              {{ item.user_status }}
            </span>
          </td>
          <td>
            <button class="btn-small" @click.stop="$emit('select-item', item)">
              Review
            </button>
          </td>
        </tr>
      </tbody>
    </table>

    <div class="table-summary">
      Showing {{ filteredItems.length }} of {{ allItems.length }} items
      | Pending: {{ pendingCount }} | Confirmed: {{ confirmedCount }}
    </div>
  </div>
</template>

<script setup>
import { ref, computed } from 'vue'

const props = defineProps({
  analysis: { type: Object, required: true }
})

defineEmits(['select-item'])

const filterStatus = ref('')
const filterConfidence = ref('')
const filterSection = ref('')
const sortColumn = ref('section')
const sortAsc = ref(true)

const sections = computed(() => props.analysis?.sections || [])

const allItems = computed(() => {
  const items = []
  for (const section of sections.value) {
    for (const item of section.items) {
      items.push({
        ...item,
        sectionId: section.id,
        sectionTitle: section.title
      })
    }
  }
  return items
})

const filteredItems = computed(() => {
  let items = [...allItems.value]

  if (filterStatus.value) {
    items = items.filter(i => i.user_status === filterStatus.value)
  }
  if (filterConfidence.value) {
    items = items.filter(i => i.llm_confidence === filterConfidence.value)
  }
  if (filterSection.value) {
    items = items.filter(i => i.sectionId === filterSection.value)
  }

  // Sort
  items.sort((a, b) => {
    const aVal = a[sortColumn.value] || ''
    const bVal = b[sortColumn.value] || ''
    const cmp = aVal.localeCompare(bVal)
    return sortAsc.value ? cmp : -cmp
  })

  return items
})

const pendingCount = computed(() =>
  allItems.value.filter(i => i.user_status === 'pending').length
)
const confirmedCount = computed(() =>
  allItems.value.filter(i => i.user_status === 'confirmed').length
)

function sortBy(column) {
  if (sortColumn.value === column) {
    sortAsc.value = !sortAsc.value
  } else {
    sortColumn.value = column
    sortAsc.value = true
  }
}

function truncate(text, length) {
  if (!text || text.length <= length) return text
  return text.substring(0, length) + '...'
}
</script>

<style scoped>
.table-view {
  margin-top: 20px;
}

.table-controls {
  display: flex;
  gap: 20px;
  margin-bottom: 15px;
  padding: 15px;
  background: #f8f9fa;
  border-radius: 8px;
}

.filter-group {
  display: flex;
  align-items: center;
  gap: 8px;
}

.filter-group label {
  font-size: 14px;
  color: #666;
}

.filter-group select {
  padding: 6px 10px;
  border: 1px solid #ddd;
  border-radius: 4px;
  font-size: 14px;
}

.results-table {
  width: 100%;
  border-collapse: collapse;
  font-size: 14px;
}

.results-table th {
  text-align: left;
  padding: 12px;
  background: #f0f0f0;
  border-bottom: 2px solid #ddd;
  cursor: pointer;
  user-select: none;
}

.results-table th:hover {
  background: #e8e8e8;
}

.results-table td {
  padding: 12px;
  border-bottom: 1px solid #eee;
}

.item-row {
  cursor: pointer;
  transition: background 0.2s;
}

.item-row:hover {
  background: #f5f8ff;
}

.item-row.low {
  background: #fff8f8;
}

.prompt-cell {
  max-width: 300px;
}

.answer-cell {
  max-width: 200px;
  color: #333;
}

.confidence-badge, .status-badge {
  display: inline-block;
  padding: 3px 8px;
  border-radius: 12px;
  font-size: 12px;
  font-weight: 600;
  text-transform: uppercase;
}

.confidence-badge.high { background: #d4edda; color: #155724; }
.confidence-badge.medium { background: #fff3cd; color: #856404; }
.confidence-badge.low { background: #f8d7da; color: #721c24; }

.status-badge.pending { background: #e2e3e5; color: #383d41; }
.status-badge.confirmed { background: #d4edda; color: #155724; }
.status-badge.overridden { background: #cce5ff; color: #004085; }

.btn-small {
  padding: 4px 10px;
  font-size: 12px;
  background: #4a90d9;
  color: white;
  border: none;
  border-radius: 4px;
  cursor: pointer;
}

.btn-small:hover {
  background: #357abd;
}

.table-summary {
  margin-top: 15px;
  padding: 10px;
  background: #f8f9fa;
  border-radius: 4px;
  font-size: 13px;
  color: #666;
}
</style>
```

**Step 2: Integrate into App.vue**

Update `frontend/src/App.vue` to include TableView when analysis exists.

**Step 3: Build and verify**

Run:
```bash
cd frontend && npm run build && cd ..
go build ./cmd/contractsummary
```

**Step 4: Commit**

```bash
git add frontend/
git commit -m "feat(frontend): add TableView component with filtering and sorting"
```

---

## Task 2: Detail View Component

**Files:**
- Create: `frontend/src/components/DetailView.vue`
- Modify: `frontend/src/App.vue`

**Step 1: Create DetailView component**

Create `frontend/src/components/DetailView.vue`:
```vue
<template>
  <div class="detail-view">
    <div class="detail-header">
      <button class="back-btn" @click="$emit('back')">← Back to Table</button>
      <div class="nav-controls">
        <button :disabled="!hasPrev" @click="$emit('prev')">← Previous</button>
        <span class="nav-position">{{ currentIndex + 1 }} of {{ totalItems }}</span>
        <button :disabled="!hasNext" @click="$emit('next')">Next →</button>
      </div>
    </div>

    <div class="detail-content">
      <!-- Left: Item Details -->
      <div class="item-panel">
        <div class="section-badge">{{ item.sectionTitle }}</div>

        <h3 class="item-prompt">{{ item.prompt }}</h3>

        <div class="guidance-box">
          <strong>Guidance:</strong> {{ item.guidance }}
        </div>

        <div class="answer-section">
          <h4>AI Analysis</h4>
          <div class="llm-answer">{{ item.llm_answer }}</div>
          <div class="confidence-row">
            <span :class="['confidence-badge', item.llm_confidence]">
              {{ item.llm_confidence }} confidence
            </span>
          </div>
        </div>

        <div v-if="item.citation" class="citation-section">
          <h4>Source Citation</h4>
          <div class="citation-box" @click="$emit('show-citation', item.citation)">
            <div class="citation-page">Page {{ item.citation.page_number }}</div>
            <div class="citation-excerpt">"{{ item.citation.excerpt }}"</div>
            <button class="view-source-btn">View in Document →</button>
          </div>
        </div>

        <div class="review-section">
          <h4>Your Review</h4>

          <div class="status-controls">
            <label>Status:</label>
            <div class="status-buttons">
              <button
                :class="['status-btn', { active: localStatus === 'confirmed' }]"
                @click="localStatus = 'confirmed'">
                ✓ Confirm
              </button>
              <button
                :class="['status-btn', { active: localStatus === 'overridden' }]"
                @click="localStatus = 'overridden'">
                ✎ Override
              </button>
            </div>
          </div>

          <div v-if="localStatus === 'overridden'" class="override-section">
            <label>Your Answer:</label>
            <textarea v-model="localOverride" rows="3"
                      placeholder="Enter your corrected answer..."></textarea>
          </div>

          <div class="notes-section">
            <label>Notes:</label>
            <textarea v-model="localNotes" rows="2"
                      placeholder="Add review notes..."></textarea>
          </div>

          <button class="save-btn" @click="saveReview" :disabled="!hasChanges">
            Save Review
          </button>
        </div>
      </div>

      <!-- Right: PDF Viewer -->
      <div class="pdf-panel">
        <div class="pdf-header">
          <span>{{ currentDocument?.filename || 'Document' }}</span>
          <div class="page-nav">
            <button @click="prevPage" :disabled="currentPage <= 1">←</button>
            <span>Page {{ currentPage }} of {{ totalPages }}</span>
            <button @click="nextPage" :disabled="currentPage >= totalPages">→</button>
          </div>
        </div>
        <div class="pdf-canvas-container">
          <canvas ref="pdfCanvas"></canvas>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, watch, onMounted } from 'vue'

const props = defineProps({
  item: { type: Object, required: true },
  currentIndex: { type: Number, default: 0 },
  totalItems: { type: Number, default: 0 },
  documents: { type: Array, default: () => [] }
})

const emit = defineEmits(['back', 'prev', 'next', 'show-citation', 'save'])

const localStatus = ref(props.item.user_status || 'pending')
const localOverride = ref(props.item.user_override || '')
const localNotes = ref(props.item.user_notes || '')

const currentPage = ref(1)
const totalPages = ref(1)
const pdfCanvas = ref(null)

const hasPrev = computed(() => props.currentIndex > 0)
const hasNext = computed(() => props.currentIndex < props.totalItems - 1)

const currentDocument = computed(() => props.documents[0])

const hasChanges = computed(() => {
  return localStatus.value !== props.item.user_status ||
         localOverride.value !== (props.item.user_override || '') ||
         localNotes.value !== (props.item.user_notes || '')
})

// Reset local state when item changes
watch(() => props.item, (newItem) => {
  localStatus.value = newItem.user_status || 'pending'
  localOverride.value = newItem.user_override || ''
  localNotes.value = newItem.user_notes || ''

  // Jump to citation page if available
  if (newItem.citation?.page_number) {
    currentPage.value = newItem.citation.page_number
  }
}, { immediate: true })

function saveReview() {
  emit('save', {
    id: props.item.id,
    sectionId: props.item.sectionId,
    user_status: localStatus.value,
    user_override: localOverride.value,
    user_notes: localNotes.value
  })
}

function prevPage() {
  if (currentPage.value > 1) currentPage.value--
}

function nextPage() {
  if (currentPage.value < totalPages.value) currentPage.value++
}

// PDF rendering would use PDF.js - placeholder for now
onMounted(() => {
  // TODO: Initialize PDF.js and render document
})
</script>

<style scoped>
.detail-view {
  display: flex;
  flex-direction: column;
  height: calc(100vh - 200px);
  min-height: 600px;
}

.detail-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 15px;
  background: #f8f9fa;
  border-radius: 8px 8px 0 0;
}

.back-btn {
  padding: 8px 16px;
  background: #6c757d;
  color: white;
  border: none;
  border-radius: 4px;
  cursor: pointer;
}

.nav-controls {
  display: flex;
  align-items: center;
  gap: 10px;
}

.nav-controls button {
  padding: 6px 12px;
  background: #4a90d9;
  color: white;
  border: none;
  border-radius: 4px;
  cursor: pointer;
}

.nav-controls button:disabled {
  background: #ccc;
  cursor: not-allowed;
}

.nav-position {
  font-size: 14px;
  color: #666;
}

.detail-content {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 20px;
  flex: 1;
  overflow: hidden;
}

.item-panel {
  padding: 20px;
  overflow-y: auto;
}

.section-badge {
  display: inline-block;
  padding: 4px 10px;
  background: #e9ecef;
  border-radius: 4px;
  font-size: 12px;
  color: #666;
  margin-bottom: 10px;
}

.item-prompt {
  font-size: 18px;
  color: #333;
  margin: 0 0 15px 0;
}

.guidance-box {
  padding: 12px;
  background: #f8f9fa;
  border-radius: 4px;
  font-size: 14px;
  color: #666;
  margin-bottom: 20px;
}

.answer-section, .citation-section, .review-section {
  margin-bottom: 20px;
}

.answer-section h4, .citation-section h4, .review-section h4 {
  font-size: 14px;
  color: #666;
  margin: 0 0 10px 0;
  text-transform: uppercase;
}

.llm-answer {
  padding: 12px;
  background: #fff;
  border: 1px solid #e0e0e0;
  border-radius: 4px;
  margin-bottom: 10px;
}

.confidence-badge {
  display: inline-block;
  padding: 4px 10px;
  border-radius: 12px;
  font-size: 12px;
  font-weight: 600;
}

.confidence-badge.high { background: #d4edda; color: #155724; }
.confidence-badge.medium { background: #fff3cd; color: #856404; }
.confidence-badge.low { background: #f8d7da; color: #721c24; }

.citation-box {
  padding: 12px;
  background: #fff;
  border: 1px solid #4a90d9;
  border-left: 4px solid #4a90d9;
  border-radius: 4px;
  cursor: pointer;
}

.citation-box:hover {
  background: #f5f8ff;
}

.citation-page {
  font-weight: 600;
  color: #4a90d9;
  margin-bottom: 5px;
}

.citation-excerpt {
  font-style: italic;
  color: #555;
  margin-bottom: 10px;
}

.view-source-btn {
  padding: 4px 10px;
  background: #4a90d9;
  color: white;
  border: none;
  border-radius: 4px;
  font-size: 12px;
  cursor: pointer;
}

.status-controls {
  margin-bottom: 15px;
}

.status-controls label {
  display: block;
  font-size: 14px;
  color: #666;
  margin-bottom: 8px;
}

.status-buttons {
  display: flex;
  gap: 10px;
}

.status-btn {
  padding: 8px 16px;
  border: 2px solid #ddd;
  background: #fff;
  border-radius: 4px;
  cursor: pointer;
  transition: all 0.2s;
}

.status-btn.active {
  border-color: #4a90d9;
  background: #e8f0fe;
}

.override-section, .notes-section {
  margin-bottom: 15px;
}

.override-section label, .notes-section label {
  display: block;
  font-size: 14px;
  color: #666;
  margin-bottom: 8px;
}

.override-section textarea, .notes-section textarea {
  width: 100%;
  padding: 10px;
  border: 1px solid #ddd;
  border-radius: 4px;
  font-family: inherit;
  resize: vertical;
}

.save-btn {
  padding: 10px 24px;
  background: #28a745;
  color: white;
  border: none;
  border-radius: 4px;
  font-size: 14px;
  cursor: pointer;
}

.save-btn:disabled {
  background: #ccc;
  cursor: not-allowed;
}

.pdf-panel {
  display: flex;
  flex-direction: column;
  background: #f0f0f0;
  border-radius: 4px;
  overflow: hidden;
}

.pdf-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 10px 15px;
  background: #333;
  color: white;
  font-size: 14px;
}

.page-nav {
  display: flex;
  align-items: center;
  gap: 10px;
}

.page-nav button {
  padding: 4px 10px;
  background: #555;
  color: white;
  border: none;
  border-radius: 4px;
  cursor: pointer;
}

.page-nav button:disabled {
  background: #444;
  color: #888;
}

.pdf-canvas-container {
  flex: 1;
  overflow: auto;
  display: flex;
  justify-content: center;
  padding: 20px;
  background: #525659;
}

.pdf-canvas-container canvas {
  max-width: 100%;
  box-shadow: 0 2px 10px rgba(0,0,0,0.3);
}
</style>
```

**Step 2: Update App.vue with view switching**

Add state for current view and selected item in App.vue.

**Step 3: Build and verify**

Run:
```bash
cd frontend && npm run build && cd ..
```

**Step 4: Commit**

```bash
git add frontend/
git commit -m "feat(frontend): add DetailView component with review controls"
```

---

## Task 3: PDF Page API Endpoint

**Files:**
- Modify: `internal/server/handlers.go`
- Modify: `internal/server/server.go`

**Step 1: Add test for PDF page endpoint**

Add to `internal/server/server_test.go`:
```go
func TestPDFPageEndpoint_NoDocument(t *testing.T) {
	srv := New(":8080", nil)

	req := httptest.NewRequest("GET", "/api/pdf/doc-1/page/1", nil)
	w := httptest.NewRecorder()

	srv.router.ServeHTTP(w, req)

	if w.Code != http.StatusNotFound {
		t.Errorf("expected status 404, got %d", w.Code)
	}
}
```

**Step 2: Add PDF page handler**

Add to `internal/server/handlers.go`:
```go
func (s *Server) handlePDFPage(w http.ResponseWriter, r *http.Request) {
	docID := chi.URLParam(r, "docID")
	pageStr := chi.URLParam(r, "page")

	page, err := strconv.Atoi(pageStr)
	if err != nil || page < 1 {
		http.Error(w, "Invalid page number", http.StatusBadRequest)
		return
	}

	// Find document
	docs := s.GetDocuments()
	var doc *agreement.Document
	for i := range docs {
		if docs[i].ID == docID {
			doc = &docs[i]
			break
		}
	}

	if doc == nil {
		http.Error(w, "Document not found", http.StatusNotFound)
		return
	}

	if doc.RawPDF == nil {
		http.Error(w, "PDF data not available", http.StatusNotFound)
		return
	}

	// Return the raw PDF for now - frontend PDF.js will handle page rendering
	// In production, could render specific page as image
	w.Header().Set("Content-Type", "application/pdf")
	w.Header().Set("Content-Disposition", fmt.Sprintf("inline; filename=%s", doc.Filename))
	w.Write(doc.RawPDF)
}
```

**Step 3: Add route**

Update routes in `internal/server/server.go`:
```go
r.Get("/pdf/{docID}/page/{page}", s.handlePDFPage)
```

**Step 4: Run tests and commit**

```bash
go test ./internal/server/... -v
git add internal/server/
git commit -m "feat(server): add PDF page API endpoint"
```

---

## Task 4: Update Review Status API

**Files:**
- Modify: `internal/server/handlers.go`
- Create test in `internal/server/integration_test.go`

**Step 1: Add test for update review endpoint**

Add to `internal/server/integration_test.go`:
```go
func TestUpdateReviewEndpoint(t *testing.T) {
	srv := New(":8080", nil)

	// Set up mock data
	mockClient := &mockLLMClient{
		response: &llm.AnalysisResponse{
			Answer:     "Yes",
			Confidence: "high",
		},
	}
	srv.SetOrchestrator(analysis.New(mockClient))
	srv.SetTemplate(createTestTemplate())

	srv.AddDocument(agreement.Document{
		ID:            "doc-1",
		Filename:      "test.pdf",
		ExtractedText: "Test content",
	})

	// Run analysis to create results
	req := httptest.NewRequest("POST", "/api/analyze", nil)
	w := httptest.NewRecorder()
	srv.router.ServeHTTP(w, req)

	// Now update a review item
	updateBody := `{
		"section_id": "test_section",
		"item_id": "test_item_1",
		"user_status": "confirmed",
		"user_notes": "Verified manually"
	}`

	req = httptest.NewRequest("POST", "/api/review/update",
		strings.NewReader(updateBody))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()

	srv.router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", w.Code)
	}
}
```

**Step 2: Add update review handler**

Add to `internal/server/handlers.go`:
```go
type UpdateReviewRequest struct {
	SectionID    string `json:"section_id"`
	ItemID       string `json:"item_id"`
	UserStatus   string `json:"user_status"`
	UserOverride string `json:"user_override"`
	UserNotes    string `json:"user_notes"`
}

type UpdateReviewResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
}

func (s *Server) handleUpdateReview(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	var req UpdateReviewRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(UpdateReviewResponse{
			Success: false,
			Message: "Invalid request body",
		})
		return
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	if s.analysis == nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(UpdateReviewResponse{
			Success: false,
			Message: "No analysis to update",
		})
		return
	}

	// Find and update the item
	found := false
	for i := range s.analysis.Sections {
		if s.analysis.Sections[i].ID == req.SectionID {
			for j := range s.analysis.Sections[i].Items {
				if s.analysis.Sections[i].Items[j].ID == req.ItemID {
					s.analysis.Sections[i].Items[j].UserStatus = agreement.UserStatus(req.UserStatus)
					s.analysis.Sections[i].Items[j].UserOverride = req.UserOverride
					s.analysis.Sections[i].Items[j].UserNotes = req.UserNotes
					found = true
					break
				}
			}
		}
	}

	if !found {
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(UpdateReviewResponse{
			Success: false,
			Message: "Item not found",
		})
		return
	}

	json.NewEncoder(w).Encode(UpdateReviewResponse{
		Success: true,
		Message: "Review updated",
	})
}
```

**Step 3: Add route**

```go
r.Post("/review/update", s.handleUpdateReview)
```

**Step 4: Run tests and commit**

```bash
go test ./internal/server/... -v
git add internal/server/
git commit -m "feat(server): add review update API endpoint"
```

---

## Task 5: PDF.js Integration

**Files:**
- Modify: `frontend/src/components/DetailView.vue`
- Modify: `frontend/package.json`

**Step 1: Install PDF.js**

```bash
cd frontend
npm install pdfjs-dist
```

**Step 2: Create PDF viewer composable**

Create `frontend/src/composables/usePdfViewer.js`:
```javascript
import { ref, watch } from 'vue'
import * as pdfjsLib from 'pdfjs-dist'

// Set worker source
pdfjsLib.GlobalWorkerOptions.workerSrc =
  `https://cdnjs.cloudflare.com/ajax/libs/pdf.js/${pdfjsLib.version}/pdf.worker.min.js`

export function usePdfViewer(canvasRef) {
  const pdfDoc = ref(null)
  const currentPage = ref(1)
  const totalPages = ref(0)
  const loading = ref(false)
  const error = ref(null)

  async function loadPdf(url) {
    loading.value = true
    error.value = null

    try {
      const loadingTask = pdfjsLib.getDocument(url)
      pdfDoc.value = await loadingTask.promise
      totalPages.value = pdfDoc.value.numPages
      currentPage.value = 1
      await renderPage(1)
    } catch (e) {
      error.value = e.message
    } finally {
      loading.value = false
    }
  }

  async function renderPage(pageNum) {
    if (!pdfDoc.value || !canvasRef.value) return

    const page = await pdfDoc.value.getPage(pageNum)
    const canvas = canvasRef.value
    const context = canvas.getContext('2d')

    const scale = 1.5
    const viewport = page.getViewport({ scale })

    canvas.height = viewport.height
    canvas.width = viewport.width

    await page.render({
      canvasContext: context,
      viewport: viewport
    }).promise
  }

  function goToPage(pageNum) {
    if (pageNum >= 1 && pageNum <= totalPages.value) {
      currentPage.value = pageNum
      renderPage(pageNum)
    }
  }

  function nextPage() {
    goToPage(currentPage.value + 1)
  }

  function prevPage() {
    goToPage(currentPage.value - 1)
  }

  watch(currentPage, (newPage) => {
    renderPage(newPage)
  })

  return {
    loadPdf,
    currentPage,
    totalPages,
    loading,
    error,
    goToPage,
    nextPage,
    prevPage
  }
}
```

**Step 3: Update DetailView to use PDF.js**

Update DetailView.vue to use the composable and load PDFs from the API.

**Step 4: Build and verify**

```bash
cd frontend && npm run build && cd ..
rm -rf internal/server/dist && cp -r frontend/dist internal/server/dist
```

**Step 5: Commit**

```bash
git add frontend/ internal/server/dist/
git commit -m "feat(frontend): integrate PDF.js for document viewing"
```

---

## Task 6: View Navigation and State Management

**Files:**
- Modify: `frontend/src/App.vue`

**Step 1: Update App.vue with complete view management**

Update `frontend/src/App.vue`:
```vue
<template>
  <div class="app">
    <header>
      <h1>ContractSummary</h1>
      <p>Revenue Recognition Contract Analysis Tool</p>
    </header>

    <main>
      <!-- Upload Section (shown when no analysis) -->
      <section v-if="!analysis" class="upload-section">
        <h2>Upload Contract Documents</h2>
        <FileUpload @uploaded="handleUploaded" />
      </section>

      <!-- Analyze Button -->
      <section v-if="documents.length > 0 && !analysis" class="action-section">
        <button class="analyze-btn" @click="startAnalysis" :disabled="analyzing">
          {{ analyzing ? 'Analyzing...' : 'Analyze Contracts' }}
        </button>
      </section>

      <!-- Progress -->
      <AnalysisProgress
        v-if="analyzing"
        :analyzing="analyzing"
        :message="progressMessage"
      />

      <!-- Error -->
      <div v-if="error" class="error-message">
        {{ error }}
      </div>

      <!-- Results: Table or Detail View -->
      <template v-if="analysis">
        <div class="view-toggle" v-if="currentView === 'table'">
          <span class="results-count">
            {{ confirmedCount }} of {{ totalItemCount }} items reviewed
          </span>
        </div>

        <TableView
          v-if="currentView === 'table'"
          :analysis="analysis"
          @select-item="selectItem"
        />

        <DetailView
          v-if="currentView === 'detail' && selectedItem"
          :item="selectedItem"
          :current-index="selectedIndex"
          :total-items="allItems.length"
          :documents="documents"
          @back="currentView = 'table'"
          @prev="navigateItem(-1)"
          @next="navigateItem(1)"
          @save="saveReview"
          @show-citation="showCitation"
        />

        <section v-if="currentView === 'table'" class="action-section">
          <button class="secondary-btn" @click="startOver">
            Start New Analysis
          </button>
        </section>
      </template>
    </main>
  </div>
</template>

<script setup>
import { ref, computed } from 'vue'
import FileUpload from './components/FileUpload.vue'
import AnalysisProgress from './components/AnalysisProgress.vue'
import TableView from './components/TableView.vue'
import DetailView from './components/DetailView.vue'

const documents = ref([])
const analyzing = ref(false)
const progressMessage = ref('')
const analysis = ref(null)
const error = ref(null)
const currentView = ref('table')
const selectedItem = ref(null)
const selectedIndex = ref(0)

const allItems = computed(() => {
  if (!analysis.value) return []
  const items = []
  for (const section of analysis.value.sections) {
    for (const item of section.items) {
      items.push({
        ...item,
        sectionId: section.id,
        sectionTitle: section.title
      })
    }
  }
  return items
})

const totalItemCount = computed(() => allItems.value.length)
const confirmedCount = computed(() =>
  allItems.value.filter(i => i.user_status === 'confirmed' || i.user_status === 'overridden').length
)

function handleUploaded(docs) {
  documents.value = docs
  error.value = null
}

async function startAnalysis() {
  analyzing.value = true
  progressMessage.value = 'Sending documents for analysis...'
  error.value = null

  try {
    const response = await fetch('/api/analyze', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' }
    })

    const result = await response.json()

    if (result.success) {
      analysis.value = result.analysis
      progressMessage.value = 'Analysis complete!'
    } else {
      error.value = result.message
    }
  } catch (e) {
    error.value = 'Analysis failed: ' + e.message
  } finally {
    analyzing.value = false
  }
}

function selectItem(item) {
  selectedItem.value = item
  selectedIndex.value = allItems.value.findIndex(i => i.id === item.id)
  currentView.value = 'detail'
}

function navigateItem(delta) {
  const newIndex = selectedIndex.value + delta
  if (newIndex >= 0 && newIndex < allItems.value.length) {
    selectedIndex.value = newIndex
    selectedItem.value = allItems.value[newIndex]
  }
}

async function saveReview(reviewData) {
  try {
    const response = await fetch('/api/review/update', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({
        section_id: reviewData.sectionId,
        item_id: reviewData.id,
        user_status: reviewData.user_status,
        user_override: reviewData.user_override,
        user_notes: reviewData.user_notes
      })
    })

    const result = await response.json()

    if (result.success) {
      // Update local state
      const item = allItems.value.find(i => i.id === reviewData.id)
      if (item) {
        item.user_status = reviewData.user_status
        item.user_override = reviewData.user_override
        item.user_notes = reviewData.user_notes
      }

      // Also update analysis state
      for (const section of analysis.value.sections) {
        for (const sItem of section.items) {
          if (sItem.id === reviewData.id) {
            sItem.user_status = reviewData.user_status
            sItem.user_override = reviewData.user_override
            sItem.user_notes = reviewData.user_notes
          }
        }
      }
    }
  } catch (e) {
    error.value = 'Failed to save review: ' + e.message
  }
}

function showCitation(citation) {
  // Navigate PDF to citation page - handled by DetailView
  console.log('Show citation:', citation)
}

function startOver() {
  documents.value = []
  analysis.value = null
  error.value = null
  currentView.value = 'table'
  selectedItem.value = null
}
</script>
```

**Step 2: Build and test**

```bash
cd frontend && npm run build && cd ..
rm -rf internal/server/dist && cp -r frontend/dist internal/server/dist
go build ./cmd/contractsummary
```

**Step 3: Commit**

```bash
git add frontend/ internal/server/dist/
git commit -m "feat(frontend): add view navigation and review state management"
```

---

## Task 7: End-to-End Review Flow Test

**Files:**
- Manual testing

**Step 1: Rebuild the application**

```bash
./build.sh
```

**Step 2: Create test config with API key**

Ensure `config.json` has a valid API key.

**Step 3: Test the complete flow**

1. Upload a sample contract PDF
2. Click "Analyze Contracts"
3. View results in Table View
4. Filter by confidence level
5. Click on an item to open Detail View
6. Verify PDF displays
7. Navigate to citation page
8. Confirm or override the item
9. Add notes
10. Save and return to table
11. Verify status updated

**Step 4: Final commit**

```bash
git add .
git commit -m "feat: complete Phase 3 - Review Interface"
```

---

## Phase 3 Summary

After completing all tasks, the application will:

1. ✅ Accept PDF uploads (Phase 1)
2. ✅ Extract text from PDFs (Phase 1)
3. ✅ Analyze contracts via LLM (Phase 2)
4. 🆕 Display results in sortable/filterable Table View
5. 🆕 Allow item-by-item review in Detail View
6. 🆕 Show PDF with navigation to cited pages
7. 🆕 Allow confirm/override with notes
8. 🆕 Persist review status in session

**Next:** Phase 4 - Export (Excel + PDF generation)
