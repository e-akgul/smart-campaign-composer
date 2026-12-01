<script setup lang="ts">
import { onMounted, ref } from 'vue'

import { request, toApiError, type ApiError } from '../api/client'
import type { CampaignSummary } from '../api/types'
import ErrorBanner from '../components/ErrorBanner.vue'
import StatusBadge from '../components/StatusBadge.vue'
import { channelLabels, istanbulTime } from '../i18n/tr'

interface Page {
  items: CampaignSummary[]
  next_cursor: string
}

const items = ref<CampaignSummary[]>([])
const next = ref('')
const loading = ref(false)
const error = ref<ApiError | null>(null)

// Times are shown in Europe/Istanbul (Y23).
const format = new Intl.DateTimeFormat('tr-TR', { dateStyle: 'short', timeStyle: 'short', timeZone: 'Europe/Istanbul' })

async function load(more = false) {
  loading.value = true
  try {
    const q = more && next.value ? `?cursor=${encodeURIComponent(next.value)}` : ''
    const page = (await request<Page>(`/api/campaigns${q}`)).data
    items.value = more ? [...items.value, ...page.items] : page.items
    next.value = page.next_cursor
    error.value = null
  } catch (e) {
    error.value = toApiError(e)
  } finally {
    loading.value = false
  }
}

onMounted(() => load())
</script>

<template>
  <main class="page">
    <div class="title">
      <h1>Kampanyalar</h1>
      <RouterLink
        class="button"
        to="/kampanyalar/yeni"
      >
        Yeni kampanya
      </RouterLink>
    </div>

    <ErrorBanner
      :error="error"
      retry
      @retry="load()"
    />
    <p v-if="loading && !items.length">
      Yükleniyor…
    </p>
    <p
      v-else-if="!error && !items.length"
      data-test="empty"
    >
      Henüz kampanya yok. İlk kampanyanızı oluşturun.
    </p>

    <ul
      v-if="items.length"
      class="list"
    >
      <li
        v-for="c in items"
        :key="c.id"
      >
        <RouterLink
          :to="`/kampanyalar/${c.id}`"
          class="brief"
          data-test="campaign"
        >
          {{ c.brief_excerpt }}
        </RouterLink>
        <div class="meta">
          <StatusBadge :status="c.status" />
          <span>{{ c.channels.map((ch) => channelLabels[ch]).join(' + ') }}</span>
          <span
            v-if="c.status === 'scheduled' && c.send_at"
            data-test="list-send-at"
          >gönderim {{ istanbulTime(c.send_at) }}</span>
          <span v-else>{{ format.format(new Date(c.updated_at)) }}</span>
        </div>
      </li>
    </ul>
    <button
      v-if="next"
      type="button"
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
.list {
  list-style: none;
  padding: 0;
  display: grid;
  gap: 0.75rem;
}
.list li {
  background: #fff;
  border: 1px solid #e4e7eb;
  border-radius: 8px;
  padding: 0.8rem 1rem;
}
.brief {
  color: #1f2933;
  text-decoration: none;
  font-weight: 500;
  white-space: pre-wrap;
  overflow-wrap: anywhere;
}
.meta {
  display: flex;
  flex-wrap: wrap;
  gap: 0.3rem 0.8rem;
  align-items: center;
  font-size: 0.85rem;
  color: #616e7c;
  margin-top: 0.4rem;
}
/* Each item stays whole; a narrow card puts the next one on a new line. */
.meta > * {
  white-space: nowrap;
}
</style>
