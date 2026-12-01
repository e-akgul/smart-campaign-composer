<script setup lang="ts">
import { computed, ref, watch } from 'vue'

import { toApiError, type ApiError } from '../api/client'
import type { ChannelName } from '../api/types'
import ApprovalPanel from '../components/ApprovalPanel.vue'
import BriefEditor from '../components/BriefEditor.vue'
import ChannelToggles from '../components/ChannelToggles.vue'
import ContentPanel from '../components/ContentPanel.vue'
import ErrorBanner from '../components/ErrorBanner.vue'
import LLMCallsPanel from '../components/LLMCallsPanel.vue'
import SegmentPanel from '../components/SegmentPanel.vue'
import SendDashboard from '../components/SendDashboard.vue'
import StatusBadge from '../components/StatusBadge.vue'
import { useCampaignStore, type CampaignChanges } from '../stores/campaign'
import { useMetaStore } from '../stores/meta'
import { countRunes, trimSpace } from '../text/count'

const props = defineProps<{ id: string }>()
const store = useCampaignStore()
const meta = useMetaStore()
void meta.load()

// The URL is the source of truth: a reload restores the campaign (R1).
watch(
  () => props.id,
  (id) => store.load(id),
  { immediate: true },
)

const saving = ref(false)
const saveError = ref<ApiError | null>(null)
const editingBrief = ref(false)
const draftBrief = ref('')
const channels = ref<ChannelName[]>([])
watch(
  () => store.detail,
  (d) => {
    if (d) channels.value = [...d.channels]
  },
  { immediate: true },
)

// From the send on the campaign cannot be edited (R13b, S8).
// A started send is final; a planned one waits for its moment and is not
// edited until the plan is cancelled (D28).
const started = computed(() => ['sending', 'completed', 'completed_with_failures'].includes(store.detail?.status ?? ''))
const scheduled = computed(() => store.detail?.status === 'scheduled')
const locked = computed(() => started.value || scheduled.value)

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

async function saveBrief() {
  if (await save({ brief: draftBrief.value })) editingBrief.value = false
}

async function saveChannels(next: ChannelName[]) {
  channels.value = [...next]
  if (!(await save({ channels: next })) && store.detail) channels.value = [...store.detail.channels]
}

async function reload() {
  saveError.value = null
  await store.load(props.id)
}
</script>

<template>
  <main class="page">
    <RouterLink to="/">
      ← Kampanyalar
    </RouterLink>
    <ErrorBanner
      :error="store.error"
      retry
      @retry="reload"
    />
    <p v-if="store.loading && !store.detail">
      Yükleniyor…
    </p>

    <template v-if="store.detail">
      <div class="title">
        <h1>Kampanya</h1>
        <StatusBadge :status="store.detail.status" />
        <span class="version">sürüm {{ store.detail.version }}</span>
      </div>
      <p
        v-if="scheduled"
        class="locked-note"
        data-test="scheduled-lock"
      >
        Kampanya planlandı; düzenlemek için önce planı iptal edin.
      </p>

      <ErrorBanner
        :error="saveError"
        :retry="saveError?.code === 'VERSION_CONFLICT'"
        @retry="reload"
      />

      <section class="card">
        <h2>Brief</h2>
        <template v-if="!editingBrief">
          <p
            class="brief"
            data-test="brief"
          >
            {{ store.detail.brief }}
          </p>
          <div>
            <button
              type="button"
              :disabled="saving || locked"
              data-test="edit-brief"
              @click="startBrief"
            >
              Brief'i düzenle
            </button>
          </div>
        </template>
        <template v-else>
          <BriefEditor
            v-model="draftBrief"
            :disabled="saving"
          />
          <div class="actions">
            <button
              type="button"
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
          :disabled="saving || locked"
          @update:model-value="saveChannels"
        />
        <p
          v-if="store.detail.cta_url"
          class="cta"
        >
          Kampanya bağlantısı: {{ store.detail.cta_url }}
        </p>
      </section>

      <SegmentPanel
        :busy="saving || locked"
        @apply-channels="saveChannels"
      />
      <ContentPanel :busy="saving || locked" />
      <LLMCallsPanel :key="`llm-${store.detail.id}`" />
      <ApprovalPanel
        v-if="!started"
        :busy="saving"
      />
      <SendDashboard
        v-if="started"
        :key="store.detail.id"
      />
    </template>
  </main>
</template>

<style scoped>
.title {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 0.8rem;
}
.locked-note {
  margin: 0.4rem 0 0;
  color: #44056e;
}
.version {
  color: #7b8794;
  font-size: 0.85rem;
}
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
  color: #52606d;
  overflow-wrap: anywhere;
}
</style>
