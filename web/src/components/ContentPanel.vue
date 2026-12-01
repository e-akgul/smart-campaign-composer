<script setup lang="ts">
import { computed, onBeforeUnmount, ref, watch } from 'vue'

import { fieldMessage } from '../i18n/errors'
import { discardText, setKeys, setLabel } from '../i18n/tr'
import { useCampaignStore } from '../stores/campaign'
import ContentEditor from './ContentEditor.vue'
import ContentWarnings from './ContentWarnings.vue'
import ErrorBanner from './ErrorBanner.vue'
import LiveDraft from './LiveDraft.vue'
import RecipientPreview from './RecipientPreview.vue'

// The content step (R7–R12): the model's answer streams into a draft; only
// the validated result is kept and shown with its warnings, the editor and
// the recipient preview. Everything the model wrote is rendered as text
// (R30b).
const props = withDefaults(defineProps<{ busy?: boolean }>(), { busy: false })
const store = useCampaignStore()

const run = computed(() => store.content)
const running = computed(() => run.value.status === 'waiting' || run.value.status === 'streaming')
const hasSegment = computed(() => store.detail?.segment != null)
const saved = computed(() => store.detail?.content ?? null)
const disabled = computed(
  () => props.busy || running.value || !hasSegment.value || store.generating || store.detail?.generation.in_progress === true,
)
const lastDiscard = computed(() => run.value.discarded.at(-1) ?? null)
const rawFields = [
  { key: 'sms_text', label: 'SMS' },
  { key: 'email_subject', label: 'E-posta konusu' },
  { key: 'email_body', label: 'E-posta gövdesi' },
] as const
// The text sets of the campaign (D30) and the ones its content lacks.
const keys = computed(() => setKeys(store.detail?.content_languages, store.detail?.ab_test))
const missing = computed(() => {
  const b = store.detail?.readiness?.blockers.find((x) => x.code === 'CONTENT_SETS_INCOMPLETE')
  return (b?.params?.missing as string[] | undefined) ?? []
})
// While streaming the tab follows the set the model is writing; a click
// picks another.
const streamTab = ref<string | null>(null)
const shownSet = computed(() => streamTab.value ?? run.value.active ?? 'tr')
const shownDraft = computed(() => (shownSet.value === 'tr' ? run.value.draft : run.value.drafts[shownSet.value]) ?? { sms_text: '', email_subject: '', email_body: '' })
watch(
  () => run.value.status,
  (s) => {
    if (s === 'waiting') streamTab.value = null
  },
)
const known = computed(() => (store.detail?.content_env?.variables ?? []).map((v) => v.name))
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
    <p
      v-if="!saved && !running && hasSegment && !writing && run.status !== 'error'"
      class="help"
    >
      Model, brief'e ve kitleye göre SMS ve e-posta metnini yazar; sınırları aşan ya da brief'te olmayan bir teklif içeren metin işaretlenir.
      İsterseniz metni kendiniz de yazabilirsiniz.
    </p>
    <div class="actions">
      <button
        type="button"
        :class="{ primary: !saved }"
        :disabled="disabled || (writing && !saved && store.contentDirty)"
        :title="writing && !saved && store.contentDirty ? 'Elle yazdığınız metin kaydedilmedi; önce kaydedin ya da silin.' : undefined"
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
      >Önce kitleyi çıkarın: metinlerin uzunluğu kitledeki en uzun adlara göre ölçülür.</span>
    </div>

    <template v-if="running">
      <p
        class="status-line"
        role="status"
        data-test="content-status"
      >
        <span
          class="spinner"
          aria-hidden="true"
        />
        <span
          v-if="run.status === 'waiting'"
          data-test="content-waiting"
        >İçerik hazırlanıyor: model brief'i ve kitleyi okuyor… {{ elapsed }} sn</span>
        <span v-else>Model metni yazıyor… {{ elapsed }} sn · bitince kontrol edilip düzenlemeye açılır</span>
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
      <div
        v-if="keys.length > 1"
        class="tabs"
        role="tablist"
        aria-label="Metin setleri"
      >
        <button
          v-for="k in keys"
          :key="k"
          type="button"
          role="tab"
          class="tab"
          :class="{ on: shownSet === k }"
          :aria-selected="shownSet === k ? 'true' : 'false'"
          :data-test="`set-tab-${k}`"
          @click="streamTab = k"
        >
          {{ setLabel(k, keys) }}
        </button>
      </div>
      <!-- The editor's two-column frame: the raw text on the left, the
           preview on the right, so nothing moves when the result arrives. -->
      <div class="compose">
        <div class="raw">
          <div
            v-for="f in rawFields"
            :key="f.key"
            class="raw-field"
          >
            <span class="raw-name">{{ f.label }}</span>
            <p class="raw-text">
              {{ shownDraft[f.key] }}
            </p>
          </div>
        </div>
        <LiveDraft
          :draft="shownDraft"
          :footer="store.detail?.content_env?.sms_footer ?? ''"
          :known="known"
          streaming
        />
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
      <p
        v-if="!saved && hasSegment"
        class="help"
      >
        Beklemek istemezseniz metni kendiniz de yazabilirsiniz: "İçeriği elle yaz".
      </p>
    </div>

    <ContentEditor
      v-if="writing && !saved && !running"
      :key="`write-${keys.join()}`"
      :saved="null"
      :env="store.detail?.content_env ?? null"
      :disabled="disabled"
      :keys="keys"
    />

    <template v-if="saved && !running">
      <p
        class="muted"
        data-test="content-provenance"
      >
        <template v-if="saved.source === 'human'">
          Elle yazıldı ya da düzenlendi.
        </template>
        <template v-else-if="saved.llm">
          {{ saved.llm.attempts > 1 ? `Model ${saved.llm.attempts} denemede yazdı.` : 'Model yazdı.' }} Metni düzenleyebilirsiniz; kaydettiğiniz metin onaya gider.
        </template>
      </p>
      <ContentWarnings :warnings="saved.warnings" />
      <ContentEditor
        :key="`${saved.id}-${keys.join()}`"
        :saved="saved"
        :env="store.detail?.content_env ?? null"
        :disabled="disabled"
        :keys="keys"
        :missing="missing"
      />
      <RecipientPreview :key="`preview-${saved.id}`" />
    </template>
  </section>
