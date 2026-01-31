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

        <div v-if="item.guidance" class="guidance-box">
          <strong>Guidance:</strong> {{ item.guidance }}
        </div>

        <div class="answer-section">
          <h4>AI Analysis</h4>
          <div v-if="item.llm_error" class="llm-error">
            <span class="error-icon">⚠</span>
            <span class="error-message">{{ item.llm_error }}</span>
          </div>
          <div v-else class="llm-answer">{{ item.llm_answer }}</div>
          <div class="confidence-row">
            <span :class="['confidence-badge', item.llm_confidence, { error: item.llm_error }]">
              {{ item.llm_error ? 'error' : item.llm_confidence }} confidence
            </span>
          </div>
        </div>

        <div v-if="item.citation" class="citation-section">
          <h4>Source Citation</h4>
          <button :class="['citation-box', { unverified: !item.citation.verified }]" @click="handleShowCitation">
            <div class="citation-header">
              <span class="citation-doc" v-if="item.citation.document_id">{{ getDocumentName(item.citation.document_id) }}</span>
              <span class="citation-page">Page {{ item.citation.page_number }}</span>
              <span v-if="item.citation.verified" class="verified-badge">Verified</span>
              <span v-else class="unverified-badge">Unverified</span>
            </div>
            <div class="citation-excerpt">"{{ item.citation.excerpt }}"</div>
            <span class="view-source-hint">Click to view in document →</span>
          </button>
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

          <button class="save-btn" @click="saveReview" :disabled="!hasChanges || saving">
            <span v-if="saving" class="save-indicator">Saving...</span>
            <span v-else-if="saveSuccess" class="save-indicator success">Saved</span>
            <span v-else>Save Review</span>
          </button>

          <div v-if="saveError" class="save-error">
            <span class="error-icon">!</span>
            <span>{{ saveError }}</span>
            <button class="retry-btn" @click="saveReview">Retry</button>
          </div>
        </div>
      </div>

      <!-- Right: PDF Viewer Placeholder -->
      <div class="pdf-panel">
        <div class="pdf-header">
          <div class="doc-selector" v-if="documents.length > 1">
            <select v-model="currentDocIndex" @change="switchDocument">
              <option v-for="(doc, idx) in documents" :key="doc.id" :value="idx">
                {{ doc.filename }}
              </option>
            </select>
          </div>
          <span v-else>{{ currentDocument?.filename || 'Document' }}</span>
          <div class="pdf-controls">
            <div class="zoom-controls">
              <button @click="handleZoomOut" title="Zoom Out">−</button>
              <span class="zoom-level">{{ Math.round(scale * 100) }}%</span>
              <button @click="handleZoomIn" title="Zoom In">+</button>
            </div>
            <div class="page-nav">
              <button @click="pdfPrevPage" :disabled="currentPage <= 1">←</button>
              <span>Page {{ currentPage }} of {{ totalPages }}</span>
              <button @click="pdfNextPage" :disabled="currentPage >= totalPages">→</button>
            </div>
          </div>
        </div>
        <div class="pdf-canvas-container">
          <canvas ref="pdfCanvas" v-show="pdfLoaded && !pdfLoading"></canvas>
          <div v-if="pdfLoading" class="pdf-placeholder">
            <p>Loading PDF...</p>
          </div>
          <div v-else-if="pdfError || pdfLoadError" class="pdf-placeholder pdf-error">
            <p>Failed to load PDF</p>
            <p class="pdf-note">{{ pdfError || pdfLoadError }}</p>
          </div>
          <div v-else-if="!pdfLoaded && documents.length === 0" class="pdf-placeholder">
            <p>No document uploaded</p>
          </div>
          <div v-else-if="!pdfLoaded && documents.length > 0" class="pdf-placeholder">
            <p>Loading document...</p>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, watch, onMounted } from 'vue'
import { usePdfViewer } from '../composables/usePdfViewer.js'

