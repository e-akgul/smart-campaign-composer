import { existsSync, mkdirSync, readFileSync, writeFileSync } from 'node:fs'

import { expect, test, type Page } from '@playwright/test'

// R57, R44, R20d: the sample brief from the new campaign page to a completed
// send, the way a person does it: the audience (192 SMS, 215 e-mail), the
// content streaming in, approval, the send with an api restart on the way,
// and the dashboard at "Tamamlandı". The mock LLM answers (no API key in
// tests). Every wait has a generous limit; the measured times are printed.

const sample =
  "Son 30 günde sepetine ürün ekleyip alışveriş yapmayan İstanbul'daki kullanıcılara %30 indirim hatırlatması gönder. Samimi ama kısa olsun."
const out = process.env.E2E_OUT ?? 'test-results'
const shots = process.env.SCREENSHOTS === '1' ? (process.env.SHOTS_DIR ?? 'shots') : ''

async function shot(page: Page, name: string): Promise<void> {
  if (!shots) return
  // From the top: the side column is sticky and would follow the scroll.
  await page.evaluate(() => window.scrollTo(0, 0))
  await page.screenshot({ path: `${shots}/${name}.png`, fullPage: true })
}

// The dashboard's total row: messages, waiting, in flight, to retry, sent,
// failed, skipped.
async function totals(page: Page) {
  const cells = await page.locator('[data-test="row-total"] td').allTextContents()
  const [total, pending, inFlight, retry, sent, failed, skipped] = cells.slice(1, 8).map((c) => Number(c.replace(/\D/g, '')))
  return { total, pending, inFlight, retry, sent, failed, skipped }
}

test('the sample brief goes from the new campaign page to a completed send', async ({ page }) => {
  // 1. A new campaign with the sample brief, both channels.
  await page.goto('/kampanyalar/yeni')
  await page.locator('#brief').fill(sample)
  await shot(page, '01-yeni-kampanya')
  await page.locator('[data-test="create"]').click()
  await expect(page).toHaveURL(/\/kampanyalar\/[0-9a-f-]{36}$/)
  const id = page.url().split('/').pop() ?? ''
  mkdirSync(out, { recursive: true })
  writeFileSync(`${out}/campaign-id`, id)

  // 2. The audience: the agreed rule's reach (Y2).
  await page.locator('[data-test="generate-segment"]').click()
  await expect(page.locator('[data-test="reach-sms"]')).toContainText('192 kişiye gidecek')
  await expect(page.locator('[data-test="reach-email"]')).toContainText('215 kişiye gidecek')
  await shot(page, '02-kitle')

  // 3. The content streams in pieces (R7b: at least 5 updates); then the
  //    validated result replaces the draft. The page counts the different
  //    SMS drafts it shows itself (a MutationObserver), so the count does
  //    not depend on how fast the test can look.
  await page.evaluate(() => {
    const seen = new Set<string>()
    ;(window as unknown as { __drafts: Set<string> }).__drafts = seen
    new MutationObserver(() => {
      const text = document.querySelector('[data-test="draft-sms_text"]')?.textContent ?? ''
      if (text !== '') seen.add(text)
    }).observe(document.body, { subtree: true, childList: true, characterData: true })
  })
  const started = Date.now()
  await page.locator('[data-test="generate-content"]').click()
  await expect(page.locator('[data-test="content-editor"]')).toBeVisible({ timeout: 90_000 })
  const drafts = await page.evaluate(() => (window as unknown as { __drafts: Set<string> }).__drafts.size)
  console.log(`content: ${drafts} different drafts while streaming, done in ${((Date.now() - started) / 1000).toFixed(1)} s`)
  expect(drafts).toBeGreaterThanOrEqual(5)
  await shot(page, '03-icerik')

  // 4. Approval: the sample brief raises no warning.
  await page.locator('[data-test="approve"]').click()
  await expect(page.locator('[data-test="open-send"]')).toBeEnabled()
  await shot(page, '04-onay')

  // 5. The send, with the api restarted while it runs (R20d): the dashboard
  //    loses its live stream, reconnects by itself once the api is back, and
  //    its numbers add up. scripts/e2e.sh restarts the api when this test
  //    asks (a marker file in the shared results directory) and answers with
  //    the campaign's status at the moment the api stopped, once the api is
  //    healthy again. (The browser's offline mode does not cut a stream that
  //    is already open.)
  await page.locator('[data-test="open-send"]').click()
  await page.locator('[data-test="confirm-send"]').click()
  const connection = page.locator('[data-test="connection"]')
  await expect(connection).toHaveText('Canlı')
  await expect(page.locator('[data-test="finished"]')).toHaveCount(0)
  writeFileSync(`${out}/restart-api`, '')
  await expect(connection).not.toHaveText('Canlı', { timeout: 60_000 })
  await expect
    .poll(() => existsSync(`${out}/api-restarted`) || existsSync(`${out}/api-restart-failed`), { timeout: 150_000, intervals: [100] })
    .toBe(true)
  expect(existsSync(`${out}/api-restart-failed`), 'the api did not come back (see the script output)').toBe(false)
  expect(readFileSync(`${out}/api-restarted`, 'utf8').replace(/\n$/, ''), 'the campaign was still sending when the api stopped').toBe('sending')
  const back = Date.now()
  await expect(connection).toHaveText('Canlı', { timeout: 30_000 })
  console.log(`dashboard live again ${((Date.now() - back) / 1000).toFixed(1)} s after the api was back (R20d: at most 5 s)`)
  const t = await totals(page)
  expect(t.pending + t.inFlight + t.retry + t.sent + t.failed + t.skipped).toBe(t.total)

  // 6. The end: completed, every message sent.
  await expect(page.locator('[data-test="finished"]')).toHaveText('Tamamlandı', { timeout: 180_000 })
  const end = await totals(page)
  expect(end).toEqual({ total: 407, pending: 0, inFlight: 0, retry: 0, sent: 407, failed: 0, skipped: 0 })
  await shot(page, '05-gonderim')

  // 7. The same pages on a phone-sized screen (README).
  if (shots) {
    await page.setViewportSize({ width: 390, height: 844 })
    await page.reload()
    await expect(page.locator('[data-test="finished"]')).toHaveText('Tamamlandı')
    await shot(page, '06-telefon-kampanya')
    await page.goto('/')
    await expect(page.locator(`a[href="/kampanyalar/${id}"]`)).toBeVisible()
    await shot(page, '07-telefon-liste')
  }
})
