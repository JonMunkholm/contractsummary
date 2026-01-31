<template>
  <div class="analysis-progress">
    <div class="progress-header">
      <h3>{{ analyzing ? 'Analyzing Contract...' : 'Analysis Complete' }}</h3>
      <p class="current-item">{{ message }}</p>
    </div>
    <div v-if="analyzing" class="progress-bar-container">
      <div class="progress-bar indeterminate"></div>
    </div>
  </div>
</template>

<script setup>
defineProps({
  analyzing: { type: Boolean, default: false },
  message: { type: String, default: '' }
})
</script>

<style scoped>
.analysis-progress {
  padding: 20px;
  background: #f8f9fa;
  border-radius: 8px;
  margin-top: 20px;
}

.progress-header h3 {
  margin: 0 0 10px 0;
  color: #333;
}

.current-item {
  color: #666;
  font-size: 14px;
  margin-bottom: 15px;
}

.progress-bar-container {
  width: 100%;
  height: 8px;
  background: #e0e0e0;
  border-radius: 4px;
  overflow: hidden;
}

.progress-bar {
  height: 100%;
  background: #4a90d9;
  transition: width 0.3s ease;
}

.progress-bar.indeterminate {
  width: 30%;
  animation: indeterminate 1.5s infinite ease-in-out;
}

@keyframes indeterminate {
  0% { transform: translateX(-100%); }
  100% { transform: translateX(400%); }
}
</style>