const props = defineProps({
  item: { type: Object, required: true },
  currentIndex: { type: Number, default: 0 },
  totalItems: { type: Number, default: 0 },
  documents: { type: Array, default: () => [] },
  onSave: { type: Function, default: null } // Promise-returning save handler
})

const emit = defineEmits(['back', 'prev', 'next', 'show-citation', 'save'])

const localStatus = ref(props.item.user_status || 'pending')
const localOverride = ref(props.item.user_override || '')
const localNotes = ref(props.item.user_notes || '')
const saving = ref(false)
const saveSuccess = ref(false)
const saveError = ref(null)

const pdfCanvas = ref(null)
const pdfLoaded = ref(false)
const pdfError = ref(null)

// Initialize PDF viewer
const {
  loadPdf,
  currentPage,
  totalPages,
  loading: pdfLoading,
  error: pdfLoadError,
  scale,
  goToPage,
  nextPage: pdfNextPage,
  prevPage: pdfPrevPage,
  zoomIn,
  zoomOut
} = usePdfViewer(pdfCanvas)

const currentDocIndex = ref(0)

const hasPrev = computed(() => props.currentIndex > 0)
const hasNext = computed(() => props.currentIndex < props.totalItems - 1)

const currentDocument = computed(() => props.documents[currentDocIndex.value])

const hasChanges = computed(() => {
  return localStatus.value !== (props.item.user_status || 'pending') ||
         localOverride.value !== (props.item.user_override || '') ||
         localNotes.value !== (props.item.user_notes || '')
})

// Track which document is currently loaded
const loadedDocId = ref(null)

// Shared function to load PDF for current item's citation
async function loadCitationPdf() {
  const item = props.item
  const citation = item.citation

  if (!citation?.document_id || props.documents.length === 0) {
    return
  }

  const targetDocId = citation.document_id
  const docIdx = props.documents.findIndex(d => d.id === targetDocId)

  if (docIdx < 0) {
    return
  }

  // Load document if different from currently loaded
  if (loadedDocId.value !== targetDocId) {
    currentDocIndex.value = docIdx
    const doc = props.documents[docIdx]
    if (doc?.id) {
      pdfError.value = null
      try {
        await loadPdf(`/api/pdf/${doc.id}`)
        loadedDocId.value = doc.id
        pdfLoaded.value = true
      } catch (e) {
        pdfError.value = e.message
        pdfLoaded.value = false
        return
      }
    }
  }

  // Always navigate to citation page (even if same document)
  if (citation.page_number && pdfLoaded.value) {
    goToPage(citation.page_number)
  }
}

// Watch item.id for navigation between items (no immediate - onMounted handles initial)
watch(() => props.item.id, async () => {
  // Update local review state
  localStatus.value = props.item.user_status || 'pending'
  localOverride.value = props.item.user_override || ''
  localNotes.value = props.item.user_notes || ''

  // Load PDF for new item
  await loadCitationPdf()
})

// Track if initial load has happened (to avoid double-loading)
const initialLoadDone = ref(false)

// Load PDF when documents change (but not on initial mount - onMounted handles that)
watch(() => props.documents, async (docs, oldDocs) => {
  // Skip if this is the initial value (onMounted will handle it)
  if (!initialLoadDone.value) return

  if (docs && docs.length > 0) {
    // If citation references a specific document, switch to it
    const citation = props.item.citation
    if (citation?.document_id) {
      const docIdx = docs.findIndex(d => d.id === citation.document_id)
      if (docIdx >= 0) {
        currentDocIndex.value = docIdx
      }
    } else {
      currentDocIndex.value = 0
    }

    const doc = docs[currentDocIndex.value]
    if (doc?.id && loadedDocId.value !== doc.id) {
      pdfError.value = null
      try {
        await loadPdf(`/api/pdf/${doc.id}`)
        loadedDocId.value = doc.id
        pdfLoaded.value = true

        // Jump to citation page after loading
        if (citation?.page_number) {
          goToPage(citation.page_number)
        }
      } catch (e) {
        pdfError.value = e.message
        pdfLoaded.value = false
      }
    }
  }
})

