<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'

import { watchCampaign, type LiveState } from '../api/live'
import type { ChannelName, Snapshot } from '../api/types'
import { channelLabels, excludedLabels, failureLabels, istanbulClockTime, setLabel, statusLabels } from '../i18n/tr'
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
      remember(s)
      if (store.detail && s.status !== store.detail.status) void store.refresh()
      // Nothing changes after the end: the stream is closed (audit, group 3).
      if (finished.value && !s.stale) stop()
    },
    (s) => {
      state.value = s
    },
  )
})
onBeforeUnmount(() => stop())

const rows = computed(() => (snap.value ? dashboardRows(snap.value) : []))
const fmt = new Intl.NumberFormat('tr-TR')

// D29: the requests per second of each channel over the last minute of
// snapshots, drawn against the limit. The history lives in the page only;
// a reload starts it again.
const span = 60
const history = ref<Record<ChannelName, number[]>>({ sms: [], email: [] })
function remember(s: Snapshot) {
  if (s.expanding || s.stale) return
  for (const ch of ['sms', 'email'] as const) {
    const c = s.channels[ch]
    if (!c) continue
    history.value[ch] = [...history.value[ch], c.requests_per_s].slice(-span)
  }
}
const chart = { w: 300, h: 72, top: 8 }
// The scale always holds the highest value seen: a rate above the limit is
// drawn where it is, not clipped to the top (review #14).
const scale = computed(() => Math.max(limit.value * 1.15, ...Object.values(history.value).flat().map((v) => v * 1.05), 1))
function y(v: number): number {
  return chart.h - (Math.min(v, scale.value) / scale.value) * (chart.h - chart.top)
}
function line(ch: ChannelName): string {
  const h = history.value[ch]
  if (!h.length) return ''
  const step = chart.w / (span - 1)
  const x0 = (span - h.length) * step
  return 'M' + h.map((v, i) => `${(x0 + i * step).toFixed(1)},${y(v).toFixed(1)}`).join(' L')
}
function area(ch: ChannelName): string {
  const l = line(ch)
  if (!l) return ''
  const n = history.value[ch].length
  const step = chart.w / (span - 1)
  return `${l} L${chart.w},${chart.h} L${((span - n) * step).toFixed(1)},${chart.h} Z`
}
const cards = computed(() =>
  (['sms', 'email'] as const).flatMap((ch) => {
    const c = snap.value?.channels[ch]
    if (!c) return []
    const done = c.sent + c.failed + c.skipped
    return [{ ch, c, percent: c.total ? Math.floor((done / c.total) * 100) : 0, peak: Math.max(0, ...history.value[ch]) }]
  }),
)
// D30: the counters of each text set, in set order.
const variantRows = computed(() => {
  const v = snap.value?.variants
  if (!v) return []
  const keys = ['tr', 'tr_b', 'en', 'en_b'].filter((k) => v[k])
  // The share of an arm within its language: A and B of Turkish add up to
  // 100, and so do A and B of English (R53).
  const langTotal = (k: string) => {
    const lang = k.replace(/_b$/, '')
    return (v[lang]?.total ?? 0) + (v[`${lang}_b`]?.total ?? 0)
  }
  return keys.map((k) => {
    const c = v[k]!
    const t = langTotal(k)
    return { key: k, label: setLabel(k, keys), c, share: t ? Math.round((c.total / t) * 100) : 0 }
  })
})
const share = (n: number) => `${snap.value?.totals.total ? (n / snap.value.totals.total) * 100 : 0}%`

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
// The server is connected but cannot read the database: the last numbers
// stay on screen and are not called live.
const connClass = computed(() => (state.value === 'live' && snap.value?.stale ? 'reconnecting' : state.value))
const connText = computed(() => {
  if (state.value === 'reconnecting') return 'Bağlantı koptu, yeniden bağlanıyor…'
  if (state.value === 'connecting') return 'Bağlanıyor…'
  return snap.value?.stale ? 'Sayılar şu an güncellenemiyor; son okunan durum gösteriliyor' : 'Canlı'
})
const finished = computed(() => snap.value?.status === 'completed' || snap.value?.status === 'completed_with_failures')
const throttled = computed(() => Object.values(snap.value?.channels ?? {}).reduce((n, c) => n + (c?.throttled ?? 0), 0))
const percent = computed(() => Math.floor((snap.value?.progress ?? 0) * 100))

