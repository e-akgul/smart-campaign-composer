<script setup lang="ts">
import { computed } from 'vue'

import { errorMessage } from '../i18n/errors'
import { countRunes, trimSpace } from '../text/count'
import CharCounter from './CharCounter.vue'

// The brief with its counter and, under the field, what is wrong with it
// (R1b): the length the server measures (trimmed, NFC code points), or the
// server's own refusal (serverError).
const props = withDefaults(defineProps<{ min?: number; max?: number; disabled?: boolean; serverError?: string }>(), {
  min: 10,
  max: 2000,
  disabled: false,
  serverError: '',
})
const brief = defineModel<string>({ required: true })

const trimmed = computed(() => trimSpace(brief.value))
const problem = computed(() => {
  if (props.serverError) return props.serverError
  const n = countRunes(trimmed.value)
  if (brief.value === '') return ''
  if (n === 0) return errorMessage('BRIEF_EMPTY')
  if (n < props.min) return errorMessage('BRIEF_TOO_SHORT', { min: props.min, length: n })
  if (n > props.max) return errorMessage('BRIEF_TOO_LONG', { max: props.max, length: n })
  return ''
})
</script>

<template>
  <div class="brief-editor">
    <label for="brief">Brief</label>
    <textarea
      id="brief"
      v-model="brief"
      rows="5"
      :disabled="disabled"
      :aria-invalid="problem ? 'true' : 'false'"
      aria-describedby="brief-error"
      placeholder="Örnek: Son 30 günde sepetine ürün ekleyip alışveriş yapmayan İstanbul'daki kullanıcılara %30 indirim hatırlatması gönder. Samimi ama kısa olsun."
    />
    <div class="meta">
      <span class="hint">En az {{ min }}, en fazla {{ max }} karakter.</span>
      <CharCounter
        :text="trimmed"
        :min="min"
        :max="max"
      />
    </div>
    <p
      v-if="problem"
      id="brief-error"
      class="problem"
      role="alert"
      data-test="brief-error"
    >
      {{ problem }}
    </p>
  </div>
</template>

<style scoped>
.brief-editor {
  display: grid;
  gap: 0.35rem;
}
textarea {
  width: 100%;
  box-sizing: border-box;
  font: inherit;
  padding: 0.6rem;
  border: 1px solid #cbd2d9;
  border-radius: 6px;
  resize: vertical;
}
.meta {
  display: flex;
  justify-content: space-between;
  gap: 0.5rem;
}
.hint {
  font-size: 0.8rem;
  color: #616e7c;
}
.problem {
  margin: 0;
  color: #ab091e;
  font-size: 0.85rem;
}
</style>
