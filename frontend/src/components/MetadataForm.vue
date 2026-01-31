<template>
  <div class="metadata-form">
    <div class="metadata-header" @click="expanded = !expanded">
      <h3>
        <span class="toggle-icon">{{ expanded ? '▼' : '▶' }}</span>
        Contract Information
      </h3>
      <span class="edit-hint" v-if="!expanded">Click to edit</span>
    </div>

    <div v-if="expanded" class="metadata-content">
      <div class="form-grid">
        <!-- Contract Identification -->
        <div class="form-section">
          <h4>Contract Details</h4>
          <div class="form-row">
            <label>
              <span>Client Name</span>
              <input v-model="form.client_name" type="text" placeholder="Enter client name" />
            </label>
            <label>
              <span>Contract Type</span>
              <select v-model="form.contract_type">
                <option value="">Select type...</option>
                <option value="SaaS Agreement">SaaS Agreement</option>
                <option value="MSA">Master Service Agreement</option>
                <option value="SOW">Statement of Work</option>
                <option value="License Agreement">License Agreement</option>
                <option value="Subscription">Subscription Agreement</option>
                <option value="Other">Other</option>
              </select>
            </label>
          </div>
          <div class="form-row">
            <label class="full-width">
              <span>Contract Title</span>
              <input v-model="form.contract_title" type="text" placeholder="Enter contract title" />
            </label>
          </div>
        </div>

        <!-- Key Dates -->
        <div class="form-section">
          <h4>Key Dates</h4>
          <div class="form-row">
            <label>
              <span>Effective Date</span>
              <input v-model="form.effective_date" type="date" />
            </label>
            <label>
              <span>Term Start</span>
              <input v-model="form.term_start" type="date" />
            </label>
            <label>
              <span>Term End</span>
              <input v-model="form.term_end" type="date" />
            </label>
          </div>
        </div>

        <!-- Financial -->
        <div class="form-section">
          <h4>Financial</h4>
          <div class="form-row">
            <label>
              <span>Total Contract Value</span>
              <input v-model="form.total_value" type="text" placeholder="e.g., $1,500,000" />
            </label>
            <label>
              <span>Currency</span>
              <select v-model="form.currency">
                <option value="">Select...</option>
                <option value="USD">USD</option>
                <option value="EUR">EUR</option>
                <option value="GBP">GBP</option>
                <option value="CAD">CAD</option>
                <option value="AUD">AUD</option>
                <option value="Other">Other</option>
              </select>
            </label>
          </div>
        </div>

        <!-- Workflow -->
        <div class="form-section">
          <h4>Workflow</h4>
          <div class="form-row">
            <label>
              <span>Prepared By</span>
              <input v-model="form.prepared_by" type="text" placeholder="Your name" />
            </label>
            <label>
              <span>Prepared Date</span>
              <input v-model="form.prepared_date" type="date" />
            </label>
          </div>
          <div class="form-row">
            <label>
              <span>Reviewed By</span>
              <input v-model="form.reviewed_by" type="text" placeholder="Reviewer name" />
            </label>
            <label>
              <span>Review Date</span>
              <input v-model="form.reviewed_date" type="date" />
            </label>
          </div>
        </div>

        <!-- Notes -->
        <div class="form-section">
          <h4>Notes</h4>
          <div class="form-row">
            <label class="full-width">
              <span>Additional Notes</span>
              <textarea v-model="form.notes" rows="2" placeholder="Any additional notes..."></textarea>
            </label>
          </div>
        </div>
      </div>

      <div class="form-actions">
        <button class="save-btn" @click="saveMetadata" :disabled="saving">
          {{ saving ? 'Saving...' : 'Save Metadata' }}
        </button>
        <span v-if="saveMessage" :class="['save-message', saveStatus]">{{ saveMessage }}</span>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, reactive, watch, onMounted } from 'vue'

const props = defineProps({
  metadata: {
    type: Object,
    default: () => ({})
  }
})