</template>

<style scoped>
.tabs {
  display: flex;
  gap: 0.3rem;
  border-bottom: 1px solid var(--line);
}
.tab {
  border: 0;
  border-bottom: 2px solid transparent;
  border-radius: 0;
  background: none;
  padding: 0.45rem 0.8rem;
  color: var(--muted);
}
.tab.on {
  color: var(--fg);
  border-bottom-color: var(--accent);
}
.compose {
  display: grid;
  grid-template-columns: minmax(0, 1fr) minmax(0, 0.85fr);
  gap: 1.1rem;
  align-items: start;
}
.raw {
  display: grid;
  gap: 0.8rem;
  min-width: 0;
}
.raw-field {
  display: grid;
  gap: 0.3rem;
}
.raw-name {
  font-weight: 600;
}
.raw-text {
  margin: 0;
  min-height: 2.6rem;
  padding: 0.5rem 0.65rem;
  border: 1px dashed var(--line-strong);
  border-radius: 8px;
  color: var(--muted);
  white-space: pre-wrap;
  overflow-wrap: anywhere;
  font-size: 0.9rem;
}
@media (max-width: 760px) {
  .compose {
    grid-template-columns: minmax(0, 1fr);
  }
}
.actions {
  display: flex;
  flex-wrap: wrap;
  gap: 0.8rem;
  align-items: center;
}
.muted {
  color: var(--muted);
  margin: 0;
}
.discarded {
  border: 1px solid var(--warn-line);
  background: var(--warn-soft);
  padding: 0.5rem 0.8rem;
  border-radius: 6px;
}
.discarded p,
.discarded ul {
  margin: 0;
}
</style>
