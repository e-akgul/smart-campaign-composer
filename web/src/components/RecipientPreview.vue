<script setup lang="ts">
import { computed, ref } from 'vue'

import { toApiError, type ApiError } from '../api/client'
import type { Preview } from '../api/types'
import { useCampaignStore } from '../stores/campaign'
import ErrorBanner from './ErrorBanner.vue'

// What a recipient will get (R10f): the worst case of the audience, or a
// chosen recipient with fallbacks, the footer, the campaign link and the
// unsubscribe line. Recipient data is rendered as text (R30b).
const store = useCampaignStore()
const preview = ref<Preview | null>(null)
const selected = ref(0)
const loading = ref(false)
const error = ref<ApiError | null>(null)

const shown = computed(() => (selected.value ? preview.value?.recipient : preview.value?.worst_case) ?? null)

async function load(userId?: number) {
  loading.value = true
  try {
    preview.value = await store.loadPreview(userId)
    error.value = null
  } catch (e) {
    error.value = toApiError(e)
  } finally {
    loading.value = false
  }
}

function choose(event: Event) {
  selected.value = Number((event.target as HTMLSelectElement).value)
  void load(selected.value || undefined)
}
</script>

<template>
  <section
    class="preview"
    data-test="recipient-preview"
  >
    <div class="actions">
      <button
        type="button"
        :disabled="loading"
        data-test="preview-load"
        @click="load(selected || undefined)"
      >
        Önizle
      </button>
      <select
        v-if="preview"
        :value="selected"
        data-test="preview-recipient"
        @change="choose"
      >
        <option :value="0">
          En kötü durum (kitledeki en uzun değerler)
        </option>
        <option
          v-for="r in preview.recipients"
          :key="r.id"
          :value="r.id"
        >
          #{{ r.id }} {{ r.first_name }} {{ r.last_name }}
        </option>
      </select>
    </div>
    <ErrorBanner :error="error" />
    <template v-if="shown">
      <h4>SMS ({{ shown.sms_length }} / 160 karakter)</h4>
      <p
        class="text"
        data-test="preview-sms"
      >
        {{ shown.sms || 'Bu alıcıya SMS gitmez.' }}
      </p>
      <h4>E-posta</h4>
      <p
        class="text subject"
        data-test="preview-subject"
      >
        {{ shown.email_subject || 'Bu alıcıya e-posta gitmez.' }}
      </p>
      <p
        v-if="shown.email_body"
        class="text"
        data-test="preview-body"
      >
        {{ shown.email_body }}
      </p>
    </template>
  </section>
</template>

<style scoped>
.preview {
  display: grid;
  gap: 0.5rem;
  border-top: 1px solid var(--line);
  padding-top: 0.8rem;
}
.actions {
  display: flex;
  flex-wrap: wrap;
  gap: 0.6rem;
  align-items: center;
}
h4 {
  margin: 0.3rem 0 0;
}
.text {
  margin: 0;
  white-space: pre-wrap;
  overflow-wrap: anywhere;
  background: var(--sunken);
  padding: 0.4rem 0.6rem;
  border-radius: 4px;
}
.subject {
  font-weight: 600;
}
</style>
