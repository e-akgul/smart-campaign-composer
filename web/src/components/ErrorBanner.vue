<script setup lang="ts">
import { computed } from 'vue'

import type { ApiError } from '../api/client'
import { errorMessage, fieldMessage } from '../i18n/errors'

const props = withDefaults(defineProps<{ error: ApiError | null; retry?: boolean }>(), { retry: false })
const emit = defineEmits<{ retry: [] }>()
const message = computed(() => (props.error ? errorMessage(props.error.code, props.error.params) : ''))
</script>

<template>
  <div
    v-if="error"
    class="error"
    role="alert"
    data-test="error"
  >
    <p>{{ message }}</p>
    <ul v-if="error.errors.length">
      <li
        v-for="(f, i) in error.errors"
        :key="i"
      >
        {{ fieldMessage(f.code, f.params) }}
      </li>
    </ul>
    <button
      v-if="retry"
      type="button"
      @click="emit('retry')"
    >
      Tekrar dene
    </button>
  </div>
</template>

<style scoped>
.error {
  border: 1px solid #f29b9b;
  background: #fff5f5;
  color: #610316;
  padding: 0.75rem 1rem;
  border-radius: 6px;
}
.error p {
  margin: 0 0 0.4rem;
}
ul {
  margin: 0 0 0.4rem;
  padding-left: 1.2rem;
}
</style>
