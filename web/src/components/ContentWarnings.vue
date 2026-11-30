<script setup lang="ts">
import type { ContentWarning } from '../api/types'
import { contentWarningText } from '../i18n/tr'

// Soft findings about the content (R12, R9e): facts the brief does not give,
// the brief's offer missing in a channel. They never block saving; approval
// will need them acknowledged (R13g).
defineProps<{ warnings: ContentWarning[] }>()
</script>

<template>
  <div
    v-if="warnings.length"
    class="warnings"
    data-test="content-warnings"
  >
    <p>Doğruluk uyarıları; onaydan önce kontrol edin:</p>
    <ul>
      <li
        v-for="w in warnings"
        :key="w.id"
        :data-test="`content-warning-${w.code}`"
      >
        {{ contentWarningText(w) }}
      </li>
    </ul>
  </div>
</template>

<style scoped>
.warnings {
  padding: 0.6rem 0.8rem;
  background: #fffbea;
  border: 1px solid #f0d27a;
  border-radius: 6px;
  color: #5c4813;
}
.warnings p {
  margin: 0 0 0.3rem;
  font-weight: 600;
}
.warnings ul {
  margin: 0;
  padding-left: 1.2rem;
  overflow-wrap: anywhere;
}
</style>
