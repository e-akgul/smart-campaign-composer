import vue from '@vitejs/plugin-vue'
import { defineConfig } from 'vitest/config'

export default defineConfig({
  plugins: [vue()],
  test: {
    environment: 'jsdom',
    // D32: a test that asserts nothing passes whatever happens.
    setupFiles: ['src/__tests__/setup.ts'],
  },
})
