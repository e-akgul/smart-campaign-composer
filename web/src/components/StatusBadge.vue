<script setup lang="ts">
import type { CampaignStatus } from '../api/types'
import { statusLabels } from '../i18n/tr'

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
  display: inline-block;
  font-size: 0.8rem;
  padding: 0.15rem 0.55rem;
  border-radius: 999px;
  background: #e4e7eb;
  color: #323f4b;
}
.approved {
  background: #e3f8ff;
  color: #035388;
}
.scheduled {
  background: #eae2f8;
  color: #44056e;
}
.sending {
  background: #fffbea;
  color: #8d2b0b;
}
.completed {
  background: #e3f9e5;
  color: #05400a;
}
.completed_with_failures {
  background: #ffe3e3;
  color: #610316;
}
</style>
