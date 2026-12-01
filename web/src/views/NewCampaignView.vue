<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useRouter } from 'vue-router'

import { request, toApiError, type ApiError } from '../api/client'
import { createActionKeys } from '../api/keys'
import type { CampaignDetail, ChannelName } from '../api/types'
import BriefEditor from '../components/BriefEditor.vue'
import ChannelToggles from '../components/ChannelToggles.vue'
import ABToggle from '../components/ABToggle.vue'
import LanguageToggle from '../components/LanguageToggle.vue'
import ErrorBanner from '../components/ErrorBanner.vue'
import { errorMessage, fieldMessage } from '../i18n/errors'
import { countRunes, trimSpace } from '../text/count'

const router = useRouter()

// Briefs to start from (D29): the case's sample and two of the kinds the
// mock model knows; clicking one fills the field, nothing is sent.
const examples = [
  {
    label: 'Sepet hatırlatması · İstanbul · %30',
    text: "Son 30 günde sepetine ürün ekleyip alışveriş yapmayan İstanbul'daki kullanıcılara %30 indirim hatırlatması gönder. Samimi ama kısa olsun.",
  },
  {
    label: 'Alışveriş yapanlara %10',
    text: 'Türkçe konuşan ve son 6 ayda alışveriş yapan kullanıcılara SMS ve e-posta ile %10 indirim duyurusu gönder.',
  },
  { label: 'Yeni sezon duyurusu', text: 'Herkese yeni sezon duyurusu gönder, kısa ve samimi olsun.' },
]
const brief = ref('')
const channels = ref<ChannelName[]>(['sms', 'email'])
const ctaURL = ref('')
const languages = ref<string[]>(['tr'])
const ab = ref(false)
const sending = ref(false)
const error = ref<ApiError | null>(null)

// A refusal of the brief is shown under the field (R1b); other errors in
// the banner, with a retry for the transient ones (R39c).
const briefError = ref('')
const briefCodes = new Set(['BRIEF_EMPTY', 'BRIEF_TOO_SHORT', 'BRIEF_TOO_LONG'])
const retryable = new Set(['NETWORK', 'UNAVAILABLE', 'INTERNAL'])

// One key per form content: a retry after a network error reuses it, so the
// campaign is created at most once (R39b, S1). Other content is another
// request; going back to the same content is the same one again (D32).
const keys = createActionKeys()
watch([brief, channels, ctaURL, languages, ab], () => {
  briefError.value = ''
})

const valid = computed(() => {
  const n = countRunes(trimSpace(brief.value))
  return n >= 10 && n <= 2000 && channels.value.length > 0
})

async function submit() {
  if (!valid.value || sending.value) return
  sending.value = true
  try {
    const body: Record<string, unknown> = { brief: brief.value, channels: channels.value }
    if (languages.value.includes('en')) body.content_languages = languages.value
    if (ab.value) body.ab_test = true
    if (trimSpace(ctaURL.value)) body.cta_url = trimSpace(ctaURL.value)
    const action = JSON.stringify(body)
    const r = await request<CampaignDetail>('/api/campaigns', { method: 'POST', body, idempotencyKey: keys.key(action) })
    keys.done(action)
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
  <main class="page narrow">
    <RouterLink
      to="/"
      class="crumb"
    >
      ← Kampanyalar
    </RouterLink>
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
      <div
        class="examples"
        role="group"
        aria-label="Örnek brief'ler"
      >
        <span class="muted">Örnekle başlayın:</span>
        <button
          v-for="e in examples"
          :key="e.label"
          type="button"
          class="example"
          :disabled="sending"
          data-test="example-brief"
          @click="brief = e.text"
        >
          {{ e.label }}
        </button>
      </div>
      <ChannelToggles
        v-model="channels"
        :disabled="sending"
      />
      <LanguageToggle
        v-model="languages"
        :disabled="sending"
      />
      <ABToggle
        v-model="ab"
        :disabled="sending"
      />
      <label class="cta">
        <span>Kampanya bağlantısı <span class="muted">isteğe bağlı, yalnızca e-postada</span></span>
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
      <div class="submit">
        <button
          type="submit"
          class="primary"
          :disabled="!valid || sending"
          data-test="create"
        >
          <span
            v-if="sending"
            class="spinner"
            aria-hidden="true"
          />
          {{ sending ? 'Oluşturuluyor…' : 'Kampanyayı oluştur' }}
        </button>
        <span
          v-if="!valid && !sending"
          class="help"
          data-test="create-hint"
        >{{ channels.length ? 'Oluşturmak için en az 10 karakterlik bir istek yazın.' : 'En az bir kanal seçin.' }}</span>
      </div>
      <ol class="next">
        <li><b>Kitle</b>Model brief'ten bir kural çıkarır; kaç kişiye gideceğini görürsünüz.</li>
        <li><b>İçerik</b>SMS ve e-posta metni; sınırlar ve önizlemeyle düzenlenir.</li>
        <li><b>Onay ve gönderim</b>Hemen ya da ileri bir saatte; canlı izlenir.</li>
      </ol>
    </form>
  </main>
</template>

<style scoped>
h1 {
  margin: 0;
  font-size: 1.6rem;
}
.form {
  display: grid;
  gap: 1.1rem;
}
.submit {
  display: flex;
  flex-wrap: wrap;
  gap: 0.5rem 0.9rem;
  align-items: center;
}
.examples {
  display: flex;
  flex-wrap: wrap;
  gap: 0.45rem;
  align-items: center;
}
.example {
  font-weight: 500;
  font-size: 0.82rem;
  border-radius: 999px;
  padding: 0.3rem 0.8rem;
  white-space: normal;
  text-align: left;
}
.cta {
  display: grid;
  gap: 0.35rem;
  font-weight: 600;
}
.muted {
  color: var(--muted);
  font-weight: 400;
  font-size: 0.85rem;
}
.next {
  list-style: none;
  margin: 0.5rem 0 0;
  padding: 0;
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 0.6rem;
  counter-reset: step;
}
.next li {
  counter-increment: step;
  background: var(--sunken);
  border-radius: 8px;
  padding: 0.6rem 0.75rem;
  font-size: 0.82rem;
  color: var(--muted);
}
.next b {
  display: block;
  color: var(--fg);
  font-size: 0.9rem;
}
.next b::before {
  content: counter(step) ' · ';
}
@media (max-width: 640px) {
  .next {
    grid-template-columns: minmax(0, 1fr);
  }
}
</style>
