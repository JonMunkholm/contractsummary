<template>
  <div class="analysis-results">
    <div class="results-header">
      <h2>Analysis Results</h2>
      <p class="template-name">Template: {{ analysis.template_used }}</p>
    </div>

    <div v-for="section in analysis.sections" :key="section.id" class="section">
      <h3 class="section-title">{{ section.title }}</h3>

      <div v-for="item in section.items" :key="item.id" class="item">
        <div class="item-header">
          <span class="item-prompt">{{ item.prompt }}</span>
          <span :class="['confidence', item.llm_confidence]">
            {{ item.llm_confidence }}
          </span>
        </div>

        <div class="item-answer">
          <strong>Answer:</strong> {{ item.llm_answer }}
        </div>

        <div v-if="item.citation" class="item-citation">
          <span class="citation-label">Source:</span>
          Page {{ item.citation.page_number }}
          <span v-if="item.citation.excerpt" class="excerpt">
            "{{ item.citation.excerpt }}"
          </span>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
defineProps({
  analysis: { type: Object, required: true }
})
</script>

<style scoped>
.analysis-results {
  margin-top: 30px;
}

.results-header {
  margin-bottom: 20px;
  padding-bottom: 15px;
  border-bottom: 2px solid #e0e0e0;
}

.results-header h2 {
  margin: 0 0 5px 0;
  color: #1a1a1a;
}

.template-name {
  color: #666;
  font-size: 14px;
  margin: 0;
}

.section {
  margin-bottom: 30px;
}

.section-title {
  font-size: 18px;
  color: #333;
  margin: 0 0 15px 0;
  padding-bottom: 10px;
  border-bottom: 1px solid #e0e0e0;
}

.item {
  background: #f8f9fa;
  border-radius: 8px;
  padding: 15px;
  margin-bottom: 12px;
}

.item-header {
  display: flex;
  justify-content: space-between;
  align-items: flex-start;
  margin-bottom: 10px;
}

.item-prompt {
  font-weight: 500;
  color: #333;
  flex: 1;
  margin-right: 10px;
}

.confidence {
  font-size: 12px;
  padding: 3px 8px;
  border-radius: 12px;
  text-transform: uppercase;
  font-weight: 600;
}

.confidence.high {
  background: #d4edda;
  color: #155724;
}

.confidence.medium {
  background: #fff3cd;
  color: #856404;
}

.confidence.low {
  background: #f8d7da;
  color: #721c24;
}

.item-answer {
  color: #333;
  margin-bottom: 8px;
}

.item-citation {
  font-size: 13px;
  color: #666;
  background: #fff;
  padding: 8px 12px;
  border-radius: 4px;
  border-left: 3px solid #4a90d9;
}

.citation-label {
  font-weight: 600;
  margin-right: 5px;
}

.excerpt {
  display: block;
  margin-top: 5px;
  font-style: italic;
  color: #555;
}
</style>
