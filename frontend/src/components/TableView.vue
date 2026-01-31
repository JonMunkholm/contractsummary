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
      <div class="export-group">
        <span class="export-label">Export:</span>
        <button class="export-btn" @click="exportAll('excel')" title="Export all items to Excel">
          <span class="export-icon">📊</span> Excel
        </button>
        <button class="export-btn" @click="exportAll('pdf')" title="Export all items as HTML report">
          <span class="export-icon">📄</span> Report
        </button>
      </div>
    </div>

    <table class="results-table">
      <thead>
        <tr>
          <th @click="sortBy('sectionTitle')" :class="{ sorted: sortColumn === 'sectionTitle' }">
            Section <span class="sort-indicator">{{ getSortIndicator('sectionTitle') }}</span>
          </th>
          <th @click="sortBy('prompt')" :class="{ sorted: sortColumn === 'prompt' }">
            Question <span class="sort-indicator">{{ getSortIndicator('prompt') }}</span>
          </th>
          <th @click="sortBy('llm_answer')" :class="{ sorted: sortColumn === 'llm_answer' }">
            Answer <span class="sort-indicator">{{ getSortIndicator('llm_answer') }}</span>
          </th>
          <th @click="sortBy('llm_confidence')" :class="{ sorted: sortColumn === 'llm_confidence' }">
            Confidence <span class="sort-indicator">{{ getSortIndicator('llm_confidence') }}</span>
          </th>
          <th @click="sortBy('user_status')" :class="{ sorted: sortColumn === 'user_status' }">
            Status <span class="sort-indicator">{{ getSortIndicator('user_status') }}</span>
          </th>
          <th>Actions</th>
        </tr>
      </thead>
      <tbody>
        <tr v-for="item in filteredItems" :key="item.id"
            :class="['item-row', item.llm_confidence]"
            @click="$emit('select-item', item)">
          <td>{{ item.sectionTitle }}</td>
          <td class="prompt-cell">{{ item.prompt }}</td>
          <td class="answer-cell">
            <span v-if="item.llm_error" class="error-indicator" :title="item.llm_error">⚠ Error</span>
            <span v-else>{{ truncate(item.llm_answer, 50) }}</span>
          </td>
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

const emit = defineEmits(['select-item', 'export'])

const filterStatus = ref('')
const filterConfidence = ref('')
const filterSection = ref('')
const sortColumn = ref('sectionTitle')
const sortAsc = ref(true)

const sections = computed(() => props.analysis?.sections || [])

const allItems = computed(() => {
  const items = []
  for (const section of sections.value || []) {
    if (!section?.items) continue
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
    const cmp = String(aVal).localeCompare(String(bVal))
    return sortAsc.value ? cmp : -cmp
  })

  return items
})

const pendingCount = computed(() =>
  allItems.value.filter(i => i.user_status === 'pending').length
)
const confirmedCount = computed(() =>
  allItems.value.filter(i => i.user_status === 'confirmed' || i.user_status === 'overridden').length
)

function sortBy(column) {
  if (sortColumn.value === column) {
    sortAsc.value = !sortAsc.value
  } else {
    sortColumn.value = column
    sortAsc.value = true
  }
}

function getSortIndicator(column) {
  if (sortColumn.value !== column) return '↕'
  return sortAsc.value ? '↑' : '↓'
}

function truncate(text, length) {
  if (!text || text.length <= length) return text
  return text.substring(0, length) + '...'
}

function exportWithFilters(format) {
  // Build query params from current filter state
  const params = new URLSearchParams()
  if (filterStatus.value) params.set('status', filterStatus.value)
  if (filterConfidence.value) params.set('confidence', filterConfidence.value)
  if (filterSection.value) params.set('section', filterSection.value)

  const queryString = params.toString()
  emit('export', format, queryString)
}

function exportAll(format) {
  // Export without any filters
  emit('export', format, '')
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
  flex-wrap: wrap;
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
  white-space: nowrap;
}

.results-table th:hover {
  background: #e8e8e8;
}

.results-table th.sorted {
  background: #e8e8e8;
}

.sort-indicator {
  color: #999;
  font-size: 12px;
  margin-left: 4px;
}

.results-table th.sorted .sort-indicator {
  color: #4a90d9;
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

.error-indicator {
  color: #c53030;
  font-weight: 600;
  cursor: help;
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

.export-group {
  display: flex;
  gap: 8px;
  margin-left: auto;
  align-items: center;
}

.export-label {
  font-size: 13px;
  color: #666;
  font-weight: 500;
}

.export-btn {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  padding: 6px 12px;
  background: #fff;
  color: #333;
  border: 1px solid #ccc;
  border-radius: 4px;
  cursor: pointer;
  font-size: 13px;
  transition: all 0.15s ease;
}

.export-btn:hover {
  background: #f5f5f5;
  border-color: #999;
}

.export-btn:active {
  background: #eee;
}

.export-icon {
  font-size: 14px;
}
</style>
