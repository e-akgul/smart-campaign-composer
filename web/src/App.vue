<script setup lang="ts">
import { onMounted } from 'vue'

import ErrorBanner from './components/ErrorBanner.vue'
import ProviderBadge from './components/ProviderBadge.vue'
import { useMetaStore } from './stores/meta'

// The server facts (limits, cities, the LLM provider) load once; when they
// cannot, the page says so and offers a retry (R39a).
const metaStore = useMetaStore()
onMounted(() => {
  void metaStore.load()
})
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
  <div
    v-if="metaStore.error"
    class="meta-error"
    data-test="meta-error"
  >
    <ErrorBanner
      :error="metaStore.error"
      retry
      @retry="metaStore.load()"
    />
  </div>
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
  gap: 0.6rem;
  padding: 0.8rem 1.2rem;
  background: #fff;
  border-bottom: 1px solid #e4e7eb;
}

.meta-error {
  max-width: 60rem;
  margin: 1rem auto 0;
  padding: 0 1rem;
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
  white-space: nowrap;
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
