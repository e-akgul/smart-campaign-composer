<script setup lang="ts">
import ProviderBadge from './components/ProviderBadge.vue'
</script>

<template>
  <header class="top">
    <RouterLink
      to="/"
      class="brand"
    >
      Smart Campaign Composer
    </RouterLink>
    <ProviderBadge />
  </header>
  <RouterView />
</template>

<style>
body {
  margin: 0;
  font-family: system-ui, -apple-system, 'Segoe UI', sans-serif;
  color: #1f2933;
  background: #f7f8fa;
}

.top {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 0.8rem 1.2rem;
  background: #fff;
  border-bottom: 1px solid #e4e7eb;
}

.brand {
  font-weight: 700;
  color: #1f2933;
  text-decoration: none;
}

.page {
  max-width: 48rem;
  margin: 2rem auto 4rem;
  padding: 0 1rem;
}

button,
.button {
  font: inherit;
  padding: 0.45rem 0.9rem;
  border-radius: 6px;
  border: 1px solid #3e4c59;
  background: #3e4c59;
  color: #fff;
  cursor: pointer;
  text-decoration: none;
}

button:disabled {
  opacity: 0.5;
  cursor: not-allowed;
}
</style>
