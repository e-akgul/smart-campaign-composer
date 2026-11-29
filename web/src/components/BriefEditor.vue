<script setup lang="ts">
import CharCounter from './CharCounter.vue'

withDefaults(defineProps<{ min?: number; max?: number; disabled?: boolean }>(), { min: 10, max: 2000, disabled: false })
const brief = defineModel<string>({ required: true })
</script>

<template>
  <div class="brief-editor">
    <label for="brief">Brief</label>
    <textarea
      id="brief"
      v-model="brief"
      rows="5"
      :disabled="disabled"
      placeholder="Örnek: Son 30 günde sepetine ürün ekleyip alışveriş yapmayan İstanbul'daki kullanıcılara %30 indirim hatırlatması gönder. Samimi ama kısa olsun."
    />
    <div class="meta">
      <span class="hint">En az {{ min }}, en fazla {{ max }} karakter.</span>
      <CharCounter
        :text="brief"
        :min="min"
        :max="max"
      />
    </div>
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
}
.hint {
  font-size: 0.8rem;
  color: #616e7c;
}
</style>
