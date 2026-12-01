<script setup lang="ts">
import { ref } from 'vue'

import { toApiError, type ApiError } from '../api/client'
import type { LLMCall } from '../api/types'
import { fieldMessage } from '../i18n/errors'
import { llmKindLabels, llmOutcomeLabels, llmStepLabels } from '../i18n/tr'
import { useCampaignStore } from '../stores/campaign'
import ErrorBanner from './ErrorBanner.vue'

// R32d: what the model produced and what was validated, call by call. Loaded
// when the section is opened; the raw output is printed as text (R30b).
const store = useCampaignStore()
const calls = ref<LLMCall[] | null>(null)
const loading = ref(false)
const error = ref<ApiError | null>(null)

async function load() {
  loading.value = true
  try {
    calls.value = await store.loadLLMCalls()
    error.value = null
  } catch (e) {
    error.value = toApiError(e)
  } finally {
    loading.value = false
  }
}

function toggled(event: Event) {
  if ((event.target as HTMLDetailsElement).open && calls.value === null) void load()
}

function model(c: LLMCall): string {
  return c.served_model && c.served_model !== c.model ? `${c.model} → ${c.served_model}` : c.model
}

function tokens(c: LLMCall): string {
  if (c.input_tokens === null && c.output_tokens === null) return '—'
  return `${c.input_tokens ?? 0} girdi / ${c.output_tokens ?? 0} çıktı`
}
</script>

<template>
  <details
    class="card"
    data-test="llm-calls"
    @toggle="toggled"
  >
    <summary>Model kayıtları <span class="hint">(teknik ayrıntı: her çağrının çıktısı, süresi ve doğrulama sonucu)</span></summary>
    <div class="actions">
      <button
        type="button"
        :disabled="loading"
        data-test="llm-calls-refresh"
        @click="load"
      >
        Yenile
      </button>
      <span
        v-if="loading"
        class="muted"
      >Yükleniyor…</span>
    </div>
    <ErrorBanner
      :error="error"
      retry
      @retry="load"
    />
    <p
      v-if="calls && calls.length === 0"
      class="muted"
      data-test="llm-calls-empty"
    >
      Bu kampanya için henüz model çağrısı yok.
    </p>
    <ol
      v-if="calls && calls.length"
      class="calls"
    >
      <li
        v-for="c in calls"
        :key="c.id"
        data-test="llm-call"
      >
        <p class="head">
          <strong>{{ llmStepLabels[c.step] ?? c.step }}</strong>
          · {{ c.attempt }}. çağrı ({{ llmKindLabels[c.kind] ?? c.kind }})
          · <span :class="c.outcome === 'valid' ? 'ok' : 'bad'">{{ llmOutcomeLabels[c.outcome] ?? c.outcome }}</span>
        </p>
        <p class="muted">
          {{ model(c) }}<template v-if="c.fallback_used">
            (yedek model)
          </template>
          · {{ c.latency_ms }} ms<template v-if="c.first_event_ms !== null">
            (ilk veri {{ c.first_event_ms }} ms)
          </template>
          · {{ tokens(c) }} · istem {{ c.prompt_version }}
        </p>
        <ul
          v-if="c.validation_errors.length"
          class="issues"
          data-test="llm-call-issues"
        >
          <li
            v-for="(e, i) in c.validation_errors"
            :key="i"
          >
            {{ fieldMessage(e.code, e.params) }} <code>{{ e.path }}</code>
          </li>
        </ul>
        <details v-if="c.raw_output">
          <summary>Modelin ham çıktısı</summary>
          <pre
            class="raw"
            data-test="llm-call-raw"
          >{{ c.raw_output }}</pre>
        </details>
      </li>
    </ol>
  </details>
</template>

<style scoped>
summary .hint {
  color: var(--muted);
  font-weight: 400;
  font-size: 0.85rem;
}
.card {
  background: var(--surface);
  border: 1px solid var(--line);
  border-radius: 8px;
  padding: 1rem 1.2rem;
  margin: 1rem 0;
}
summary {
  cursor: pointer;
  font-weight: 600;
}
.actions {
  display: flex;
  flex-wrap: wrap;
  gap: 0.8rem;
  align-items: center;
  margin: 0.6rem 0;
}
.calls {
  padding-left: 1.2rem;
  display: grid;
  gap: 0.8rem;
}
.head {
  margin: 0;
}
.muted {
  color: var(--muted);
  margin: 0.2rem 0;
  font-size: 0.85rem;
}
.ok {
  color: var(--ok);
}
.bad {
  color: var(--bad);
}
.issues {
  margin: 0.3rem 0;
  font-size: 0.9rem;
}
.raw {
  white-space: pre-wrap;
  overflow-wrap: anywhere;
  background: var(--sunken);
  padding: 0.5rem;
  border-radius: 4px;
  max-height: 20rem;
  overflow: auto;
  font-size: 0.8rem;
}
</style>
