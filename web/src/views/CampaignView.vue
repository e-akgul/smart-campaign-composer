<script setup lang="ts">
import { computed, ref, watch } from 'vue'

import { toApiError, type ApiError } from '../api/client'
import type { ChannelName } from '../api/types'
import AudienceCounts from '../components/AudienceCounts.vue'
import BriefEditor from '../components/BriefEditor.vue'
import ChannelToggles from '../components/ChannelToggles.vue'
import ErrorBanner from '../components/ErrorBanner.vue'
import RuleList from '../components/RuleList.vue'
import StatusBadge from '../components/StatusBadge.vue'
import { useCampaignStore, type CampaignChanges } from '../stores/campaign'
import { useMetaStore } from '../stores/meta'
import { countRunes } from '../text/count'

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

const briefValid = computed(() => {
  const n = countRunes(draftBrief.value.trim())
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
              :disabled="saving"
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
          :disabled="saving"
          @update:model-value="saveChannels"
        />
        <p
          v-if="store.detail.cta_url"
          class="cta"
        >
          Kampanya bağlantısı: {{ store.detail.cta_url }}
        </p>
      </section>

      <section class="card">
        <h2>Kitle</h2>
        <template v-if="store.detail.segment">
          <RuleList
            :rule="store.detail.segment.rule"
            :cities="meta.meta?.cities ?? []"
          />
          <AudienceCounts
            :counts="store.detail.segment.counts"
            :channels="store.detail.channels"
          />
        </template>
        <p
          v-else
          data-test="no-segment"
        >
          Bu kampanyanın kitle kuralı henüz yok.
        </p>
      </section>
    </template>
  </main>
</template>

<style scoped>
.title {
  display: flex;
  align-items: center;
  gap: 0.8rem;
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
  gap: 0.6rem;
}
.cta {
  margin: 0;
  color: #52606d;
  overflow-wrap: anywhere;
}
</style>
