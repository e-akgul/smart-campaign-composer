<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useRouter } from 'vue-router'

import { toApiError, type ApiError } from '../api/client'
import type { ChannelName } from '../api/types'
import ApprovalPanel from '../components/ApprovalPanel.vue'
import BriefEditor from '../components/BriefEditor.vue'
import CampaignSummary from '../components/CampaignSummary.vue'
import ChannelToggles from '../components/ChannelToggles.vue'
import ContentPanel from '../components/ContentPanel.vue'
import ErrorBanner from '../components/ErrorBanner.vue'
import ABToggle from '../components/ABToggle.vue'
import LanguageToggle from '../components/LanguageToggle.vue'
import LLMCallsPanel from '../components/LLMCallsPanel.vue'
import SegmentPanel from '../components/SegmentPanel.vue'
import SendDashboard from '../components/SendDashboard.vue'
import StatusBadge from '../components/StatusBadge.vue'
import StepRail from '../components/StepRail.vue'
import { channelLabels, istanbulTime } from '../i18n/tr'
import { useCampaignStore, type CampaignChanges } from '../stores/campaign'
import { useMetaStore } from '../stores/meta'
import { countRunes, trimSpace } from '../text/count'
import { campaignTitle } from '../text/title'

const props = defineProps<{ id: string }>()
const store = useCampaignStore()
const meta = useMetaStore()
void meta.load()

const saving = ref(false)
const saveError = ref<ApiError | null>(null)
const editingBrief = ref(false)
const draftBrief = ref('')

// The URL is the source of truth: a reload restores the campaign (R1). The
// page is reused for the next campaign: what was being written for the one
// left behind does not stay to be saved onto it (review B #4).
watch(
  () => props.id,
  (id, before) => {
    if (before !== undefined && id !== before) {
      editingBrief.value = false
      draftBrief.value = ''
      saveError.value = null
    }
    void store.load(id)
  },
  { immediate: true },
)
const channels = ref<ChannelName[]>([])
const languages = ref<string[]>(['tr'])
const ab = ref(false)
watch(
  () => store.detail,
  (d) => {
    if (d) {
      channels.value = [...d.channels]
      languages.value = [...(d.content_languages ?? ['tr'])]
      ab.value = d.ab_test === true
    }
  },
  { immediate: true },
)

// From the send on the campaign cannot be edited (R13b, S8).
// A started send is final; a planned one waits for its moment and is not
// edited until the plan is cancelled (D28).
const started = computed(() => ['sending', 'completed', 'completed_with_failures'].includes(store.detail?.status ?? ''))
const scheduled = computed(() => store.detail?.status === 'scheduled')
const locked = computed(() => started.value || scheduled.value)
// Unsaved work on the page: the content editor's changes or a brief being
// rewritten. Leaving asks first (audit, group 2).
const unsaved = computed(
  () => store.contentDirty || (editingBrief.value && draftBrief.value !== (store.detail?.brief ?? '')),
)
// A guard of the page's own (it works wherever the page is rendered):
// leaving it, or opening another campaign, asks first.
const router = useRouter()
let removeGuard: () => void = () => {}
function beforeUnload(e: BeforeUnloadEvent) {
  if (!unsaved.value) return
  e.preventDefault()
  e.returnValue = '' // older browsers ask only when this is set (review B #16)
}
onMounted(() => {
  removeGuard = router.beforeEach((to, from) => {
    if (to.path === from.path || !unsaved.value) return true
    return window.confirm('Kaydedilmemiş değişiklikler var. Sayfadan çıkarsanız kaybolur. Çıkılsın mı?')
  })
  window.addEventListener('beforeunload', beforeUnload)
})
onBeforeUnmount(() => {
  removeGuard()
  window.removeEventListener('beforeunload', beforeUnload)
})

// The model is working on this campaign, here or in another tab.
const working = computed(
  () =>
    store.generating ||
    store.content.status === 'waiting' ||
    store.content.status === 'streaming' ||
    store.detail?.generation.in_progress === true,
)

const briefValid = computed(() => {
  const n = countRunes(trimSpace(draftBrief.value))
  return n >= 10 && n <= 2000
})

async function save(changes: CampaignChanges): Promise<boolean> {
  saving.value = true
  try {
    await store.patch(changes)
    saveError.value = null
    return true
  } catch (e) {
    saveError.value = toApiError(e)
    return false
  } finally {
    saving.value = false
  }
}

