<script setup lang="ts">
// The page behind the unsubscribe link of every e-mail (R9e, D15). In this
// demo it only says so: no consent changes here (a real opt-out is a bonus).
defineProps<{ token: string }>()
</script>

<template>
  <main class="page">
    <h1>Abonelikten çıkma</h1>
    <p>
      Bu bağlantı her e-postanın sonuna sistem tarafından eklenir. Bu bir demo uygulamasıdır; bu sayfada izin kaydı
      değiştirilmez.
    </p>
  </main>
</template>