function label(name: string): string {
  return name === 'total' ? 'Toplam' : (channelLabels[name] ?? name)
}

// The rates of a moment ago are not shown as the rates of now when the
// numbers cannot be updated (audit, group 3).
// After the end nothing is sent: the last window's rates are not the rates
// of now either (review B #2).
function rate(n: number): string {
  return snap.value?.stale || finished.value ? '—' : n.toFixed(1)
}
</script>

<template>
  <section
    class="dash"
    data-test="dashboard"
  >
    <div class="card hero">
      <div class="top">
        <div>
          <div class="eyebrow">
            Gönderildi
          </div>
          <div
            class="big num"
            data-test="sent-total"
          >
            {{ fmt.format(snap?.totals.sent ?? 0) }}
            <small>/ {{ fmt.format(snap?.totals.total ?? 0) }} mesaj</small>
          </div>
        </div>
        <div v-if="snap && !snap.expanding">
          <div class="eyebrow">
            İlerleme
          </div>
          <div class="mid num">
            %{{ percent }}
          </div>
        </div>
        <span class="spacer" />
        <span
          v-if="finished && snap"
          class="conn finished"
          :class="snap.status"
          data-test="finished"
        >{{ statusLabels[snap.status] }}</span>
        <span
          v-else
          class="conn"
          :class="connClass"
          data-test="connection"
        >
          {{ connText }}
        </span>
      </div>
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
        v-if="snap?.expanding"
        class="muted"
        data-test="expanding"
      >
        Mesajlar kuyruğa alınıyor…
      </p>
      <template v-if="snap && !snap.expanding">
        <div
          class="stack"
          aria-hidden="true"
        >
          <span
            class="sent"
            :style="{ width: share(snap.totals.sent) }"
          />
          <span
            class="skipped"
            :style="{ width: share(snap.totals.skipped) }"
          />
          <span
            class="retry"
            :style="{ width: share(snap.totals.retry) }"
          />
          <span
            class="failed"
            :style="{ width: share(snap.totals.failed) }"
          />
        </div>
        <progress
          class="sr"
          aria-label="Gönderim ilerlemesi"
          :value="snap.progress"
          max="1"
          data-test="progress"
        />
        <div class="legend">
          <span><i class="sent" />Gönderildi</span>
          <span><i class="skipped" />Atlandı</span>
          <span><i class="retry" />Tekrar denenecek</span>
          <span><i class="failed" />Başarısız</span>
          <span><i />Sırada</span>
        </div>
      </template>
    </div>

    <div
      v-if="snap && !snap.expanding"
      class="chans"
    >
      <section
        v-for="k in cards"
        :key="k.ch"
        class="card chan"
        :data-test="`channel-card-${k.ch}`"
      >
        <header>
          <span
            class="dot"
            :class="k.ch"
          />
          <h3>{{ channelLabels[k.ch] }}</h3>
          <span class="spacer" />
          <span class="muted num">%{{ k.percent }}</span>
        </header>
        <div class="tiles num">
          <div class="tile">
            <small>Gönderildi</small><strong>{{ fmt.format(k.c.sent) }}</strong>
          </div>
          <div class="tile">
            <small>Sırada</small><strong>{{ fmt.format(k.c.pending + k.c.in_flight) }}</strong>
          </div>
          <div class="tile warn">
            <small>Tekrar denenecek</small><strong>{{ fmt.format(k.c.retry) }}</strong>
          </div>
          <div class="tile bad">
            <small>Başarısız</small><strong>{{ fmt.format(k.c.failed) }}</strong>
          </div>
          <div
            class="tile"
            title="İzni gönderim sırasında kalkan ya da adresi geçersiz çıkan kişiler"
          >
            <small>Atlandı</small><strong data-test="card-skipped">{{ fmt.format(k.c.skipped) }}</strong>
          </div>
        </div>
        <svg
          class="spark"
          :viewBox="`0 0 ${chart.w} ${chart.h}`"
          preserveAspectRatio="none"
          role="img"
          :aria-label="`${channelLabels[k.ch]}: saniyelik istek, sınır ${limit}`"
        >
          <line
            x1="0"
            :x2="chart.w"
            :y1="y(limit)"
            :y2="y(limit)"
            class="limit"
            data-test="rate-limit"
          />
          <path
            :d="area(k.ch)"
            class="area"
            :class="k.ch"
          />
          <path
            :d="line(k.ch)"
            class="line"
            :class="k.ch"
            data-test="rate-line"
          />
        </svg>
        <p class="muted num">
          Şu an {{ rate(k.c.requests_per_s) }} istek/sn · tepe {{ rate(k.peak) }} · sınır {{ limit }}/sn
        </p>
      </section>
    </div>

    <!-- D30, R53: each text set counted on its own. -->
    <section
      v-if="snap && !snap.expanding && variantRows.length"
      class="card"
      data-test="variants"
    >
      <div class="card-head">
        <h2>Metin setleri</h2>
      </div>
      <div class="table-wrap">
        <table>
          <thead>
            <tr>
              <th>Set</th>
              <th>Toplam</th>
              <th>Gönderildi</th>
              <th>Başarısız</th>
              <th>Atlandı</th>
              <th>Dildeki pay</th>
            </tr>
          </thead>
          <tbody>
            <tr
              v-for="r in variantRows"
              :key="r.key"
            >
              <td>{{ r.label }}</td>
              <td>{{ fmt.format(r.c.total) }}</td>
              <td>{{ fmt.format(r.c.sent) }}</td>
              <td>{{ fmt.format(r.c.failed) }}</td>
              <td>{{ fmt.format(r.c.skipped) }}</td>
              <td>%{{ r.share }}</td>
            </tr>
          </tbody>
        </table>
      </div>
      <p
        v-if="variantRows.some((r) => r.key.endsWith('_b'))"
        class="muted"
        data-test="ab-note"
      >
        A/B testinde her kişi hep aynı kolda kalır; kollar her dilin kitlesini yaklaşık yarı yarıya böler. Kazanan seçilemez: sahte sağlayıcı açılma ya da tıklama verisi üretmiyor.
      </p>
    </section>

    <section
      v-if="snap && !snap.expanding"
      class="card"
    >
      <div class="card-head">
        <h2>Sorunlar</h2>
        <span class="muted">Sağlayıcının "yavaşla" diyerek geri çevirdiği istek: {{ fmt.format(throttled) }}; her biri bekleme süresinden sonra yeniden denenir.</span>
      </div>
      <div
        v-if="Object.keys(snap.failure_reasons).length"
        class="reasons"
        data-test="failure-reasons"
      >
        <span class="label">Başarısızlık nedenleri</span>
        <span
          v-for="(n, reason) in snap.failure_reasons"
          :key="reason"
          class="chip bad"
        >{{ failureLabels[reason] ?? reason }}: {{ n }}</span>
      </div>
      <div
        v-if="Object.keys(snap.skip_reasons).length"
        class="reasons"
        data-test="skip-reasons"
      >
        <span class="label">Atlananlar</span>
        <span
          v-for="(n, reason) in snap.skip_reasons"
          :key="reason"
          class="chip"
        >{{ excludedLabels[reason] ?? reason }}: {{ n }}</span>
      </div>
      <p
        v-if="!Object.keys(snap.failure_reasons).length && !Object.keys(snap.skip_reasons).length"
        class="muted"
      >
        Başarısız ya da atlanan mesaj yok.
      </p>
      <details class="table">
        <summary>Ayrıntılı tablo</summary>
        <div class="table-wrap">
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
          Hız sınırı: kanal başına saniyede {{ limit }} istek; tekrar denemeler de bu sınırdan pay alır.
        </p>
      </details>
    </section>
  </section>
