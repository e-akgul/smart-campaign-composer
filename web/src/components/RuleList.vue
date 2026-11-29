<script setup lang="ts">
import type { City, Rule } from '../api/types'
import { conditionText } from '../i18n/tr'

// The rule as Turkish lines, built from the validated rule itself, never from
// the model's free text (R5a).
defineProps<{ rule: Rule; cities: City[] }>()
</script>

<template>
  <ul
    class="rule"
    data-test="rule"
  >
    <li
      v-for="(c, i) in rule.conditions"
      :key="i"
    >
      {{ conditionText(c, cities) }}
    </li>
  </ul>
</template>

<style scoped>
.rule {
  margin: 0;
  padding-left: 1.2rem;
  display: grid;
  gap: 0.25rem;
}
</style>
