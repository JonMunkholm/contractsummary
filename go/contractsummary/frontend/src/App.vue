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

      <section v-if="documents.length > 0" class="action-section">
        <button class="analyze-btn" @click="startAnalysis" :disabled="analyzing">
          {{ analyzing ? 'Analyzing...' : 'Analyze Contracts' }}
        </button>
      </section>
    </main>
  </div>
</template>

<script setup>
import { ref } from 'vue'
import FileUpload from './components/FileUpload.vue'

const documents = ref([])
const analyzing = ref(false)

function handleUploaded(docs) {
  documents.value = docs
}

function startAnalysis() {
  analyzing.value = true
  // TODO: Call analysis API
  console.log('Starting analysis for', documents.value.length, 'documents')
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
</style>
