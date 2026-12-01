<script setup lang="ts">
import { computed, onBeforeUnmount, ref } from 'vue'

import type { ContentField } from '../api/types'
import { fieldMessage } from '../i18n/errors'
import { discardText, fieldLabels } from '../i18n/tr'
import { useCampaignStore } from '../stores/campaign'
import ContentEditor from './ContentEditor.vue'
import ContentWarnings from './ContentWarnings.vue'
import ErrorBanner from './ErrorBanner.vue'
import RecipientPreview from './RecipientPreview.vue'

// The content step (R7–R12): the model's answer streams into a draft; only
// the validated result is kept and shown with its warnings, the editor and
// the recipient preview. Everything the model wrote is rendered as text
// (R30b).
const props = withDefaults(defineProps<{ busy?: boolean }>(), { busy: false })
const store = useCampaignStore()

const fields: ContentField[] = ['sms_text', 'email_subject', 'email_body']
const run = computed(() => store.content)
const running = computed(() => run.value.status === 'waiting' || run.value.status === 'streaming')
const hasSegment = computed(() => store.detail?.segment != null)
const saved = computed(() => store.detail?.content ?? null)
const disabled = computed(
  () => props.busy || running.value || !hasSegment.value || store.generating || store.detail?.generation.in_progress === true,
)
const lastDiscard = computed(() => run.value.discarded.at(-1) ?? null)
// R25c: without content the person can write it; the server checks it like
// the model's (R11b).
const writing = ref(false)

const elapsed = ref(0)
let timer: ReturnType<typeof setInterval> | undefined
function stopTimer() {
  if (timer !== undefined) clearInterval(timer)
  timer = undefined
}
onBeforeUnmount(stopTimer)

// R39c, D13: a retry reads the campaign first; it generates again only when
// the fresh campaign does not answer the failure already.
async function retry() {
  if (await store.refreshForContentRetry()) return
  await generate()
}

async function generate() {
  elapsed.value = 0
  stopTimer()
  timer = setInterval(() => {
    elapsed.value += 1
  }, 1000)
  try {
    await store.generateContent()
  } finally {
    stopTimer()
  }
}
</script>

<template>
  <section class="card">
    <h2>İçerik</h2>
    <div class="actions">
      <button
        type="button"
        :disabled="disabled"
        data-test="generate-content"
        @click="generate"
      >
        {{ saved ? 'İçeriği yeniden üret' : 'İçeriği üret' }}
      </button>
      <button
        v-if="!saved && !running && hasSegment && !writing"
        type="button"
        :disabled="disabled"
        data-test="write-content"
        @click="writing = true"
      >
        İçeriği elle yaz
      </button>
      <span
        v-if="!hasSegment"
        class="muted"
      >Önce kitleyi çıkarın: metinler kitledeki en uzun adlara göre ölçülür.</span>
    </div>

    <template v-if="running">
      <p
        v-if="run.status === 'waiting'"
        class="muted"
        data-test="content-waiting"
      >
        İçerik hazırlanıyor… {{ elapsed }} sn
      </p>
      <div
        v-if="lastDiscard"
        class="discarded"
        data-test="draft-discarded"
      >
        <p>{{ discardText(lastDiscard.n, lastDiscard.reason) }}</p>
        <ul v-if="lastDiscard.errors.length">
          <li
            v-for="(e, i) in lastDiscard.errors"
            :key="i"
          >
            {{ fieldMessage(e.code, e.params) }}
          </li>
        </ul>
      </div>
      <div class="draft">
        <div
          v-for="f in fields"
          :key="f"
        >
          <h4>{{ fieldLabels[f] }}</h4>
          <p
            class="text"
            :data-test="`draft-${f}`"
          >
            {{ run.draft[f] }}
          </p>
        </div>
      </div>
    </template>

    <div
      v-if="run.status === 'error'"
      data-test="content-error"
    >
      <ErrorBanner
        :error="run.error"
        retry
        @retry="retry"
        @expired="store.dismissContentError()"
      />
    </div>

    <ContentEditor
      v-if="writing && !saved && !running"
      :saved="null"
      :env="store.detail?.content_env ?? null"
      :disabled="disabled"
    />

    <template v-if="saved && !running">
      <p
        class="muted"
        data-test="content-provenance"
      >
        <template v-if="saved.source === 'human'">
          Elle yazıldı ya da düzenlendi (sürüm {{ saved.seq }}).
        </template>
        <template v-else-if="saved.llm">
          {{ saved.llm.attempts > 1 ? `${saved.llm.attempts} denemede üretildi` : 'İlk denemede üretildi' }} (sürüm {{ saved.seq }}).
        </template>
      </p>
      <ContentWarnings :warnings="saved.warnings" />
      <ContentEditor
        :key="saved.id"
        :saved="saved"
        :env="store.detail?.content_env ?? null"
        :disabled="disabled"
      />
      <RecipientPreview :key="`preview-${saved.id}`" />
    </template>
  </section>
</template>

<style scoped>
.card {
  background: #fff;
  border: 1px solid #e4e7eb;
  border-radius: 8px;
  padding: 1rem 1.2rem;
  margin: 1rem 0;
  display: grid;
  gap: 0.8rem;
}
.card h2 {
  margin: 0;
  font-size: 1.1rem;
}
.actions {
  display: flex;
  flex-wrap: wrap;
  gap: 0.8rem;
  align-items: center;
}
.muted {
  color: #7b8794;
  margin: 0;
}
.draft h4 {
  margin: 0.4rem 0 0.2rem;
}
.text {
  margin: 0;
  white-space: pre-wrap;
  overflow-wrap: anywhere;
  background: #f5f7fa;
  padding: 0.4rem 0.6rem;
  border-radius: 4px;
  min-height: 1.2rem;
}
.discarded {
  border: 1px solid #f0d27a;
  background: #fffbea;
  padding: 0.5rem 0.8rem;
  border-radius: 6px;
}
.discarded p,
.discarded ul {
  margin: 0;
}
</style>
