<template>
  <div v-if="error" class="error-container" :class="severity">
    <div class="error-header">
      <span class="error-icon">⚠️</span>
      <span class="error-title">{{ title }}</span>
      <button class="dismiss-btn" @click="$emit('dismiss')" aria-label="Dismiss">×</button>
    </div>
    <p class="error-message">{{ message }}</p>
    <p v-if="details" class="error-details">{{ details }}</p>
    <button v-if="retryable" class="retry-btn" @click="$emit('retry')">
      Try Again
    </button>
  </div>
</template>

<script setup>
import { computed } from 'vue'

const props = defineProps({
  error: { type: [Object, String], default: null }
})

defineEmits(['dismiss', 'retry'])

const title = computed(() => {
  if (!props.error) return ''
  if (typeof props.error === 'string') return 'Error'
  return props.error.title || 'Error'
})

const message = computed(() => {
  if (!props.error) return ''
  if (typeof props.error === 'string') return props.error
  return props.error.message || 'An unexpected error occurred'
})

const details = computed(() => {
  if (!props.error || typeof props.error === 'string') return ''
  return props.error.details || ''
})

const severity = computed(() => {
  if (!props.error || typeof props.error === 'string') return 'error'
  return props.error.severity || 'error'
})

const retryable = computed(() => {
  if (!props.error || typeof props.error === 'string') return false
  return props.error.retryable === true
})
</script>

<style scoped>
.error-container {
  background: #fff8f8;
  border: 1px solid #f5c6cb;
  border-radius: 8px;
  padding: 16px;
  margin: 20px 0;
}

.error-container.warning {
  background: #fff8e6;
  border-color: #ffc107;
}

.error-header {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-bottom: 8px;
}

.error-icon {
  font-size: 18px;
}

.error-title {
  font-weight: 600;
  color: #721c24;
  flex: 1;
}

.error-container.warning .error-title {
  color: #856404;
}

.dismiss-btn {
  background: none;
  border: none;
  font-size: 20px;
  cursor: pointer;
  color: #721c24;
  padding: 0 4px;
  line-height: 1;
}

.dismiss-btn:hover {
  opacity: 0.7;
}

.error-message {
  color: #721c24;
  margin: 0;
  line-height: 1.5;
}

.error-container.warning .error-message {
  color: #856404;
}

.error-details {
  color: #666;
  font-size: 13px;
  margin-top: 8px;
  padding: 8px;
  background: rgba(0,0,0,0.03);
  border-radius: 4px;
  font-family: monospace;
}

.retry-btn {
  margin-top: 12px;
  padding: 8px 16px;
  background: #dc3545;
  color: white;
  border: none;
  border-radius: 4px;
  cursor: pointer;
  font-size: 14px;
}

.retry-btn:hover {
  background: #c82333;
}
</style>
