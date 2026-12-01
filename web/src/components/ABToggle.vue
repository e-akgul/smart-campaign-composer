<script setup lang="ts">
// A/B test (D30, R53): a second text set per language; each language's
// recipients are split in two, each person always in the same arm.
withDefaults(defineProps<{ disabled?: boolean }>(), { disabled: false })
const ab = defineModel<boolean>({ required: true })
</script>

<template>
  <label
    class="opt"
    :class="{ on: ab, off: disabled }"
  >
    <input
      type="checkbox"
      :checked="ab"
      :disabled="disabled"
      data-test="ab-test"
      @change="ab = ($event.target as HTMLInputElement).checked"
    >
    <span>
      <strong>A/B testi: her dilde iki metin</strong>
      <small>Model aynı teklifi iki farklı biçimde yazar; kitle ikiye bölünür ve dashboard iki kolu ayrı sayar.</small>
    </span>
  </label>
</template>

<style scoped>
.opt {
  display: flex;
  gap: 0.6rem;
  align-items: flex-start;
  padding: 0.55rem 0.8rem;
  border: 1px solid var(--line-strong);
  border-radius: 8px;
  cursor: pointer;
  max-width: 34rem;
}
.opt.on {
  border-color: var(--accent);
  background: var(--accent-soft);
}
.opt.off {
  cursor: default;
  opacity: 0.7;
}
.opt input {
  margin-top: 0.2rem;
}
.opt span {
  display: grid;
  gap: 0.1rem;
}
.opt strong {
  font-size: 0.9rem;
  font-weight: 600;
}
.opt small {
  color: var(--muted);
  font-size: 0.8rem;
}
</style>
