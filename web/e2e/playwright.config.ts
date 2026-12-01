import { defineConfig, devices } from '@playwright/test'

// The browser test (R57, D27) runs inside the web container's network
// namespace and reaches nginx on 127.0.0.1:8080, like a browser on the
// published port; the request gate is unchanged. Timeouts are generous: CI
// runners are about three times slower than a laptop, and the test must not
// turn red by chance (the measured times are printed instead).
export default defineConfig({
  testDir: '.',
  testMatch: '*.e2e.ts',
  outputDir: process.env.E2E_OUT ? `${process.env.E2E_OUT}/results` : 'test-results',
  timeout: 480_000, // more than the waits below added up
  expect: { timeout: 30_000 },
  fullyParallel: false,
  workers: 1,
  retries: 0,
  reporter: [['list']],
  use: {
    baseURL: process.env.E2E_BASE_URL ?? 'http://127.0.0.1:8080',
    trace: 'retain-on-failure',
    screenshot: 'only-on-failure',
    locale: 'tr-TR',
    timezoneId: 'Europe/Istanbul',
  },
  projects: [{ name: 'chromium', use: { ...devices['Desktop Chrome'], viewport: { width: 1280, height: 900 } } }],
})
