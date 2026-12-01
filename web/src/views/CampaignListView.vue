<script setup lang="ts">
import { onMounted, ref } from 'vue'

import { request, toApiError, type ApiError } from '../api/client'
import type { CampaignStatus, CampaignSummary } from '../api/types'
import ErrorBanner from '../components/ErrorBanner.vue'
import StatusBadge from '../components/StatusBadge.vue'
import { channelLabels, istanbulShortTime, istanbulTime, statusLabels } from '../i18n/tr'
import { briefRest, campaignTitle } from '../text/title'

interface Page {
  items: CampaignSummary[]
  next_cursor: string
}

const items = ref<CampaignSummary[]>([])
// D29: the status filter is applied by the server, so every page of a
// filter holds only that status.
const filters: (CampaignStatus | '')[] = ['', 'draft', 'approved', 'scheduled', 'sending', 'completed', 'completed_with_failures']
const status = ref<CampaignStatus | ''>('')
const next = ref('')
const loading = ref(false)
const error = ref<ApiError | null>(null)

// Only the answer of the last request is shown: a slow answer of an earlier
// filter or page never lands under the filter picked since (review #1).
let seq = 0

function pick(s: CampaignStatus | '') {
  if (status.value === s) return
  status.value = s
  items.value = []
  next.value = ''
  error.value = null
  void load()
}

async function load(more = false) {
  const mine = ++seq
  loading.value = true
  try {
    const params = new URLSearchParams()
    if (status.value) params.set('status', status.value)
    if (more && next.value) params.set('cursor', next.value)
    const q = params.toString()
    const page = (await request<Page>(`/api/campaigns${q ? `?${q}` : ''}`)).data
    if (mine !== seq) return
    items.value = more ? [...items.value, ...page.items] : page.items
    next.value = page.next_cursor
    error.value = null
  } catch (e) {
    if (mine !== seq) return
    error.value = toApiError(e)
  } finally {
    if (mine === seq) loading.value = false
  }
}

onMounted(() => load())
</script>

<template>
  <main class="page">
    <div class="title">
      <h1>Kampanyalar</h1>
      <RouterLink
        class="button primary"
        to="/kampanyalar/yeni"
      >
        + Yeni kampanya
      </RouterLink>
    </div>

    <div
      class="filters"
      role="group"
      aria-label="Duruma göre süz"
    >
      <button
        v-for="f in filters"
        :key="f || 'all'"
        type="button"
        :aria-pressed="status === f ? 'true' : 'false'"
        :data-test="`filter-${f || 'all'}`"
        @click="pick(f)"
      >
        {{ f ? statusLabels[f] : 'Hepsi' }}
      </button>
    </div>

    <ErrorBanner
      :error="error"
      retry
      @retry="load()"
    />
    <p
      v-if="loading && !items.length"
      class="status-line"
    >
      <span
        class="spinner"
        aria-hidden="true"
      />Kampanyalar yükleniyor…
    </p>
    <div
      v-else-if="!error && !items.length"
      class="empty"
      data-test="empty"
    >
      <template v-if="status">
        Bu durumda kampanya yok.
      </template>
      <template v-else>
        Henüz kampanya yok. İlk kampanyanızı oluşturun: brief'i yazın, kitleyi ve metni model çıkarsın.
      </template>
    </div>

    <ul
      v-if="items.length"
      class="list"
      role="list"
    >
      <li
        v-for="c in items"
        :key="c.id"
      >
        <RouterLink
          :to="`/kampanyalar/${c.id}`"
          class="item"
          data-test="campaign"
        >
          <span class="text">
            <span class="name">{{ campaignTitle(c.brief_excerpt) }}</span>
            <span
              v-if="briefRest(c.brief_excerpt)"
              class="detail"
              data-test="campaign-detail"
            >{{ briefRest(c.brief_excerpt) }}</span>
          </span>
          <span class="state"><StatusBadge :status="c.status" /></span>
          <span class="channels">{{ c.channels.map((ch) => channelLabels[ch]).join(' + ') }}</span>
          <span
            v-if="c.status === 'scheduled' && c.send_at"
            class="when num"
            data-test="list-send-at"
          >gönderim {{ istanbulTime(c.send_at) }}</span>
          <span
            v-else
            class="when num"
            :title="`Oluşturuldu ${istanbulTime(c.created_at)}`"
          >{{ istanbulShortTime(c.created_at) }}</span>
        </RouterLink>
      </li>
    </ul>
    <button
      v-if="next"
      type="button"
      class="more"
      :disabled="loading"
      @click="load(true)"
    >
      Daha fazla göster
    </button>
  </main>
</template>

<style scoped>
.title {
  display: flex;
  flex-wrap: wrap;
  gap: 0.6rem;
  justify-content: space-between;
  align-items: center;
}
.title h1 {
  margin: 0;
  font-size: 1.6rem;
}
.filters {
  display: flex;
  flex-wrap: wrap;
  gap: 0.4rem;
}
.filters button {
  font-weight: 500;
  font-size: 0.82rem;
  border-radius: 999px;
  padding: 0.3rem 0.8rem;
}
.filters button[aria-pressed='true'] {
  background: var(--fg);
  border-color: var(--fg);
  color: var(--bg);
}
.empty {
  background: var(--surface);
  border: 1px dashed var(--line-strong);
  border-radius: var(--radius);
  padding: 1.5rem;
  color: var(--muted);
  text-align: center;
}
.list {
  list-style: none;
  margin: 0;
  padding: 0;
  background: var(--surface);
  border: 1px solid var(--line);
  border-radius: var(--radius);
  overflow: hidden;
}
.list li + li {
  border-top: 1px solid var(--line);
}
.item {
  display: grid;
  grid-template-columns: minmax(0, 1fr) 11.5rem 7.5rem 11rem;
  gap: 0.4rem 1rem;
  align-items: center;
  padding: 0.8rem 1.1rem;
  color: var(--fg);
  text-decoration: none;
}
.item:hover {
  background: var(--sunken);
}
.text {
  display: grid;
  min-width: 0;
}
.name {
  font-weight: 600;
  overflow-wrap: anywhere;
}
.detail {
  color: var(--muted);
  font-size: 0.85rem;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}
.channels,
.when {
  font-size: 0.85rem;
  color: var(--muted);
  white-space: nowrap;
}
.when {
  text-align: right;
}
.more {
  justify-self: center;
}
@media (max-width: 860px) {
  .item {
    grid-template-columns: minmax(0, 1fr) auto;
  }
  .channels {
    display: none;
  }
  .when {
    grid-column: 2;
  }
}
@media (max-width: 700px) {
  /* One row of filters that scrolls sideways instead of three lines. */
  .filters {
    flex-wrap: nowrap;
    overflow-x: auto;
    scrollbar-width: none;
  }
  .filters button {
    flex: none;
  }
  .item {
    grid-template-columns: auto minmax(0, 1fr);
  }
  .text {
    grid-column: 1 / -1;
  }
  .when {
    grid-column: auto;
    text-align: left;
  }
}
</style>