// Load initial PDF on mount (canvas is ready at this point)
onMounted(async () => {
  await loadCitationPdf()
  initialLoadDone.value = true
})

async function saveReview() {
  saving.value = true
  saveSuccess.value = false
  saveError.value = null

  const reviewData = {
    id: props.item.id,
    sectionId: props.item.sectionId,
    user_status: localStatus.value,
    user_override: localOverride.value,
    user_notes: localNotes.value
  }

  try {
    // Use Promise-returning callback if provided, otherwise fall back to emit
    if (props.onSave) {
      await props.onSave(reviewData)
    } else {
      // Legacy emit pattern (fire-and-forget)
      emit('save', reviewData)
    }

    saveSuccess.value = true
    setTimeout(() => {
      saveSuccess.value = false
    }, 2000)
  } catch (e) {
    saveError.value = e.message || 'Failed to save review'
  } finally {
    saving.value = false
  }
}

function handleShowCitation() {
  const citation = props.item.citation
  if (!citation) return

  // Switch to the cited document if different
  if (citation.document_id) {
    const docIdx = props.documents.findIndex(d => d.id === citation.document_id)
    if (docIdx >= 0 && docIdx !== currentDocIndex.value) {
      currentDocIndex.value = docIdx
      switchDocument()
    }
  }

  // Navigate to the page
  if (citation.page_number) {
    goToPage(citation.page_number)
  }
  emit('show-citation', citation)
}

async function switchDocument() {
  const doc = props.documents[currentDocIndex.value]
  if (doc?.id) {
    pdfError.value = null
    try {
      await loadPdf(`/api/pdf/${doc.id}`)
      loadedDocId.value = doc.id
      pdfLoaded.value = true
    } catch (e) {
      pdfError.value = e.message
      pdfLoaded.value = false
    }
  }
}

function getDocumentName(docId) {
  const doc = props.documents.find(d => d.id === docId)
  return doc?.filename || 'Unknown Document'
}

function handleZoomIn() {
  zoomIn()
}

function handleZoomOut() {
  zoomOut()
}
</script>

<style scoped>
.detail-view {
  display: flex;
  flex-direction: column;
  min-height: 600px;
}

.detail-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 15px;
  background: #f8f9fa;
  border-radius: 8px 8px 0 0;
  margin-bottom: 20px;
}

.back-btn {
  padding: 8px 16px;
  background: #6c757d;
  color: white;
  border: none;
  border-radius: 4px;
  cursor: pointer;
}

.back-btn:hover {
  background: #5a6268;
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
}

