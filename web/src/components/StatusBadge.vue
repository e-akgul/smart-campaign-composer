<script setup lang="ts">
import type { CampaignStatus } from '../api/types'
import { statusLabels } from '../i18n/tr'

// The status as a coloured pill: the colour is the state's meaning (D29).
defineProps<{ status: CampaignStatus }>()
</script>

<template>
  <span
    class="status"
    :class="status"
  >
    {{ statusLabels[status] }}
  </span>
</template>

<style scoped>
.status {
  display: inline-flex;
  align-items: center;
  gap: 0.4rem;
  font-size: 0.78rem;
  font-weight: 600;
  padding: 0.18rem 0.6rem;
  border-radius: 999px;
  white-space: nowrap;
  background: var(--sunken);
  color: var(--muted);
}
.status::before {
  content: '';
  width: 7px;
  height: 7px;
  border-radius: 50%;
  background: currentColor;
}
.approved {
  background: var(--info-soft);
  color: var(--info);
}
.scheduled {
  background: var(--warn-soft);
  color: var(--warn);
}
.sending {
  background: var(--accent-soft);
  color: var(--accent);
}
.completed {
  background: var(--ok-soft);
  color: var(--ok);
}
.completed_with_failures {
  background: var(--bad-soft);
  color: var(--bad);
}
</style>
