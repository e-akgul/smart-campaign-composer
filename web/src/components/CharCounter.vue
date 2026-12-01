<script setup lang="ts">
import { computed } from 'vue'

import { countRunes } from '../text/count'

// Counts code points after NFC, like the backend (Y4); String.length would
// count an emoji twice.
const props = withDefaults(defineProps<{ text: string; max: number; min?: number }>(), { min: 0 })
const count = computed(() => countRunes(props.text))
const state = computed(() => {
  if (count.value > props.max) return 'over'
  if (count.value < props.min) return 'under'
  return 'ok'
})
</script>

<template>
  <span
    class="counter"
    :class="state"
    data-test="counter"
  >
    {{ count }} / {{ max }}
  </span>
</template>

<style scoped>
.counter {
  font-size: 0.8rem;
  color: var(--muted);
  font-variant-numeric: tabular-nums;
}
.over {
  color: var(--bad);
  font-weight: 600;
}
</style>
