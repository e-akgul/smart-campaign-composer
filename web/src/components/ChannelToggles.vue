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
      class="chip"
      :class="{ on: channels.includes(name), off: disabled }"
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
  flex-wrap: wrap;
  gap: 0.5rem;
  align-items: center;
}
legend {
  font-weight: 600;
  margin-bottom: 0.4rem;
  padding: 0;
}
.chip {
  display: inline-flex;
  align-items: center;
  gap: 0.45rem;
  padding: 0.4rem 0.8rem;
  border: 1px solid var(--line-strong);
  border-radius: 8px;
  background: var(--surface);
  cursor: pointer;
  font-size: 0.9rem;
}
.chip.on {
  border-color: var(--accent);
  background: var(--accent-soft);
}
.chip.off {
  cursor: default;
  opacity: 0.7;
}
</style>
