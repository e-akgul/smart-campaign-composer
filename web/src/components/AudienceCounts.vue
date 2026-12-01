<script setup lang="ts">
import type { ChannelName, Counts } from '../api/types'
import { channelLabels, excludedLabels } from '../i18n/tr'

// How many people a channel reaches and why the others are excluded (R4a),
// as a funnel (D29): all users → matching the rule → reachable per channel.
const props = defineProps<{ counts: Counts; channels: ChannelName[] }>()
const reasons = ['no_consent', 'invalid_contact', 'duplicate_address'] as const
const fmt = new Intl.NumberFormat('tr-TR')
// A bar is at least visible; the number beside it is the fact.
const width = (n: number) => `${Math.max(n > 0 ? 1.5 : 0, (n / Math.max(1, props.counts.total_users)) * 100)}%`
</script>

<template>
  <div class="counts">
    <div
      class="funnel"
      data-test="funnel"
    >
      <div class="row">
        <span>Bütün kullanıcılar</span>
        <span class="track"><span :style="{ width: width(counts.total_users) }" /></span>
        <span class="v num">{{ fmt.format(counts.total_users) }}</span>
      </div>
      <div class="row">
        <span>Kurala uyan</span>
        <span class="track"><span :style="{ width: width(counts.matched) }" /></span>
        <span class="v num">{{ fmt.format(counts.matched) }}</span>
      </div>
      <div
        v-for="ch in channels"
        :key="ch"
        class="row"
        :class="ch"
        :data-test="`reach-${ch}`"
      >
        <span>{{ channelLabels[ch] }}</span>
        <span class="track"><span :style="{ width: width(counts[ch].reachable) }" /></span>
        <span
          class="v num"
          aria-hidden="true"
        >{{ fmt.format(counts[ch].reachable) }}</span>
        <span class="sr">{{ channelLabels[ch] }}: {{ fmt.format(counts[ch].reachable) }} kişiye gidecek</span>
        <span class="why num">
          <template
            v-for="(r, i) in reasons"
            :key="r"
          >{{ i ? ' · ' : 'Gitmeyenler: ' }}{{ excludedLabels[r] }}: {{ fmt.format(counts[ch].excluded[r]) }}</template>
        </span>
      </div>
    </div>
  </div>
</template>

<style scoped>
.counts {
  display: grid;
  gap: 0.7rem;
}
.funnel {
  display: grid;
  gap: 0.55rem;
}
.row {
  display: grid;
  grid-template-columns: 9.5rem minmax(0, 1fr) 4.5rem;
  gap: 0.75rem;
  align-items: center;
  font-size: 0.9rem;
  position: relative;
}
.track {
  height: 12px;
  background: var(--sunken);
  border-radius: 999px;
  overflow: hidden;
}
.track span {
  display: block;
  height: 100%;
  border-radius: 999px;
  background: var(--line-strong);
}
.sms .track span {
  background: var(--sms);
}
.email .track span {
  background: var(--email);
}
.v {
  text-align: right;
  font-weight: 600;
}
/* The sentence for screen readers and for the page's text. */
.sr {
  position: absolute;
  width: 1px;
  height: 1px;
  overflow: hidden;
  clip-path: inset(50%);
  white-space: nowrap;
}
.why {
  grid-column: 2 / -1;
  font-size: 0.78rem;
  color: var(--muted);
  margin-top: -0.3rem;
}
@media (max-width: 640px) {
  .row {
    grid-template-columns: 6.5rem minmax(0, 1fr) 3.5rem;
    gap: 0.5rem;
    font-size: 0.82rem;
  }
}
</style>
