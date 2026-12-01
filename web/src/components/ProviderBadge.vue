<script setup lang="ts">
import { computed, onMounted } from 'vue'

import { providerHints, providerLabels } from '../i18n/tr'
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
    :title="`${providerHints[store.meta?.llm.provider ?? ''] ?? ''} ${store.meta?.llm.model ?? ''}`.replace(/\s+$/, '')"
    data-test="provider"
  >
    {{ label }}
  </span>
</template>

<style scoped>
.provider {
  display: inline-flex;
  align-items: center;
  gap: 0.4rem;
  font-size: 0.78rem;
  white-space: nowrap;
  padding: 0.2rem 0.65rem;
  border-radius: 999px;
  background: var(--sunken);
  color: var(--muted);
  min-width: 0;
}
/* The mock model is marked: its texts do not come from Claude. */
.provider::before {
  content: '';
  width: 7px;
  height: 7px;
  border-radius: 50%;
  background: var(--warn);
}
.provider.claude::before {
  background: var(--ok);
}
</style>
