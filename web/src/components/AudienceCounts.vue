<script setup lang="ts">
import type { ChannelName, Counts } from '../api/types'
import { channelLabels, excludedLabels } from '../i18n/tr'

// How many people a channel reaches and why the others are excluded (R4a).
defineProps<{ counts: Counts; channels: ChannelName[] }>()
const reasons = ['no_consent', 'invalid_contact', 'duplicate_address'] as const
</script>

<template>
  <div class="counts">
    <p class="matched">
      Kurala uyan: <strong>{{ counts.matched }}</strong> kişi (toplam {{ counts.total_users }})
    </p>
    <div
      v-for="ch in channels"
      :key="ch"
      class="channel"
      :data-test="`reach-${ch}`"
    >
      <h4>{{ channelLabels[ch] }}: {{ counts[ch].reachable }} kişiye gidecek</h4>
      <ul>
        <li
          v-for="r in reasons"
          :key="r"
        >
          {{ excludedLabels[r] }}: {{ counts[ch].excluded[r] }}
        </li>
      </ul>
    </div>
  </div>
</template>

<style scoped>
.counts {
  display: grid;
  gap: 0.6rem;
}
.matched {
  margin: 0;
}
.channel h4 {
  margin: 0 0 0.2rem;
}
.channel ul {
  margin: 0;
  padding-left: 1.2rem;
  color: #52606d;
  font-size: 0.9rem;
}
</style>
