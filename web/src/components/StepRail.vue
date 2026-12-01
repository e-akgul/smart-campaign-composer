<script setup lang="ts">
import { computed } from 'vue'

import type { CampaignDetail } from '../api/types'
import { istanbulShortTime } from '../i18n/tr'

// Where the campaign is (D29): Brief → Kitle → İçerik → Onay → Gönderim.
// A step is done, the one to work on, open or locked; each links to its
// panel. Derived from the campaign alone, so it is never out of date.
const props = defineProps<{ campaign: CampaignDetail }>()

type State = 'done' | 'now' | 'open' | 'locked'
interface Step {
  key: string
  label: string
  note: string
  state: State
  /** The panel it links to; none when that panel is not on the page. */
  target: string | null
}

const fmt = new Intl.NumberFormat('tr-TR')

const steps = computed<Step[]>(() => {
  const c = props.campaign
  const started = ['sending', 'completed', 'completed_with_failures'].includes(c.status)
  const approved = c.status === 'approved' || c.status === 'scheduled' || started
  const reach = c.segment
    ? c.channels.map((ch) => `${fmt.format(c.segment?.counts[ch].reachable ?? 0)} ${ch === 'sms' ? 'SMS' : 'e-posta'}`).join(' · ')
    : 'Henüz çıkarılmadı'
  const warnings = c.readiness?.warnings.length ?? 0
  const done = { brief: true, audience: c.segment != null, content: c.content != null, approval: approved, send: c.status.startsWith('completed') }
  const order = ['brief', 'audience', 'content', 'approval', 'send'] as const
  const current = order.find((k) => !done[k]) ?? 'send'
  const notes: Record<(typeof order)[number], string> = {
    brief: `${[...c.brief].length} karakter`,
    audience: reach,
    content: c.content ? 'Hazır' : c.segment ? 'Sırada' : 'Kitleden sonra',
    approval: approved
      ? c.status === 'scheduled' ? 'Planlandı' : 'Onaylandı'
      : warnings ? `${warnings} uyarı kabul bekliyor` : 'Sırada',
    send: started
      ? c.status === 'sending' ? 'Sürüyor' : 'Bitti'
      : c.status === 'scheduled' && c.schedule ? `Plan: ${istanbulShortTime(c.schedule.send_at)}` : 'Onaydan sonra',
  }
  const labels = { brief: 'Brief', audience: 'Kitle', content: 'İçerik', approval: 'Onay', send: 'Gönderim' }
  return order.map((k) => ({
    key: k,
    label: labels[k],
    note: notes[k],
    state: k === current && !(k === 'send' && done.send) ? 'now' : done[k] ? 'done' : k === 'send' && !approved ? 'locked' : 'open',
    // Before the send there is no dashboard; after it, no approval panel.
    target: (k === 'send' && !started) || (k === 'approval' && started) ? null : `#step-${k}`,
  }))
})
</script>

<template>
  <nav
    class="steps"
    aria-label="Kampanya adımları"
    data-test="steps"
  >
    <component
      :is="s.target ? 'a' : 'span'"
      v-for="(s, i) in steps"
      :key="s.key"
      :href="s.target ?? undefined"
      class="step"
      :class="s.state"
      :aria-current="s.state === 'now' ? 'step' : undefined"
      :data-test="`step-${s.key}`"
    >
      <span
        class="n"
        aria-hidden="true"
      >{{ s.state === 'done' ? '✓' : i + 1 }}</span>
      <span class="t">
        <strong>{{ s.label }}</strong>
        <small class="num">{{ s.note }}</small>
      </span>
    </component>
  </nav>
</template>

<style scoped>
.steps {
  display: grid;
  grid-template-columns: repeat(5, minmax(0, 1fr));
  background: var(--surface);
  border: 1px solid var(--line);
  border-radius: var(--radius);
  overflow: hidden;
}
.step {
  display: flex;
  gap: 0.6rem;
  align-items: center;
  padding: 0.7rem 0.85rem;
  border-right: 1px solid var(--line);
  color: var(--muted);
  text-decoration: none;
  min-width: 0;
}
a.step:hover {
  background: var(--sunken);
}
.step:last-child {
  border-right: 0;
}
.n {
  flex: none;
  width: 24px;
  height: 24px;
  border-radius: 50%;
  display: grid;
  place-items: center;
  font-size: 0.75rem;
  font-weight: 700;
  background: var(--sunken);
}
.t {
  display: grid;
  min-width: 0;
}
.t strong {
  color: var(--fg);
  font-size: 0.9rem;
}
.t small {
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
  font-size: 0.75rem;
}
.done .n {
  background: var(--ok);
  color: var(--surface);
}
.now {
  background: var(--accent-soft);
  box-shadow: inset 0 -3px 0 var(--accent);
}
.now .n {
  background: var(--accent);
  color: var(--accent-ink);
}
.locked {
  opacity: 0.55;
}
@media (max-width: 640px) {
  .step {
    flex-direction: column;
    gap: 0.25rem;
    padding: 0.55rem 0.2rem;
    text-align: center;
  }
  .t small {
    display: none;
  }
  .t strong {
    font-size: 0.75rem;
  }
}
</style>
