<script setup lang="ts">
import { computed, onMounted } from 'vue'

import { providerLabels } from '../i18n/tr'
import { useMetaStore } from '../stores/meta'

const store = useMetaStore()
onMounted(() => {
  void store.load()
})
const label = computed(() => {
  const p = store.meta?.llm.provider
  return p ? (providerLabels[p] ?? p) : ''
})
</script>

<template>
  <span
    v-if="label"
    class="provider"
    :class="store.meta?.llm.provider"
    :title="store.meta?.llm.model"
    data-test="provider"
  >
    LLM: {{ label }}
  </span>
</template>

<style scoped>
.provider {
  font-size: 0.8rem;
  white-space: nowrap;
  padding: 0.2rem 0.6rem;
  border-radius: 999px;
  background: #e4e7eb;
  color: #3e4c59;
}
.provider.claude {
  background: #e0e8f9;
  color: #2d3a8c;
}
</style>
