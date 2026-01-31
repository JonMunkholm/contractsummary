<template>
  <div
    class="upload-zone"
    :class="{ 'drag-over': isDragging }"
    @dragover.prevent="isDragging = true"
    @dragleave.prevent="isDragging = false"
    @drop.prevent="handleDrop"
    @click="openFileDialog"
  >
    <input
      type="file"
      ref="fileInput"
      multiple
      accept=".pdf"
      @change="handleFileSelect"
      style="display: none"
    />

    <div v-if="!uploading">
      <p class="upload-icon">📄</p>
      <p class="upload-text">Drop PDF files here</p>
      <p class="upload-subtext">or click to browse • MSA, SOW, amendments</p>
    </div>

    <div v-else>
      <p class="upload-text">Uploading...</p>
      <progress :value="progress" max="100"></progress>
    </div>
  </div>

  <div v-if="error" class="error-message">
    {{ error }}
  </div>

  <div v-if="documents.length > 0" class="document-list">
    <h3>Uploaded Documents</h3>
    <ul>
      <li v-for="doc in documents" :key="doc.id">
        {{ doc.filename }} ({{ doc.page_count }} pages)
      </li>
    </ul>
  </div>
</template>

<script setup>
import { ref } from 'vue'

const emit = defineEmits(['uploaded'])

const fileInput = ref(null)
const isDragging = ref(false)
const uploading = ref(false)
const progress = ref(0)
const error = ref(null)
const documents = ref([])

function openFileDialog() {
  fileInput.value.click()
}

function handleFileSelect(event) {
  const files = event.target.files
  if (files.length > 0) {
    uploadFiles(files)
  }
}

function handleDrop(event) {
  isDragging.value = false
  const files = event.dataTransfer.files
  if (files.length > 0) {
    uploadFiles(files)
  }
}

async function uploadFiles(files) {
  uploading.value = true
  progress.value = 0
  error.value = null

  const formData = new FormData()
  for (const file of files) {
    if (file.type === 'application/pdf' || file.name.endsWith('.pdf')) {
      formData.append('files', file)
    }
  }

  try {
    const response = await fetch('/api/upload', {
      method: 'POST',
      body: formData
    })

    const result = await response.json()

    if (result.success) {
      documents.value = [...documents.value, ...result.documents]
      emit('uploaded', documents.value)
    } else {
      error.value = result.message + (result.errors?.length ? ': ' + result.errors.join(', ') : '')
    }
  } catch (e) {
    error.value = 'Upload failed: ' + e.message
  } finally {
    uploading.value = false
    progress.value = 100
  }
}
</script>

<style scoped>
.upload-zone {
  border: 2px dashed #ccc;
  border-radius: 8px;
  padding: 40px;
  text-align: center;
  cursor: pointer;
  transition: all 0.2s;
}

.upload-zone:hover,
.upload-zone.drag-over {
  border-color: #4a90d9;
  background-color: #f0f7ff;
}

.upload-icon {
  font-size: 48px;
  margin-bottom: 10px;
}

.upload-text {
  font-size: 18px;
  color: #333;
  margin: 0;
}

.upload-subtext {
  font-size: 14px;
  color: #666;
  margin-top: 5px;
}

.error-message {
  color: #d32f2f;
  background-color: #ffebee;
  padding: 10px;
  border-radius: 4px;
  margin-top: 10px;
}

.document-list {
  margin-top: 20px;
  text-align: left;
}

.document-list h3 {
  margin-bottom: 10px;
}

.document-list ul {
  list-style: none;
  padding: 0;
}

.document-list li {
  padding: 8px;
  background: #f5f5f5;
  margin-bottom: 4px;
  border-radius: 4px;
}

progress {
  width: 100%;
  height: 20px;
}
</style>