.item-panel {
  padding: 0 10px;
  overflow-y: auto;
  max-height: calc(100vh - 300px);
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
  line-height: 1.4;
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
  line-height: 1.5;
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
.confidence-badge.error { background: #f8d7da; color: #721c24; }

.llm-error {
  padding: 12px;
  background: #fff5f5;
  border: 1px solid #fed7d7;
  border-left: 4px solid #f56565;
  border-radius: 4px;
  margin-bottom: 10px;
  display: flex;
  align-items: flex-start;
  gap: 10px;
}

.error-icon {
  color: #c53030;
  font-size: 18px;
}

.error-message {
  color: #c53030;
  font-size: 14px;
  line-height: 1.5;
}

.citation-box {
  display: block;
  width: 100%;
  padding: 12px;
  background: #fff;
  border: 1px solid #4a90d9;
  border-left: 4px solid #4a90d9;
  border-radius: 4px;
  cursor: pointer;
  text-align: left;
  font-family: inherit;
  font-size: inherit;
  transition: background 0.15s ease;
}

.citation-box:hover {
  background: #f5f8ff;
}

.citation-box:focus-visible {
  outline: 2px solid #4a90d9;
  outline-offset: 2px;
}

.citation-header {
  display: flex;
  align-items: center;
  gap: 10px;
  margin-bottom: 8px;
}

.citation-doc {
  font-size: 12px;
  color: #666;
  background: #f0f0f0;
  padding: 2px 6px;
  border-radius: 3px;
}

.citation-page {
  font-weight: 600;
  color: #4a90d9;
}

.verified-badge {
  padding: 2px 8px;
  background: #d4edda;
  color: #155724;
  border-radius: 10px;
  font-size: 11px;
  font-weight: 600;
}

.unverified-badge {
  padding: 2px 8px;
  background: #fff3cd;
  color: #856404;
  border-radius: 10px;
  font-size: 11px;
  font-weight: 600;
}

.citation-box.unverified {
  border-color: #ffc107;
  border-left-color: #ffc107;
}

.citation-excerpt {
  font-style: italic;
  color: #555;
  margin-bottom: 10px;
  line-height: 1.4;
}

.view-source-hint {
  display: inline-block;
  margin-top: 8px;
  font-size: 12px;
  color: #4a90d9;
  font-weight: 500;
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

.status-btn:hover {
  border-color: #4a90d9;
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

.save-btn:hover:not(:disabled) {
  background: #218838;
}

.save-btn:disabled {
  background: #ccc;
  cursor: not-allowed;
}

.save-indicator {
  display: inline-flex;
  align-items: center;
  gap: 4px;
}

.save-indicator.success {
  color: white;
}

.save-error {
  margin-top: 12px;
  padding: 10px 12px;
  background: #fff5f5;
  border: 1px solid #fed7d7;
  border-radius: 4px;
  display: flex;
  align-items: center;
  gap: 8px;
  font-size: 14px;
  color: #c53030;
}

.save-error .error-icon {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 18px;
  height: 18px;
  background: #c53030;
  color: white;
  border-radius: 50%;
  font-size: 12px;
  font-weight: bold;
}

.retry-btn {
  margin-left: auto;
  padding: 4px 10px;
  background: #c53030;
  color: white;
  border: none;
  border-radius: 4px;
  cursor: pointer;
  font-size: 12px;
}

.retry-btn:hover {
  background: #9b2c2c;
}

.pdf-panel {
  display: flex;
  flex-direction: column;
  background: #f0f0f0;
  border-radius: 4px;
  overflow: hidden;
  max-height: calc(100vh - 300px);
}

.pdf-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 10px 15px;
  background: #333;
  color: white;
  font-size: 14px;
  flex-wrap: wrap;
  gap: 10px;
}

.doc-selector select {
  padding: 4px 8px;
  background: #555;
  color: white;
  border: 1px solid #666;
  border-radius: 4px;
  font-size: 13px;
  cursor: pointer;
}

.pdf-controls {
  display: flex;
  align-items: center;
  gap: 15px;
}

.zoom-controls {
  display: flex;
  align-items: center;
  gap: 5px;
}

.zoom-controls button {
  padding: 4px 10px;
  background: #555;
  color: white;
  border: none;
  border-radius: 4px;
  cursor: pointer;
  font-size: 16px;
  line-height: 1;
}

.zoom-controls button:hover {
  background: #666;
}

.zoom-level {
  min-width: 45px;
  text-align: center;
  font-size: 12px;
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

.page-nav button:hover:not(:disabled) {
  background: #666;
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
  align-items: center;
  padding: 20px;
  background: #525659;
  min-height: 400px;
}

.pdf-canvas-container canvas {
  max-width: 100%;
  box-shadow: 0 2px 10px rgba(0,0,0,0.3);
}

.pdf-placeholder {
  text-align: center;
  color: #aaa;
}

.pdf-placeholder p {
  margin: 10px 0;
}

.pdf-note {
  font-size: 12px;
  color: #888;
}

.pdf-error {
  color: #dc3545;
}

.pdf-error .pdf-note {
  color: #dc3545;
  opacity: 0.8;
}
</style>