const emit = defineEmits(['update'])

const expanded = ref(false)
const saving = ref(false)
const saveMessage = ref('')
const saveStatus = ref('')

const form = reactive({
  client_name: '',
  contract_title: '',
  contract_type: '',
  effective_date: '',
  term_start: '',
  term_end: '',
  total_value: '',
  currency: '',
  prepared_by: '',
  prepared_date: '',
  reviewed_by: '',
  reviewed_date: '',
  notes: ''
})

// Initialize form from props
function initForm() {
  if (props.metadata) {
    Object.keys(form).forEach(key => {
      if (props.metadata[key]) {
        form[key] = props.metadata[key]
      }
    })
  }
}

onMounted(initForm)

watch(() => props.metadata, initForm, { deep: true })

async function saveMetadata() {
  saving.value = true
  saveMessage.value = ''

  try {
    const response = await fetch('/api/metadata/update', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(form)
    })

    const result = await response.json()

    if (result.success) {
      saveMessage.value = 'Saved!'
      saveStatus.value = 'success'
      emit('update', { ...form })
    } else {
      saveMessage.value = result.message || 'Save failed'
      saveStatus.value = 'error'
    }
  } catch (e) {
    saveMessage.value = 'Connection error'
    saveStatus.value = 'error'
  } finally {
    saving.value = false
    setTimeout(() => {
      saveMessage.value = ''
    }, 3000)
  }
}
</script>

<style scoped>
.metadata-form {
  background: #fafafa;
  border: 1px solid #e0e0e0;
  border-radius: 6px;
  margin-bottom: 20px;
}

.metadata-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 12px 16px;
  cursor: pointer;
  user-select: none;
}

.metadata-header:hover {
  background: #f0f0f0;
}

.metadata-header h3 {
  font-size: 14px;
  font-weight: 600;
  color: #333;
  margin: 0;
}

.toggle-icon {
  font-size: 10px;
  margin-right: 8px;
  color: #666;
}

.edit-hint {
  font-size: 12px;
  color: #888;
}

.metadata-content {
  padding: 16px;
  border-top: 1px solid #e0e0e0;
}

.form-grid {
  display: grid;
  gap: 20px;
}

.form-section h4 {
  font-size: 13px;
  font-weight: 600;
  color: #555;
  margin-bottom: 10px;
  padding-bottom: 5px;
  border-bottom: 1px solid #eee;
}

.form-row {
  display: flex;
  gap: 16px;
  flex-wrap: wrap;
}

.form-row label {
  flex: 1;
  min-width: 180px;
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.form-row label.full-width {
  flex: 100%;
}

.form-row label span {
  font-size: 12px;
  font-weight: 500;
  color: #555;
}

.form-row input,
.form-row select,
.form-row textarea {
  padding: 8px 10px;
  border: 1px solid #ccc;
  border-radius: 4px;
  font-size: 14px;
  font-family: inherit;
}

.form-row input:focus,
.form-row select:focus,
.form-row textarea:focus {
  outline: none;
  border-color: #4a90d9;
  box-shadow: 0 0 0 2px rgba(74, 144, 217, 0.1);
}

.form-row textarea {
  resize: vertical;
}

.form-actions {
  margin-top: 16px;
  padding-top: 16px;
  border-top: 1px solid #e0e0e0;
  display: flex;
  align-items: center;
  gap: 12px;
}

.save-btn {
  background-color: #4a90d9;
  color: white;
  border: none;
  padding: 8px 20px;
  font-size: 14px;
  border-radius: 4px;
  cursor: pointer;
  transition: background-color 0.2s;
}

.save-btn:hover:not(:disabled) {
  background-color: #357abd;
}

.save-btn:disabled {
  background-color: #ccc;
  cursor: not-allowed;
}

.save-message {
  font-size: 13px;
}

.save-message.success {
  color: #2e7d32;
}

.save-message.error {
  color: #c62828;
}
</style>
