<template>
  <div class="app">
    <header>
      <h1>ContractSummary</h1>
      <p>Revenue Recognition Contract Analysis Tool</p>
    </header>

    <main>
      <section v-if="!analysis" class="upload-section">
        <h2>Upload Contract Documents</h2>
        <FileUpload @uploaded="handleUploaded" />
      </section>

      <section v-if="documents.length > 0 && !analysis" class="action-section">
        <button class="analyze-btn" @click="startAnalysis" :disabled="analyzing">
          {{ analyzing ? 'Analyzing...' : 'Analyze Contracts' }}
        </button>
      </section>

      <AnalysisProgress
        v-if="analyzing"
        :analyzing="analyzing"
        :message="progressMessage"
      />

      <ErrorMessage
        :error="error"
        @dismiss="error = null"
        @retry="retryLastAction"
      />

      <!-- Results: Table or Detail View -->
      <template v-if="analysis">
        <!-- Table View -->
        <template v-if="currentView === 'table'">
          <div class="view-header">
            <h2>Analysis Results</h2>
            <span class="results-count">
              {{ confirmedCount }} of {{ totalItemCount }} items reviewed
            </span>
          </div>

          <TableView
            :analysis="analysis"
            @select-item="selectItem"
            @export="handleExport"
          />

          <section class="action-section">
            <button class="secondary-btn" @click="startOver">
              Start New Analysis
            </button>
          </section>
        </template>

        <!-- Detail View -->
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
      </template>
    </main>
  </div>
</template>

<script setup>
import { ref, computed, onMounted, onUnmounted } from 'vue'
import FileUpload from './components/FileUpload.vue'
import AnalysisProgress from './components/AnalysisProgress.vue'
import TableView from './components/TableView.vue'
import DetailView from './components/DetailView.vue'
import ErrorMessage from './components/ErrorMessage.vue'

const documents = ref([])
const analyzing = ref(false)
const progressMessage = ref('')
const analysis = ref(null)
const error = ref(null)
const lastAction = ref(null)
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
  lastAction.value = 'analyze'

  try {
    const response = await fetch('/api/analyze', {
      method: 'POST',
      headers: {
        'Content-Type': 'application/json'
      }
    })

    const result = await response.json()

    if (result.success) {
      analysis.value = result.analysis
      progressMessage.value = 'Analysis complete!'
      lastAction.value = null
    } else {
      error.value = {
        title: 'Analysis Failed',
        message: result.message,
        retryable: true
      }
    }
  } catch (e) {
    error.value = {
      title: 'Connection Error',
      message: 'Could not connect to analysis service',
      details: e.message,
      retryable: true
    }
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
      // Update local state in analysis
      for (const section of analysis.value.sections) {
        for (const sItem of section.items) {
          if (sItem.id === reviewData.id) {
            sItem.user_status = reviewData.user_status
            sItem.user_override = reviewData.user_override
            sItem.user_notes = reviewData.user_notes
          }
        }
      }
      // Also update selectedItem
      if (selectedItem.value && selectedItem.value.id === reviewData.id) {
        selectedItem.value.user_status = reviewData.user_status
        selectedItem.value.user_override = reviewData.user_override
        selectedItem.value.user_notes = reviewData.user_notes
      }
    } else {
      error.value = {
        title: 'Save Failed',
        message: 'Could not save your review',
        details: result.message
      }
    }
  } catch (e) {
    error.value = {
      title: 'Connection Error',
      message: 'Could not save review to server',
      details: e.message
    }
  }
}

function showCitation(citation) {
  // PDF.js will handle this in Task 5
  console.log('Show citation:', citation)
}

async function handleExport(format) {
  try {
    const endpoint = format === 'excel' ? '/api/export/excel' : '/api/export/pdf'
    const response = await fetch(endpoint)

    if (!response.ok) {
      throw new Error('Export failed')
    }

    const blob = await response.blob()
    const url = window.URL.createObjectURL(blob)
    const a = document.createElement('a')
    a.href = url
    a.download = `contract-analysis.${format === 'excel' ? 'xlsx' : 'pdf'}`
    document.body.appendChild(a)
    a.click()
    window.URL.revokeObjectURL(url)
    document.body.removeChild(a)
  } catch (e) {
    error.value = {
      title: 'Export Failed',
      message: 'Could not generate export file',
      details: e.message
    }
  }
}

function retryLastAction() {
  error.value = null
  if (lastAction.value === 'analyze') {
    startAnalysis()
  }
}

function startOver() {
  documents.value = []
  analysis.value = null
  error.value = null
  currentView.value = 'table'
  selectedItem.value = null
}

// Unsaved changes warning
const hasUnsavedChanges = computed(() => {
  if (!analysis.value) return false
  // Check if any items have pending status with user notes (user started but didn't confirm)
  return allItems.value.some(i =>
    i.user_status === 'pending' && (i.user_notes || i.user_override)
  )
})

function handleBeforeUnload(e) {
  if (hasUnsavedChanges.value) {
    e.preventDefault()
    e.returnValue = ''
  }
}

// Keyboard navigation for detail view
function handleKeydown(e) {
  if (currentView.value !== 'detail') return

  // Ignore if user is typing in a form field
  if (e.target.tagName === 'INPUT' || e.target.tagName === 'TEXTAREA') return

  switch (e.key) {
    case 'ArrowLeft':
      navigateItem(-1)
      break
    case 'ArrowRight':
      navigateItem(1)
      break
    case 'Escape':
      currentView.value = 'table'
      break
  }
}

onMounted(() => {
  window.addEventListener('keydown', handleKeydown)
  window.addEventListener('beforeunload', handleBeforeUnload)
})

onUnmounted(() => {
  window.removeEventListener('keydown', handleKeydown)
  window.removeEventListener('beforeunload', handleBeforeUnload)
})
</script>

<style>
* {
  box-sizing: border-box;
  margin: 0;
  padding: 0;
}

body {
  font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, Oxygen, Ubuntu, sans-serif;
  background-color: #f5f5f5;
  color: #333;
}

.app {
  max-width: 1200px;
  margin: 0 auto;
  padding: 20px;
}

header {
  text-align: center;
  margin-bottom: 40px;
}

header h1 {
  font-size: 32px;
  color: #1a1a1a;
}

header p {
  color: #666;
  margin-top: 5px;
}

main {
  background: white;
  border-radius: 8px;
  padding: 30px;
  box-shadow: 0 2px 4px rgba(0,0,0,0.1);
}

h2 {
  font-size: 20px;
  margin-bottom: 20px;
  color: #333;
}

.action-section {
  margin-top: 30px;
  text-align: center;
}

.analyze-btn {
  background-color: #4a90d9;
  color: white;
  border: none;
  padding: 12px 32px;
  font-size: 16px;
  border-radius: 6px;
  cursor: pointer;
  transition: background-color 0.2s;
}

.analyze-btn:hover:not(:disabled) {
  background-color: #357abd;
}

.analyze-btn:disabled {
  background-color: #ccc;
  cursor: not-allowed;
}

.secondary-btn {
  background-color: #6c757d;
  color: white;
  border: none;
  padding: 10px 24px;
  font-size: 14px;
  border-radius: 6px;
  cursor: pointer;
  transition: background-color 0.2s;
}

.secondary-btn:hover {
  background-color: #5a6268;
}

.error-message {
  color: #d32f2f;
  background-color: #ffebee;
  padding: 15px;
  border-radius: 6px;
  margin-top: 20px;
  text-align: center;
}

.view-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 10px;
}

.view-header h2 {
  margin-bottom: 0;
}

.results-count {
  font-size: 14px;
  color: #666;
}
</style>
