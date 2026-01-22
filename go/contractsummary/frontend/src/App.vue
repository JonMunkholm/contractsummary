<template>
  <div class="app">
    <header>
      <h1>ContractSummary</h1>
      <p>Revenue Recognition Contract Analysis Tool</p>
    </header>

    <main>
      <section class="upload-section">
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

      <div v-if="error" class="error-message">
        {{ error }}
      </div>

      <AnalysisResults v-if="analysis" :analysis="analysis" />

      <section v-if="analysis" class="action-section">
        <button class="secondary-btn" @click="startOver">
          Start New Analysis
        </button>
      </section>
    </main>
  </div>
</template>

<script setup>
import { ref } from 'vue'
import FileUpload from './components/FileUpload.vue'
import AnalysisProgress from './components/AnalysisProgress.vue'
import AnalysisResults from './components/AnalysisResults.vue'

const documents = ref([])
const analyzing = ref(false)
const progressMessage = ref('')
const analysis = ref(null)
const error = ref(null)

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
      headers: {
        'Content-Type': 'application/json'
      }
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

function startOver() {
  documents.value = []
  analysis.value = null
  error.value = null
  // Note: This doesn't clear server-side state yet
  // Would need a /api/clear endpoint for that
}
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
  max-width: 900px;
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
</style>
