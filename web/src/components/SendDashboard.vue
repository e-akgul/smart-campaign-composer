<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'

import { watchCampaign, type LiveState } from '../api/live'
import type { Snapshot } from '../api/types'
import { channelLabels, excludedLabels, failureLabels, istanbulClockTime, statusLabels } from '../i18n/tr'
import { useCampaignStore } from '../stores/campaign'
import { dashboardRows } from '../stores/dashboard'
import { useMetaStore } from '../stores/meta'

// The live send (R20): every number comes from one snapshot, so the rows add
// up (R20c); the two rates sit next to the limit: requests per second count
// every provider request, retries included, which is what the limit governs;
// sent per second counts acceptances (D24). Right after the send the worker
// is still creating the messages: the counters wait for them (R14a). The
// connection comes back by itself (R20d).
const store = useCampaignStore()
const meta = useMetaStore()
const snap = ref<Snapshot | null>(null)
const state = ref<LiveState | 'connecting'>('connecting')
let stop: () => void = () => {}

onMounted(() => {
  const id = store.detail?.id
  if (!id) return
  stop = watchCampaign(
    id,
    (s) => {
      snap.value = s
      if (store.detail && s.status !== store.detail.status) void store.refresh()
    },
    (s) => {
      state.value = s
    },
  )
})
onBeforeUnmount(() => stop())

const rows = computed(() => (snap.value ? dashboardRows(snap.value) : []))

// D28: a scheduled send shows when it was planned and when it started; a
// start later than planned (the system was down) says by how much.
const planned = computed(() => {
  const plan = store.detail?.schedule
  const started = store.detail?.send_started_at
  if (!plan || !started) return null
  const late = Math.round((new Date(started).getTime() - new Date(plan.send_at).getTime()) / 60_000)
  return { at: istanbulClockTime(plan.send_at), started: istanbulClockTime(started), late }
})
const limit = computed(() => meta.meta?.send_rate_per_second ?? 90)
const finished = computed(() => snap.value?.status === 'completed' || snap.value?.status === 'completed_with_failures')
const throttled = computed(() => Object.values(snap.value?.channels ?? {}).reduce((n, c) => n + (c?.throttled ?? 0), 0))
const percent = computed(() => Math.floor((snap.value?.progress ?? 0) * 100))

function label(name: string): string {
  return name === 'total' ? 'Toplam' : (channelLabels[name] ?? name)
}

function rate(n: number): string {
  return n.toFixed(1)
}
</script>

<template>
  <section
    class="card"
    data-test="dashboard"
  >
    <h2>Gönderim</h2>
    <p
      v-if="planned"
      class="muted"
      data-test="schedule-delay"
    >
      Planlanan: {{ planned.at }} (İstanbul saati) · başladı: {{ planned.started }}
      <template v-if="planned.late >= 1">
        · {{ planned.late }} dk gecikme (sistem o sırada çalışmıyordu)
      </template>
    </p>
    <p
      class="muted"
      data-test="connection"
    >
      {{ state === 'live' ? 'Canlı' : state === 'reconnecting' ? 'Bağlantı koptu, yeniden bağlanıyor…' : 'Bağlanıyor…' }}
    </p>
    <template v-if="snap">
      <p
        v-if="snap.expanding"
        class="muted"
        data-test="expanding"
      >
        Mesajlar kuyruğa alınıyor…
      </p>
      <div
        v-if="!snap.expanding"
        class="progress"
      >
        <progress
          :value="snap.progress"
          max="1"
          data-test="progress"
        />
        <span>%{{ percent }}</span>
      </div>
      <div
        v-if="!snap.expanding"
        class="table-wrap"
      >
        <table>
          <thead>
            <tr>
              <th>Kanal</th>
              <th>Toplam</th>
              <th>Kuyrukta</th>
              <th>İşleniyor</th>
              <th>Tekrar denenecek</th>
              <th>Gönderildi</th>
              <th>Başarısız</th>
              <th>Atlandı</th>
              <th>İstek/sn</th>
              <th>Gönderildi/sn</th>
            </tr>
          </thead>
          <tbody>
            <tr
              v-for="r in rows"
              :key="r.name"
              :class="{ total: r.name === 'total' }"
              :data-test="`row-${r.name}`"
            >
              <td>{{ label(r.name) }}</td>
              <td>{{ r.total }}</td>
              <td>{{ r.pending }}</td>
              <td>{{ r.inFlight }}</td>
              <td>{{ r.retry }}</td>
              <td>{{ r.sent }}</td>
              <td>{{ r.failed }}</td>
              <td>{{ r.skipped }}</td>
              <td>{{ rate(r.requestsPerSecond) }}</td>
              <td>{{ rate(r.sentPerSecond) }}</td>
            </tr>
          </tbody>
        </table>
      </div>
      <p class="muted">
        Hız sınırı: kanal başına saniyede {{ limit }} istek; tekrar denemeler de bu sınırdan pay alır. Sağlayıcının 429
        ile geri çevirdiği istek: {{ throttled }} (her biri bekleme süresinden sonra yeniden denenir).
      </p>
      <div
        v-if="Object.keys(snap.failure_reasons).length"
        data-test="failure-reasons"
      >
        <h4>Başarısızlık nedenleri</h4>
        <ul>
          <li
            v-for="(n, reason) in snap.failure_reasons"
            :key="reason"
          >
            {{ failureLabels[reason] ?? reason }}: {{ n }}
          </li>
        </ul>
      </div>
      <div
        v-if="Object.keys(snap.skip_reasons).length"
        data-test="skip-reasons"
      >
        <h4>Atlananlar</h4>
        <ul>
          <li
            v-for="(n, reason) in snap.skip_reasons"
            :key="reason"
          >
            {{ excludedLabels[reason] ?? reason }}: {{ n }}
          </li>
        </ul>
      </div>
      <p
        v-if="finished"
        class="finished"
        data-test="finished"
      >
        {{ statusLabels[snap.status] }}
      </p>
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
  gap: 0.7rem;
}
.card h2 {
  margin: 0;
  font-size: 1.1rem;
}
.progress {
  display: flex;
  align-items: center;
  gap: 0.6rem;
}
progress {
  flex: 1;
  height: 0.9rem;
}
.table-wrap {
  overflow-x: auto;
}
table {
  width: 100%;
  border-collapse: collapse;
  font-variant-numeric: tabular-nums;
  font-size: 0.85rem;
}
th,
td {
  border-bottom: 1px solid #e4e7eb;
  padding: 0.3rem 0.35rem;
  text-align: right;
}
th {
  vertical-align: bottom;
}
th:first-child,
td:first-child {
  text-align: left;
  /* The channel stays in view when a narrow screen scrolls the table. */
  position: sticky;
  left: 0;
  background: #fff;
}
.total td {
  font-weight: 600;
}
h4 {
  margin: 0.2rem 0;
}
ul,
p {
  margin: 0;
}
.muted {
  color: #616e7c;
  font-size: 0.85rem;
}
.finished {
  font-weight: 600;
}
</style>
