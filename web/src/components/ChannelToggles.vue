<script setup lang="ts">
import type { ChannelName } from '../api/types'
import { channelLabels } from '../i18n/tr'

withDefaults(defineProps<{ disabled?: boolean }>(), { disabled: false })
const channels = defineModel<ChannelName[]>({ required: true })
const all: ChannelName[] = ['sms', 'email']

function toggle(name: ChannelName, on: boolean) {
  const next = on ? [...channels.value, name] : channels.value.filter((c) => c !== name)
  channels.value = all.filter((c) => next.includes(c))
}
</script>

<template>
  <fieldset class="channels">
    <legend>Kanallar</legend>
    <label
      v-for="name in all"
      :key="name"
    >
      <input
        type="checkbox"
        :checked="channels.includes(name)"
        :disabled="disabled || (channels.length === 1 && channels.includes(name))"
        :data-test="`channel-${name}`"
        @change="toggle(name, ($event.target as HTMLInputElement).checked)"
      >
      {{ channelLabels[name] }}
    </label>
  </fieldset>
</template>

<style scoped>
.channels {
  border: none;
  padding: 0;
  margin: 0;
  display: flex;
  gap: 1.2rem;
  align-items: center;
}
legend {
  font-weight: 600;
  margin-bottom: 0.35rem;
}
</style>
