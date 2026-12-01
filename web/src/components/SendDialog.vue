<script setup lang="ts">
import { computed, ref } from 'vue'

import { toApiError, type ApiError } from '../api/client'
import type { ChannelName } from '../api/types'
import { channelLabels } from '../i18n/tr'
import { useCampaignStore } from '../stores/campaign'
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
      :disabled="props.busy || sending || open"
      data-test="open-send"
      @click="open = true"
    >
      Gönder
    </button>
    <div
      v-if="open"
      class="dialog"
      data-test="send-dialog"
    >
      <p>Gönderilecek mesajlar (kitle sayımına göre):</p>
      <ul>
        <li
          v-for="r in rows"
          :key="r.ch"
        >
          {{ channelLabels[r.ch] }}: {{ r.n }} kişi
        </li>
      </ul>
      <p class="muted">
        Gönderim başlayınca kampanya düzenlenemez. İzni o ana kadar kalkan kişiler atlanır.
      </p>
      <ErrorBanner
        :error="error"
        retry
        @retry="send"
      />
      <div class="actions">
        <button
          type="button"
          :disabled="sending"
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
}
.dialog {
  border: 1px solid #c3dafe;
  background: #f0f4ff;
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
  color: #616e7c;
  font-size: 0.85rem;
}
</style>
