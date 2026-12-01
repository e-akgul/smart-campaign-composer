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
      <span
        class="logo"
        aria-hidden="true"
      />
      <span><span class="long">Smart </span>Campaign Composer</span>
    </RouterLink>
    <nav class="nav">
      <RouterLink to="/">
        Kampanyalar
      </RouterLink>
      <RouterLink to="/kampanyalar/yeni">
        Yeni kampanya
      </RouterLink>
    </nav>
    <span class="spacer" />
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
.top {
  display: flex;
  align-items: center;
  gap: 0.6rem 1.2rem;
  padding: 0.7rem 1.2rem;
  background: var(--surface);
  border-bottom: 1px solid var(--line);
}

.top .spacer {
  flex: 1;
}

.brand {
  display: inline-flex;
  align-items: center;
  gap: 0.5rem;
  font-weight: 700;
  letter-spacing: -0.01em;
  color: var(--fg);
  text-decoration: none;
  white-space: nowrap;
}

.logo {
  width: 22px;
  height: 22px;
  border-radius: 6px;
  background: var(--accent);
  position: relative;
}

.logo::after {
  content: '';
  position: absolute;
  inset: 6px 5px;
  border: 2px solid var(--accent-ink);
  border-top-width: 5px;
  border-radius: 2px;
}

.nav {
  display: flex;
  gap: 0.2rem;
}

.nav a {
  color: var(--muted);
  text-decoration: none;
  padding: 0.35rem 0.6rem;
  border-radius: 6px;
  font-size: 0.9rem;
}

.nav a.router-link-exact-active {
  color: var(--fg);
  background: var(--sunken);
}

.meta-error {
  max-width: 72rem;
  margin: 1rem auto 0;
  padding: 0 1rem;
}

@media (max-width: 640px) {
  .nav {
    display: none;
  }
  .top {
    padding-inline: 1rem;
  }
}
@media (max-width: 420px) {
  .long {
    display: none;
  }
}
</style>
