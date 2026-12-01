<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useRouter } from 'vue-router'

import { newIdempotencyKey, request, toApiError, type ApiError } from '../api/client'
import type { CampaignDetail, ChannelName } from '../api/types'
import BriefEditor from '../components/BriefEditor.vue'
import ChannelToggles from '../components/ChannelToggles.vue'
import ErrorBanner from '../components/ErrorBanner.vue'
import { errorMessage, fieldMessage } from '../i18n/errors'
import { countRunes, trimSpace } from '../text/count'

const router = useRouter()
const brief = ref('')
const channels = ref<ChannelName[]>(['sms', 'email'])
const ctaURL = ref('')
const sending = ref(false)
const error = ref<ApiError | null>(null)

// A refusal of the brief is shown under the field (R1b); other errors in
// the banner, with a retry for the transient ones (R39c).
const briefError = ref('')
const briefCodes = new Set(['BRIEF_EMPTY', 'BRIEF_TOO_SHORT', 'BRIEF_TOO_LONG'])
const retryable = new Set(['NETWORK', 'UNAVAILABLE', 'INTERNAL'])

// One key per user action: a retry after a network error reuses it, so the
// campaign is created at most once (R39b, S1). Editing the form starts a new
// action.
let key = ''
watch([brief, channels, ctaURL], () => {
  key = ''
  briefError.value = ''
})

const valid = computed(() => {
  const n = countRunes(trimSpace(brief.value))
  return n >= 10 && n <= 2000 && channels.value.length > 0
})

async function submit() {
  if (!valid.value || sending.value) return
  key ||= newIdempotencyKey()
  sending.value = true
  try {
    const body: Record<string, unknown> = { brief: brief.value, channels: channels.value }
    if (trimSpace(ctaURL.value)) body.cta_url = trimSpace(ctaURL.value)
    const r = await request<CampaignDetail>('/api/campaigns', { method: 'POST', body, idempotencyKey: key })
    await router.push(`/kampanyalar/${r.data.id}`)
  } catch (e) {
    const err = toApiError(e)
    const field = err.errors.find((f) => f.path === '/brief')
    if (briefCodes.has(err.code)) {
      briefError.value = errorMessage(err.code, err.params)
      error.value = null
    } else if (field) {
      briefError.value = fieldMessage(field.code, field.params)
      error.value = null
    } else {
      error.value = err
    }
  } finally {
    sending.value = false
  }
}
</script>

<template>
  <main class="page">
    <h1>Yeni kampanya</h1>
    <form
      class="form"
      @submit.prevent="submit"
    >
      <BriefEditor
        v-model="brief"
        :disabled="sending"
        :server-error="briefError"
      />
      <ChannelToggles
        v-model="channels"
        :disabled="sending"
      />
      <label class="cta">
        Kampanya bağlantısı (isteğe bağlı, yalnızca e-postada)
        <input
          v-model="ctaURL"
          type="url"
          placeholder="https://"
          :disabled="sending"
        >
      </label>
      <ErrorBanner
        :error="error"
        :retry="error !== null && retryable.has(error.code)"
        @retry="submit"
      />
      <div>
        <button
          type="submit"
          :disabled="!valid || sending"
          data-test="create"
        >
          {{ sending ? 'Oluşturuluyor…' : 'Kampanyayı oluştur' }}
        </button>
      </div>
    </form>
  </main>
</template>

<style scoped>
.form {
  display: grid;
  gap: 1rem;
}
.cta {
  display: grid;
  gap: 0.35rem;
}
.cta input {
  font: inherit;
  padding: 0.5rem;
  border: 1px solid #cbd2d9;
  border-radius: 6px;
}
</style>
