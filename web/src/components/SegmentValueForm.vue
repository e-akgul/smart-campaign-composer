<script setup lang="ts">
import { ref } from 'vue'

import type { City, Condition, Rule } from '../api/types'
import { languageLabels } from '../i18n/tr'

// Corrects the values of the existing conditions (Y7): cities, languages,
// counts and windows. Fields and operators stay; the backend validates the
// result with the same validator as LLM output (R5c).
const props = withDefaults(defineProps<{ rule: Rule; cities: City[]; disabled?: boolean }>(), { disabled: false })
const emit = defineEmits<{ submit: [conditions: Condition[]]; cancel: [] }>()

const draft = ref<Condition[]>(props.rule.conditions.map((c) => ({ ...c, values: c.values ? [...c.values] : undefined })))
const countLabels: Record<string, string> = { cart_add_count: 'Sepete ekleme', purchase_count: 'Satın alma' }
const opLabels: Record<string, string> = { gte: 'en az', lte: 'en fazla', eq: 'tam' }
const languages = Object.keys(languageLabels)

function toggle(c: Condition, value: string, on: boolean) {
  const current = c.values ?? []
  c.values = on ? [...current, value] : current.filter((v) => v !== value)
}

function submit() {
  emit('submit', draft.value.map((c) => ({ ...c })))
}

// The panel's "Tekrar dene" after a failed save sends what the form holds
// now (R39f).
defineExpose({ submit })
</script>

<template>
  <form
    class="form"
    data-test="value-form"
    @submit.prevent="submit"
  >
    <fieldset
      v-for="(c, i) in draft"
      :key="i"
    >
      <template v-if="c.field === 'city'">
        <legend>Şehir {{ c.op === 'not_in' ? '(bu şehirler dışında)' : '' }}</legend>
        <label
          v-for="city in cities"
          :key="city.code"
          class="option"
        >
          <input
            type="checkbox"
            :checked="c.values?.includes(city.code)"
            :disabled="disabled"
            :data-test="`city-${i}-${city.code}`"
            @change="toggle(c, city.code, ($event.target as HTMLInputElement).checked)"
          >
          {{ city.display }}
        </label>
      </template>
      <template v-else-if="c.field === 'language'">
        <legend>Dil</legend>
        <label
          v-for="lang in languages"
          :key="lang"
          class="option"
        >
          <input
            type="checkbox"
            :checked="c.values?.includes(lang)"
            :disabled="disabled"
            @change="toggle(c, lang, ($event.target as HTMLInputElement).checked)"
          >
          {{ languageLabels[lang] }}
        </label>
      </template>
      <template v-else>
        <legend>{{ countLabels[c.field] ?? c.field }}</legend>
        <label>
          Son
          <input
            v-model.number="c.window_days"
            type="number"
            min="1"
            max="365"
            :disabled="disabled"
            :data-test="`window-${i}`"
          >
          gün
        </label>
        <label>
          {{ opLabels[c.op] ?? c.op }}
          <input
            v-model.number="c.value"
            type="number"
            min="0"
            max="1000"
            :disabled="disabled"
            :data-test="`value-${i}`"
          >
          kez
        </label>
      </template>
    </fieldset>
    <div class="actions">
      <button
        type="submit"
        class="primary"
        :disabled="disabled"
        data-test="save-values"
      >
        Değerleri kaydet
      </button>
      <button
        type="button"
        :disabled="disabled"
        data-test="cancel-values"
        @click="emit('cancel')"
      >
        Vazgeç
      </button>
    </div>
  </form>
</template>

<style scoped>
.form {
  display: grid;
  gap: 0.6rem;
}
/* Each condition is a sub-panel; the legend sits inside as its title. */
fieldset {
  margin: 0;
  border: 1px solid var(--line);
  border-radius: 8px;
  background: var(--sunken);
  padding: 2.1rem 0.9rem 0.75rem;
  position: relative;
  display: flex;
  flex-wrap: wrap;
  gap: 0.45rem 1rem;
  align-items: center;
}
legend {
  position: absolute;
  top: 0.65rem;
  left: 0.9rem;
  padding: 0;
  font-weight: 600;
  font-size: 0.9rem;
}
input[type='number'] {
  width: 5rem;
  padding: 0.35rem 0.5rem;
}
.actions {
  display: flex;
  flex-wrap: wrap;
  gap: 0.6rem;
}
</style>