</template>

<style scoped>
.dash {
  display: grid;
  gap: 1rem;
  min-width: 0;
}
.top {
  display: flex;
  flex-wrap: wrap;
  gap: 0.8rem 2rem;
  align-items: flex-end;
}
.spacer {
  flex: 1;
}
.big {
  font-size: 2.4rem;
  font-weight: 700;
  letter-spacing: -0.02em;
  line-height: 1.1;
}
.big small {
  font-size: 1rem;
  font-weight: 500;
  color: var(--muted);
  letter-spacing: 0;
}
.mid {
  font-size: 1.6rem;
  font-weight: 600;
  line-height: 1.1;
}
.conn {
  display: inline-flex;
  align-items: center;
  gap: 0.4rem;
  font-size: 0.85rem;
  font-weight: 600;
  color: var(--muted);
}
.conn::before {
  content: '';
  width: 8px;
  height: 8px;
  border-radius: 50%;
  background: currentColor;
}
.conn.live {
  color: var(--ok);
}
.conn.live::before {
  animation: pulse 1.6s infinite;
}
.conn.reconnecting {
  color: var(--warn);
}
@keyframes pulse {
  50% {
    opacity: 0.3;
  }
}
.stack {
  height: 14px;
  border-radius: 999px;
  overflow: hidden;
  display: flex;
  background: var(--sunken);
}
.stack span {
  height: 100%;
  transition: width 0.5s;
}
.sent {
  background: var(--ok);
}
.skipped {
  background: var(--muted);
}
.retry {
  background: var(--warn);
}
.failed {
  background: var(--bad);
}
.legend {
  display: flex;
  flex-wrap: wrap;
  gap: 0.3rem 1rem;
  font-size: 0.8rem;
  color: var(--muted);
}
.legend i {
  display: inline-block;
  width: 10px;
  height: 10px;
  border-radius: 3px;
  margin-right: 0.35rem;
  vertical-align: -1px;
}
.legend i:not([class]) {
  background: var(--sunken);
  border: 1px solid var(--line);
}
.sr {
  position: absolute;
  width: 1px;
  height: 1px;
  overflow: hidden;
  clip-path: inset(50%);
}
.conn.finished {
  color: var(--ok);
}
.conn.finished.completed_with_failures {
  color: var(--bad);
}
.chans {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(min(100%, 22rem), 1fr));
  gap: 1rem;
}
.chan header {
  display: flex;
  align-items: center;
  gap: 0.5rem;
}
.chan h3 {
  margin: 0;
  font-size: 1rem;
}
.dot {
  width: 10px;
  height: 10px;
  border-radius: 3px;
}
.dot.sms {
  background: var(--sms);
}
.dot.email {
  background: var(--email);
}
.tiles {
  display: grid;
  grid-template-columns: repeat(5, minmax(0, 1fr));
  gap: 0.5rem;
}
.tile {
  background: var(--sunken);
  border-radius: 8px;
  padding: 0.45rem 0.6rem;
  display: grid;
  min-width: 0;
}
.tile small {
  font-size: 0.72rem;
  color: var(--muted);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}