function startBrief() {
  draftBrief.value = store.detail?.brief ?? ''
  editingBrief.value = true
}

// The audience could not be read from the brief: open the brief where it is.
function editBriefFromError() {
  if (!editingBrief.value) startBrief()
  void nextTick(() => document.getElementById('brief')?.focus())
  document.getElementById('step-brief')?.scrollIntoView?.({ behavior: 'smooth', block: 'start' })
}

async function saveBrief() {
  if (await save({ brief: draftBrief.value })) editingBrief.value = false
}

async function saveLanguages(next: string[]) {
  languages.value = [...next]
  if (!(await save({ content_languages: next })) && store.detail) languages.value = [...(store.detail.content_languages ?? ['tr'])]
}

async function saveAB(next: boolean) {
  ab.value = next
  if (!(await save({ ab_test: next })) && store.detail) ab.value = store.detail.ab_test === true
}

async function saveChannels(next: ChannelName[]) {
  channels.value = [...next]
  if (!(await save({ channels: next })) && store.detail) channels.value = [...store.detail.channels]
}

// The banner's cancel: the same action as the approval panel's, so a person
// who wants to edit finds it where the lock is explained (D28, D29).
async function cancelPlan() {
  saving.value = true
  try {
    await store.unschedule()
    saveError.value = null
  } catch (e) {
    saveError.value = toApiError(e)
    if (saveError.value.status === 409) await store.refresh()
  } finally {
    saving.value = false
  }
}

async function reload() {
  saveError.value = null
  await store.load(props.id)
}
</script>

<template>
  <main class="page">
    <RouterLink
      to="/"
      class="crumb"
    >
      ← Kampanyalar
    </RouterLink>
    <ErrorBanner
      :error="store.error"
      retry
      @retry="reload"
      @reload="reload"
    />
    <p v-if="store.loading && !store.detail">
      Yükleniyor…
    </p>

    <template v-if="store.detail">
      <header class="head">
        <h1 data-test="campaign-title">
          {{ campaignTitle(store.detail.brief) }}
        </h1>
        <div class="meta">
          <StatusBadge :status="store.detail.status" />
          <span>{{ store.detail.channels.map((c) => channelLabels[c]).join(' + ') }}</span>
          <span class="num">Oluşturuldu {{ istanbulTime(store.detail.created_at) }}</span>
          <span class="version num">sürüm {{ store.detail.version }}</span>
        </div>
      </header>
      <div
        v-if="scheduled && store.detail.schedule"
        class="locked-note"
        data-test="scheduled-lock"
      >
        <span>
          Gönderim <strong>{{ istanbulTime(store.detail.schedule.send_at) }}</strong> (İstanbul saati) için planlandı.
          Düzenlemek için önce planı iptal edin.
        </span>
        <button
          type="button"
          :disabled="saving"
          data-test="banner-cancel-schedule"
          @click="cancelPlan"
        >
          Planı iptal et
        </button>
      </div>

      <StepRail :campaign="store.detail" />
      <CampaignSummary
        v-if="!started"
        class="next-narrow"
        compact
        :campaign="store.detail"
        :dirty="store.contentDirty"
        :working="working"
      />

      <ErrorBanner
        :error="saveError"
        :reload="saveError?.status === 409"
        @reload="reload"
      />

      <div
        class="work"
        :class="{ wide: started }"
      >
        <div class="col">
          <!-- D29: once the send has started the dashboard is the page; the
               setup folds into a summary that can be opened. -->
          <SendDashboard
            v-if="started"
            id="step-send"
            :key="store.detail.id"
          />
          <component
            :is="started ? 'details' : 'div'"
            class="setup"
            :class="{ folded: started }"
            :data-test="started ? 'setup' : undefined"
          >
            <summary v-if="started">
              <span class="setup-title">Kurulum</span>
              <span class="muted">Brief, kitle ve onaylanan içerik; gönderim başladığı için düzenlenemez.</span>
            </summary>
            <section
              id="step-brief"
              class="card"
            >
              <div class="card-head">
                <h2>Brief</h2>
                <span class="spacer" />
                <button
                  v-if="!editingBrief"
                  type="button"
                  class="quiet"
                  :disabled="saving || locked || working"
                  data-test="edit-brief"
                  @click="startBrief"
                >
                  Brief'i düzenle
                </button>
              </div>
              <template v-if="!editingBrief">
                <p
                  class="brief"
                  data-test="brief"
                >
                  {{ store.detail.brief }}
                </p>
              </template>
              <template v-else>
                <BriefEditor
                  v-model="draftBrief"
                  :disabled="saving"
                />
                <div class="actions">
                  <button
                    type="button"
                    class="primary"
                    :disabled="saving || !briefValid"
                    @click="saveBrief"
                  >
                    Kaydet
                  </button>
                  <button
                    type="button"
                    :disabled="saving"
                    @click="editingBrief = false"
                  >
                    Vazgeç
                  </button>
                </div>
              </template>
              <ChannelToggles
                v-model="channels"
                :disabled="saving || locked || working"
                @update:model-value="saveChannels"
              />
              <!-- The option waits for an unsaved edit (it would rebuild the
                   editor) and for a running generation (the change would
                   throw its paid result away). -->
              <LanguageToggle
                v-model="languages"
                :disabled="saving || locked || store.contentDirty || working"
                @update:model-value="saveLanguages"
              />
              <ABToggle
                v-model="ab"
                :disabled="saving || locked || store.contentDirty || working"
                @update:model-value="saveAB"
              />
              <p
                v-if="store.detail.cta_url"
                class="cta"
              >
                Kampanya bağlantısı: {{ store.detail.cta_url }}
              </p>
            </section>

            <SegmentPanel
              id="step-audience"
              :busy="saving || locked"
              @apply-channels="saveChannels"
              @edit-brief="editBriefFromError"
            />
            <ContentPanel
              id="step-content"
              :busy="saving || locked"
            />
            <LLMCallsPanel :key="`llm-${store.detail.id}`" />
          </component>
          <ApprovalPanel
            v-if="!started"
            id="step-approval"
            :busy="saving || working"
          />
        </div>
        <CampaignSummary
          v-if="!started"
          class="side"
          :campaign="store.detail"
          :dirty="store.contentDirty"
          :working="working"
        />
      </div>
    </template>
  </main>
