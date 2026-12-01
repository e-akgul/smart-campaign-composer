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
    role="list"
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
/* Each condition as a chip (D29); role="list" keeps it a list for
   screen readers that drop it with list-style: none. */
.rule {
  list-style: none;
  margin: 0;
  padding: 0;
  display: flex;
  flex-wrap: wrap;
  gap: 0.45rem;
}
.rule li {
  background: var(--sunken);
  border: 1px solid var(--line);
  border-radius: 8px;
  padding: 0.3rem 0.65rem;
  font-size: 0.9rem;
  overflow-wrap: anywhere;
}
</style>