.tile strong {
  font-size: 1.1rem;
}
.tile.warn strong {
  color: var(--warn);
}
.tile.bad strong {
  color: var(--bad);
}
.spark {
  width: 100%;
  height: 72px;
  display: block;
}
.limit {
  stroke: var(--bad);
  stroke-dasharray: 4 4;
  stroke-width: 1;
  vector-effect: non-scaling-stroke;
}
.line {
  fill: none;
  stroke-width: 2;
  vector-effect: non-scaling-stroke;
}
.line.sms {
  stroke: var(--sms);
}
.line.email {
  stroke: var(--email);
}
.area {
  opacity: 0.15;
}
.area.sms {
  fill: var(--sms);
}
.area.email {
  fill: var(--email);
}
.reasons {
  display: flex;
  flex-wrap: wrap;
  gap: 0.4rem;
  align-items: center;
}
.label {
  font-size: 0.85rem;
  font-weight: 600;
  margin-right: 0.3rem;
}
.chip {
  font-size: 0.8rem;
  padding: 0.15rem 0.6rem;
  border-radius: 999px;
  background: var(--sunken);
  color: var(--muted);
}
.chip.bad {
  background: var(--bad-soft);
  color: var(--bad);
}
.table summary {
  cursor: pointer;
  color: var(--accent);
  font-size: 0.9rem;
}
.table-wrap {
  overflow-x: auto;
  margin: 0.6rem 0;
}
table {
  width: 100%;
  border-collapse: collapse;
  font-variant-numeric: tabular-nums;
  font-size: 0.85rem;
}
th,
td {
  border-bottom: 1px solid var(--line);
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
  background: var(--surface);
}
.total td {
  font-weight: 600;
}
p {
  margin: 0;
}
.muted {
  color: var(--muted);
  font-size: 0.85rem;
}
@media (max-width: 640px) {
  .tiles {
    grid-template-columns: repeat(3, minmax(0, 1fr));
  }
  .big {
    font-size: 1.9rem;
  }
}
</style>
