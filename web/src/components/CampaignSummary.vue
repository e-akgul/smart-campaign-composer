<script setup lang="ts">
import { computed } from 'vue'

import type { CampaignDetail } from '../api/types'
import { channelLabels, istanbulShortTime, istanbulTime, setKeys, setLabel } from '../i18n/tr'

// The side column (D29): what goes out (reach per channel, total messages),
// where the campaign stands and the one thing to do next, as a link to the
// step that does it. It only reads the campaign; every action stays in its
// step.
// compact: only the next step, for a narrow screen where the column is
// hidden (under the step rail).
const props = withDefaults(defineProps<{ campaign: CampaignDetail; dirty: boolean; working?: boolean; compact?: boolean }>(), {
  working: false,
  compact: false,
})
const fmt = new Intl.NumberFormat('tr-TR')

const channels = computed(() => props.campaign.approval?.channels ?? props.campaign.channels)
const reach = computed(() =>
  channels.value.map((ch) => ({ ch, n: props.campaign.segment?.counts[ch].reachable ?? null })),
)
const total = computed(() => reach.value.reduce((n, r) => n + (r.n ?? 0), 0))
const blockers = computed(() => (props.campaign.readiness?.blockers ?? []).map((b) => b.code))
const warnings = computed(() => props.campaign.readiness?.warnings.length ?? 0)

type Check = { text: string; state: 'ok' | 'todo' | 'warn' }
const checks = computed<Check[]>(() => {
  const c = props.campaign
  const list: Check[] = [
    { text: c.segment ? 'Kitle çıkarıldı' : 'Kitle henüz çıkarılmadı', state: c.segment ? 'ok' : 'todo' },
  ]
  if (c.segment && blockers.value.includes('AUDIENCE_EMPTY')) list.push({ text: 'Kitlede ulaşılabilecek kimse yok', state: 'warn' })
  list.push({ text: c.content ? 'İçerik hazır' : 'İçerik henüz yok', state: c.content ? 'ok' : 'todo' })
  if (c.content && blockers.value.includes('CONTENT_SETS_INCOMPLETE')) {
    const missing = ((c.readiness?.blockers.find((b) => b.code === 'CONTENT_SETS_INCOMPLETE')?.params?.missing as string[] | undefined) ?? [])
    const keys = setKeys(c.content_languages, c.ab_test)
    list.push({ text: `Eksik metin: ${missing.map((k) => setLabel(k, keys)).join(', ')}`, state: 'warn' })
  }
  if (c.content && blockers.value.includes('CONTENT_INVALID')) list.push({ text: 'Bir metin sınırı aşıyor', state: 'warn' })
  if (props.dirty) list.push({ text: 'Kaydedilmemiş değişiklik var', state: 'warn' })
  if (warnings.value) list.push({ text: `${warnings.value} uyarı onayda tek tek kabul edilmeli`, state: 'warn' })
  return list
})

// The next step: a short instruction and the panel that does it.
const next = computed<{ text: string; target: string; ready: boolean }>(() => {
  const c = props.campaign
  if (c.status === 'scheduled') return { text: 'Planı görün ya da iptal edin', target: '#step-approval', ready: true }
  if (c.status === 'approved') return { text: 'Gönderin ya da ileri bir saate planlayın', target: '#step-approval', ready: true }
  if (props.working || blockers.value.includes('GENERATION_IN_PROGRESS')) return { text: 'Model çalışıyor; bitmesini bekleyin', target: '#step-content', ready: false }
  if (!c.segment) return { text: 'Kitleyi çıkar', target: '#step-audience', ready: true }
  if (blockers.value.includes('AUDIENCE_EMPTY')) return { text: 'Kitleyi genişletin: kimseye gitmiyor', target: '#step-audience', ready: true }
  if (!c.content) return { text: 'İçeriği üret ya da yaz', target: '#step-content', ready: true }
  if (props.dirty) return { text: 'İçerikteki değişiklikleri kaydedin', target: '#step-content', ready: true }
  if (blockers.value.includes('CONTENT_SETS_INCOMPLETE')) return { text: 'Eksik metni yazın ya da içeriği yeniden üretin', target: '#step-content', ready: true }
  if (blockers.value.length) return { text: 'Metni sınırların içine getirin', target: '#step-content', ready: true }
  if (warnings.value) return { text: `Onayla: önce ${warnings.value} uyarıyı kabul edin`, target: '#step-approval', ready: true }
  return { text: 'Onayla', target: '#step-approval', ready: true }
})
</script>

