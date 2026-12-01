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
    <label for="brief">Kampanya isteği (brief)</label>
    <p class="help">
      Kime, hangi kanaldan ve ne söylemek istediğinizi düz cümlelerle yazın. Kitleyi ve metni model bundan çıkarır; ikisini de sonra görüp düzeltebilirsiniz.
    </p>
    <textarea
      id="brief"
      v-model="brief"
      rows="5"
      :disabled="disabled"
      :aria-invalid="problem ? 'true' : 'false'"
      aria-describedby="brief-error"
      placeholder="Örnek: İstanbul'da sepetini bırakanlara %30 indirim hatırlatması gönder."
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
label {
  font-weight: 600;
}
textarea {
  width: 100%;
  resize: vertical;
}
.meta {
  display: flex;
  justify-content: space-between;
  gap: 0.5rem;
}
.hint {
  font-size: 0.8rem;
  color: var(--muted);
}
.problem {
  margin: 0;
  color: var(--bad);
  font-size: 0.85rem;
}
</style>
