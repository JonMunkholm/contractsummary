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
          <div class="llm-answer">{{ item.llm_answer }}</div>
          <div class="confidence-row">
            <span :class="['confidence-badge', item.llm_confidence]">
              {{ item.llm_confidence }} confidence
            </span>
          </div>
        </div>

        <div v-if="item.citation" class="citation-section">
          <h4>Source Citation</h4>
          <div class="citation-box" @click="handleShowCitation">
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

          <button class="save-btn" @click="saveReview" :disabled="!hasChanges || saving">
            <span v-if="saving" class="save-indicator">Saving...</span>
            <span v-else-if="saveSuccess" class="save-indicator success">✓ Saved</span>
            <span v-else>Save Review</span>
          </button>
        </div>
      </div>

      <!-- Right: PDF Viewer Placeholder -->
      <div class="pdf-panel">
        <div class="pdf-header">
          <span>{{ currentDocument?.filename || 'Document' }}</span>
          <div class="page-nav">
            <button @click="pdfPrevPage" :disabled="currentPage <= 1">←</button>
            <span>Page {{ currentPage }} of {{ totalPages }}</span>
            <button @click="pdfNextPage" :disabled="currentPage >= totalPages">→</button>
          </div>
        </div>
        <div class="pdf-canvas-container">
          <canvas ref="pdfCanvas" v-show="pdfLoaded && !pdfLoading"></canvas>
          <div v-if="pdfLoading" class="pdf-placeholder">
            <p>Loading PDF...</p>
          </div>
          <div v-else-if="pdfError" class="pdf-placeholder pdf-error">
            <p>Failed to load PDF</p>
            <p class="pdf-note">{{ pdfError }}</p>
          </div>
          <div v-else-if="!pdfLoaded && documents.length === 0" class="pdf-placeholder">
            <p>No document uploaded</p>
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
  documents: { type: Array, default: () => [] }
})

const emit = defineEmits(['back', 'prev', 'next', 'show-citation', 'save'])

const localStatus = ref(props.item.user_status || 'pending')
const localOverride = ref(props.item.user_override || '')
const localNotes = ref(props.item.user_notes || '')
const saving = ref(false)
const saveSuccess = ref(false)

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
  goToPage,
  nextPage: pdfNextPage,
  prevPage: pdfPrevPage
} = usePdfViewer(pdfCanvas)

const hasPrev = computed(() => props.currentIndex > 0)
const hasNext = computed(() => props.currentIndex < props.totalItems - 1)

const currentDocument = computed(() => props.documents[0])

const hasChanges = computed(() => {
  return localStatus.value !== (props.item.user_status || 'pending') ||
         localOverride.value !== (props.item.user_override || '') ||
         localNotes.value !== (props.item.user_notes || '')
})

// Reset local state when item changes
watch(() => props.item, (newItem) => {
  localStatus.value = newItem.user_status || 'pending'
  localOverride.value = newItem.user_override || ''
  localNotes.value = newItem.user_notes || ''

  // Jump to citation page if available
  if (newItem.citation?.page_number && pdfLoaded.value) {
    goToPage(newItem.citation.page_number)
  }
}, { immediate: true })

// Load PDF when document changes
watch(() => props.documents, async (docs) => {
  if (docs && docs.length > 0 && docs[0].id) {
    pdfError.value = null
    try {
      await loadPdf(`/api/pdf/${docs[0].id}`)
      pdfLoaded.value = true

      // Jump to citation page after loading
      if (props.item.citation?.page_number) {
        goToPage(props.item.citation.page_number)
      }
    } catch (e) {
      pdfError.value = e.message
      pdfLoaded.value = false
    }
  }
}, { immediate: true })

// Also load on mount if documents already exist
onMounted(async () => {
  if (props.documents.length > 0 && props.documents[0].id) {
    try {
      await loadPdf(`/api/pdf/${props.documents[0].id}`)
      pdfLoaded.value = true

      if (props.item.citation?.page_number) {
        goToPage(props.item.citation.page_number)
      }
    } catch (e) {
      pdfError.value = e.message
    }
  }
})

async function saveReview() {
  saving.value = true
  saveSuccess.value = false

  emit('save', {
    id: props.item.id,
    sectionId: props.item.sectionId,
    user_status: localStatus.value,
    user_override: localOverride.value,
    user_notes: localNotes.value
  })

  // Simulate save completion (parent handles actual save)
  // Show success briefly then reset
  await new Promise(resolve => setTimeout(resolve, 500))
  saving.value = false
  saveSuccess.value = true

  setTimeout(() => {
    saveSuccess.value = false
  }, 2000)
}

function handleShowCitation() {
  if (props.item.citation?.page_number) {
    goToPage(props.item.citation.page_number)
  }
  emit('show-citation', props.item.citation)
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
  line-height: 1.4;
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