<template>
  <p
    v-if="compact"
    class="compact"
    data-test="next-step-compact"
  >
    <span class="eyebrow-in">Sıradaki adım</span>
    <a
      v-if="next.ready"
      :href="next.target"
    >{{ next.text }}</a>
    <span v-else>{{ next.text }}</span>
  </p>
  <aside
    v-else
    class="summary"
    data-test="summary"
  >
    <section class="box">
      <h3>Gidecek olan</h3>
      <dl class="kv num">
        <template
          v-for="r in reach"
          :key="r.ch"
        >
          <dt>{{ channelLabels[r.ch] }}</dt>
          <dd>{{ r.n === null ? '—' : `${fmt.format(r.n)} kişi` }}</dd>
        </template>
        <dt>Toplam mesaj</dt>
        <dd>{{ campaign.segment ? fmt.format(total) : '—' }}</dd>
      </dl>
      <p
        v-if="campaign.segment"
        class="muted"
        :title="istanbulTime(campaign.segment.counts.as_of)"
      >
        {{ istanbulShortTime(campaign.segment.counts.as_of) }} itibarıyla. Kesin kitle gönderim anında belirlenir.
      </p>
      <p
        v-else
        class="muted"
      >
        Kitle çıkarılınca kanal başına kaç kişiye gideceği burada görünür.
      </p>
    </section>

    <section class="box">
      <h3>Durum</h3>
      <ul
        v-if="campaign.status === 'draft'"
        class="checks"
        role="list"
        data-test="summary-blockers"
      >
        <li
          v-for="c in checks"
          :key="c.text"
          :class="c.state"
        >
          {{ c.text }}
        </li>
      </ul>
      <p
        v-else-if="campaign.status === 'scheduled' && campaign.schedule"
        class="muted"
      >
        Onaylandı ve {{ istanbulTime(campaign.schedule.send_at) }} (İstanbul saati) için planlandı. Plan iptal edilene kadar düzenlenemez.
      </p>
      <p
        v-else
        class="muted"
      >
        Onaylandı: metin ve kitle kuralı kilitli. Bir düzenleme onayı kaldırır.
      </p>
      <a
        v-if="next.ready"
        class="button primary next"
        :href="next.target"
        data-test="next-step"
      >
        <span class="eyebrow-in">Sıradaki adım</span>
        {{ next.text }}
      </a>
      <p
        v-else
        class="next waiting"
        role="status"
        data-test="next-step"
      >
        <span class="eyebrow-in">Sıradaki adım</span>
        {{ next.text }}
      </p>
    </section>
  </aside>
</template>

<style scoped>
.summary {
  display: grid;
  gap: 0.9rem;
  align-content: start;
}
.box {
  background: var(--surface);
  border: 1px solid var(--line);
  border-radius: var(--radius);
  padding: 1rem;
  display: grid;
  gap: 0.7rem;
}
h3 {
  margin: 0;
  font-size: 0.95rem;
}
.kv {
  display: grid;
  grid-template-columns: 1fr auto;
  gap: 0.35rem 0.8rem;
  margin: 0;
  font-size: 0.9rem;
}
dt {
  color: var(--muted);
}
dd {
  margin: 0;
  font-weight: 600;
  text-align: right;
}
.muted {
  margin: 0;
  color: var(--muted);
  font-size: 0.8rem;
}
.checks {
  list-style: none;
  margin: 0;
  padding: 0;
  display: grid;
  gap: 0.45rem;
  font-size: 0.88rem;
}
.checks li {
  display: flex;
  gap: 0.5rem;
  align-items: flex-start;
}
.checks li::before {
  flex: none;
  width: 18px;
  height: 18px;
  border-radius: 50%;
  display: grid;
  place-items: center;
  font-size: 0.7rem;
  font-weight: 700;
  margin-top: 1px;
}
.ok::before {
  content: '✓';
  background: var(--ok-soft);
  color: var(--ok);
}
.todo::before {
  content: '';
  background: var(--sunken);
  border: 1.5px solid var(--line-strong);
}
.warn::before {
  content: '!';
  background: var(--warn-soft);
  color: var(--warn);
}
.next {
  display: grid;
  justify-items: start;
  gap: 0.1rem;
  white-space: normal;
  text-align: left;
  line-height: 1.3;
}
.eyebrow-in {
  font-size: 0.7rem;
  font-weight: 600;
  text-transform: uppercase;
  letter-spacing: 0.06em;
  opacity: 0.8;
}
.next.waiting {
  margin: 0;
  padding: 0.5rem 0.95rem;
  border-radius: 8px;
  background: var(--sunken);
  color: var(--muted);
  font-weight: 600;
  font-size: 0.9rem;
}
.compact {
  margin: 0;
  display: flex;
  flex-wrap: wrap;
  align-items: baseline;
  gap: 0.2rem 0.6rem;
  padding: 0.55rem 0.8rem;
  border-radius: 8px;
  background: var(--accent-soft);
  font-weight: 600;
}
.compact .eyebrow-in {
  color: var(--accent);
}
.compact a {
  color: var(--fg);
}
</style>
