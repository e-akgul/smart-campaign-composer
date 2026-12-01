<script setup lang="ts">
import type { Warning } from '../api/types'
import { warningText } from '../i18n/tr'

// Soft findings of the audience step (R2c, R3e). Approval will need them
// acknowledged (R13g); here they are shown.
defineProps<{ warnings: Warning[] }>()
</script>

<template>
  <ul
    v-if="warnings.length"
    class="warnings"
    data-test="segment-warnings"
  >
    <li
      v-for="w in warnings"
      :key="w.id"
      :data-test="`warning-${w.code}`"
    >
      {{ warningText(w) }}
    </li>
  </ul>
</template>

<style scoped>
.warnings {
  margin: 0;
  padding: 0.6rem 0.8rem 0.6rem 1.8rem;
  background: var(--warn-soft);
  border: 1px solid var(--warn-line);
  border-radius: 6px;
  color: var(--warn);
}
</style>