</template>

<style scoped>
.head {
  display: grid;
  gap: 0.5rem;
}
.head h1 {
  margin: 0;
  font-size: 1.6rem;
  line-height: 1.25;
  letter-spacing: -0.015em;
  overflow-wrap: anywhere;
}
.meta {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 0.4rem 0.9rem;
  color: var(--muted);
  font-size: 0.88rem;
}
.locked-note {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 0.5rem 1rem;
  padding: 0.65rem 0.9rem;
  border-radius: 8px;
  background: var(--warn-soft);
  border: 1px solid var(--warn-line);
  color: var(--fg);
}
.work {
  display: grid;
  grid-template-columns: minmax(0, 1fr) 19rem;
  gap: 1.1rem;
  align-items: start;
}
.work.wide {
  grid-template-columns: minmax(0, 1fr);
}
.col,
.setup {
  display: grid;
  gap: 1rem;
  min-width: 0;
}
.side {
  position: sticky;
  top: 1rem;
}
p.next-narrow {
  display: none;
}
.setup.folded {
  background: var(--surface);
  border: 1px solid var(--line);
  border-radius: var(--radius);
  padding: 0.9rem 1.1rem;
}
.setup.folded[open] {
  background: var(--sunken);
}
.setup summary {
  cursor: pointer;
  display: flex;
  flex-wrap: wrap;
  gap: 0.3rem 0.8rem;
  align-items: baseline;
}
.setup-title {
  font-weight: 600;
}
.muted {
  color: var(--muted);
  font-size: 0.85rem;
}
.brief {
  margin: 0;
  white-space: pre-wrap;
  overflow-wrap: anywhere;
}
.actions {
  display: flex;
  flex-wrap: wrap;
  gap: 0.6rem;
}
.cta {
  margin: 0;
  color: var(--muted);
  overflow-wrap: anywhere;
}
@media (max-width: 960px) {
  .work {
    grid-template-columns: minmax(0, 1fr);
  }
  /* On a narrow screen the side column gives way to a one-line next step
     under the step rail; the funnel carries the reach. */
  .side {
    display: none;
  }
  p.next-narrow {
    display: flex;
  }
}
@media (max-width: 640px) {
  .head h1 {
    font-size: 1.3rem;
  }
}
</style>
