<script setup lang="ts">
// Content per user language (D30, R54): Turkish always; English on request,
// for the recipients whose language is English. The others still get the
// Turkish text.
withDefaults(defineProps<{ disabled?: boolean }>(), { disabled: false })
const languages = defineModel<string[]>({ required: true })

function toggle(on: boolean) {
  languages.value = on ? ['tr', 'en'] : ['tr']
}
</script>

<template>
  <label
    class="lang"
    :class="{ on: languages.includes('en'), off: disabled }"
  >
    <input
      type="checkbox"
      :checked="languages.includes('en')"
      :disabled="disabled"
      data-test="language-en"
      @change="toggle(($event.target as HTMLInputElement).checked)"
    >
    <span>
      <strong>İngilizce konuşanlara İngilizce metin gönder</strong>
      <small>Model İngilizce bir metin de yazar; dili İngilizce olan alıcılar onu, diğerleri Türkçesini alır.</small>
    </span>
  </label>
</template>

<style scoped>
.lang {
  display: flex;
  gap: 0.6rem;
  align-items: flex-start;
  padding: 0.55rem 0.8rem;
  border: 1px solid var(--line-strong);
  border-radius: 8px;
  cursor: pointer;
  max-width: 34rem;
}
.lang.on {
  border-color: var(--accent);
  background: var(--accent-soft);
}
.lang.off {
  cursor: default;
  opacity: 0.7;
}
.lang input {
  margin-top: 0.2rem;
}
.lang span {
  display: grid;
  gap: 0.1rem;
}
.lang strong {
  font-size: 0.9rem;
  font-weight: 600;
}
.lang small {
  color: var(--muted);
  font-size: 0.8rem;
}
</style>
