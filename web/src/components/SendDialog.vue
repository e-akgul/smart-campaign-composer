<script setup lang="ts">
import { computed, nextTick, ref } from 'vue'

import { toApiError, type ApiError } from '../api/client'
import type { ChannelName } from '../api/types'
import { channelLabels, istanbulShortTime } from '../i18n/tr'
import { useCampaignStore } from '../stores/campaign'
import { useMetaStore } from '../stores/meta'
import ErrorBanner from './ErrorBanner.vue'

// Approve and send are separate (Y17): "Gönder" asks once more, with the
// number of people per approved channel; the send cannot be undone.
const props = withDefaults(defineProps<{ busy?: boolean }>(), { busy: false })
const store = useCampaignStore()
const open = ref(false)
const sending = ref(false)
const error = ref<ApiError | null>(null)

const rows = computed(() => {
  const d = store.detail
  const counts = d?.segment?.counts
  const channels: ChannelName[] = d?.approval?.channels ?? d?.channels ?? []
  return channels.map((ch) => ({ ch, n: counts ? counts[ch].reachable : 0 }))
})

const meta = useMetaStore()
const asOf = computed(() => (store.detail?.segment ? istanbulShortTime(store.detail.segment.counts.as_of) : ''))
const fmt = new Intl.NumberFormat('tr-TR')
const total = computed(() => rows.value.reduce((n, r) => n + r.n, 0))
// Channels go out side by side at the rate limit, so the longest channel
// sets the time; retries can add to it.
const duration = computed(() => {
  const rate = meta.meta?.send_rate_per_second ?? 90
  const s = Math.ceil(Math.max(0, ...rows.value.map((r) => r.n)) / rate)
  return s < 60 ? `yaklaşık ${Math.max(1, s)} sn` : `yaklaşık ${Math.ceil(s / 60)} dk`
})

// The confirm button takes the focus when the question opens, so a keyboard
// user is not left on the disabled "Gönder" (review #13).
const confirmButton = ref<HTMLButtonElement | null>(null)
async function ask() {
  open.value = true
  await nextTick()
  confirmButton.value?.focus()
}

// A 409 (changed in another tab, nobody left, a plan made meanwhile): the
// send is not repeated; the campaign is read as it is now.
async function reloadCampaign() {
  error.value = null
  open.value = false
  await store.refresh()
}

async function send() {
  sending.value = true
  try {
    await store.send()
    error.value = null
    open.value = false
  } catch (e) {
    error.value = toApiError(e)
  } finally {
    sending.value = false
  }
}
</script>

<template>
  <div class="send">
    <button
      type="button"
      class="primary"
      :disabled="props.busy || sending || open"
      data-test="open-send"
      @click="ask"
    >
      Şimdi gönder
    </button>
    <div
      v-if="open"
      class="dialog"
      data-test="send-dialog"
    >
      <p><strong>Gönderim başlasın mı?</strong> {{ asOf ? `${asOf} sayımına göre` : 'Kitle sayımına göre' }}:</p>
      <ul>
        <li
          v-for="r in rows"
          :key="r.ch"
        >
          {{ channelLabels[r.ch] }}: {{ fmt.format(r.n) }} kişi
        </li>
      </ul>
      <p class="num">
        Toplam {{ fmt.format(total) }} mesaj; {{ duration }} sürer.
      </p>
      <p
        v-if="store.detail?.ab_test"
        data-test="send-ab"
      >
        A/B testi açık: her dildeki kitle ikiye bölünür, her kişi hep aynı metni alır.
      </p>
      <p class="muted">
        Gönderim başlayınca geri alınamaz ve kampanya düzenlenemez. İzni o ana kadar kalkan kişiler atlanır.
      </p>
      <ErrorBanner
        :error="error"
        :retry="error?.status !== 409"
        :reload="error?.status === 409"
        @retry="send"
        @reload="reloadCampaign"
      />
      <div class="actions">
        <button
          ref="confirmButton"
          type="button"
          class="primary"
          :disabled="props.busy || sending || error?.status === 409"
          data-test="confirm-send"
          @click="send"
        >
          Gönderimi başlat
        </button>
        <button
          type="button"
          :disabled="sending"
          @click="open = false"
        >
          Vazgeç
        </button>
      </div>
    </div>
  </div>
</template>

<style scoped>
.send {
  display: grid;
  gap: 0.6rem;
  justify-items: start;
}
.dialog {
  justify-self: stretch;
}
.dialog {
  border: 1px solid var(--info-line);
  background: var(--info-soft);
  border-radius: 6px;
  padding: 0.7rem 0.9rem;
  display: grid;
  gap: 0.4rem;
}
.dialog p,
.dialog ul {
  margin: 0;
}
.actions {
  display: flex;
  flex-wrap: wrap;
  gap: 0.6rem;
}
.muted {
  color: var(--muted);
  font-size: 0.85rem;
}
</style>
