import { flushPromises, mount } from '@vue/test-utils'
import { createPinia } from 'pinia'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { createMemoryHistory } from 'vue-router'

import { createAppRouter } from '../router'
import CampaignListView from '../views/CampaignListView.vue'
import CampaignView from '../views/CampaignView.vue'
import { meta } from './helpers'

// Scheduled send (D28): an approved campaign is planned for a later moment,
// shown in Istanbul time, cancelled until then, not edited while planned.

beforeEach(() => {
  // 2 December 2026, 10:00 in Istanbul (07:00 UTC).
  vi.useFakeTimers({ toFake: ['Date'] })
  vi.setSystemTime(new Date('2026-12-02T07:00:00Z'))
})
afterEach(() => {
  vi.useRealTimers()
  vi.unstubAllGlobals()
})

interface Sent {
  method: string
  url: string
  headers: Record<string, string>
  body: unknown
}
type Reply = { status: number; body: unknown }

function stub(routes: Record<string, Reply[]>): Sent[] {
  const sent: Sent[] = []
  vi.stubGlobal('fetch', async (url: string, init: RequestInit = {}) => {
    const method = init.method ?? 'GET'
    sent.push({ method, url, headers: (init.headers ?? {}) as Record<string, string>, body: init.body ? JSON.parse(String(init.body)) : null })
    const q = routes[`${method} ${url.split('?')[0]}`]
    const r = (q && (q.length > 1 ? q.shift() : q[0])) ?? { status: 404, body: { error: { code: 'NOT_FOUND', message: 'x' } } }
    return new Response(JSON.stringify(r.body), { status: r.status, headers: { ETag: '"3"' } })
  })
  return sent
}
const ok = (body: unknown) => ({ status: 200, body })

const id = '11111111-2222-4333-8444-555555555555'
const segment = {
  id: 's1', seq: 1, source: 'human',
  rule: { status: 'ok', reason: '', unmapped: [], channel_hint: 'none', conditions: [{ field: 'city', op: 'in', values: ['istanbul'] }] },
  counts: {
    as_of: '2026-12-02T06:00:00Z', total_users: 5000, matched: 291,
    sms: { reachable: 192, excluded: { no_consent: 90, invalid_contact: 8, duplicate_address: 1 } },
    email: { reachable: 215, excluded: { no_consent: 68, invalid_contact: 7, duplicate_address: 1 } },
  },
  warnings: [], created_at: '2026-12-02T06:00:00Z',
}
const content = {
  id: 'c1', seq: 1, source: 'human', content: { sms_text: 'Merhaba {{first_name}}', email_subject: 'Konu', email_body: 'Gövde' },
  warnings: [], lengths: { sms: 0, subject: 0, body: 0 }, digest: 'x'.repeat(64), created_at: '2026-12-02T06:00:00Z',
}
const approval = { approved_at: '2026-12-02T06:30:00Z', approved_by: 'demo-operator', channels: ['sms', 'email'], sms_footer: '', accepted_warnings: [], note: null }
const approved = {
  id, brief: 'Sepette ürün bırakanlara %30 indirim hatırlatması gönder.', channels: ['sms', 'email'], cta_url: null,
  status: 'approved', version: 3, created_at: '2026-12-02T06:00:00Z', updated_at: '2026-12-02T06:30:00Z',
  send_started_at: null, completed_at: null, generation: { in_progress: false }, segment, content,
  content_env: { sms_footer: '', variables: ['first_name', 'last_name', 'city'], bounds: { sms: {}, email: {} } },
  readiness: { ready: true, blockers: [], warnings: [] }, approval, schedule: null,
}
// Planned for 2 December, 14:00 in Istanbul.
const schedule = { send_at: '2026-12-02T11:00:00Z', estimate: { sms: 190, email: 214 }, estimated_at: '2026-12-02T07:00:00Z', failure: null }
const scheduled = { ...approved, status: 'scheduled', schedule }

async function campaign(routes: Record<string, Reply[]>) {
  const sent = stub({ 'GET /api/meta': [ok(meta)], ...routes })
  const router = createAppRouter(createMemoryHistory())
  await router.push(`/kampanyalar/${id}`)
  const w = mount(CampaignView, { props: { id }, global: { plugins: [router, createPinia()] } })
  await flushPromises()
  return { w, sent }
}

describe('planning an approved campaign', () => {
  it('plans it in Istanbul time with the version seen, after showing the estimate', async () => {
    const { w, sent } = await campaign({ [`GET /api/campaigns/${id}`]: [ok(approved)], [`POST /api/campaigns/${id}/schedule`]: [ok(scheduled)] })
    await w.find('[data-test="open-schedule"]').trigger('click')
    const input = w.find('[data-test="schedule-at"]')
    // No moment in the past: at least a minute ahead, in Istanbul time.
    expect(input.attributes('min')).toBe('2026-12-02T10:01')
    expect(w.find('[data-test="schedule-estimate"]').text()).toContain('192')
    expect(w.find('[data-test="schedule-estimate"]').text()).toContain('215')
    await input.setValue('2026-12-02T14:00')
    await w.find('[data-test="confirm-schedule"]').trigger('click')
    await flushPromises()
    const post = sent.find((s) => s.method === 'POST')
    expect(post?.url).toBe(`/api/campaigns/${id}/schedule`)
    expect(post?.body).toEqual({ send_at: '2026-12-02T14:00:00+03:00' })
    expect(post?.headers['If-Match']).toBe('"3"')
    expect(w.find('[data-test="schedule-info"]').text()).toContain('2 Aralık 2026 14:00')
  })

  it('does not send a moment in the past', async () => {
    const { w, sent } = await campaign({ [`GET /api/campaigns/${id}`]: [ok(approved)] })
    await w.find('[data-test="open-schedule"]').trigger('click')
    await w.find('[data-test="schedule-at"]').setValue('2026-12-02T09:30')
    expect(w.find('[data-test="confirm-schedule"]').attributes('disabled')).toBeDefined()
    expect(w.find('[data-test="schedule-problem"]').text()).toContain('geçmiş')
    expect(sent.filter((s) => s.method === 'POST')).toHaveLength(0)
  })
})

describe('a planned campaign', () => {
  it('shows the moment in Istanbul time and the estimate, and is cancelled with the version seen', async () => {
    const { w, sent } = await campaign({ [`GET /api/campaigns/${id}`]: [ok(scheduled)], [`DELETE /api/campaigns/${id}/schedule`]: [ok(approved)] })
    const info = w.find('[data-test="schedule-info"]').text()
    expect(info).toContain('2 Aralık 2026 14:00')
    expect(info).toContain('İstanbul')
    expect(info).toContain('190')
    expect(w.find('[data-test="open-send"]').exists()).toBe(false)
    await w.find('[data-test="cancel-schedule"]').trigger('click')
    await flushPromises()
    const del = sent.find((s) => s.method === 'DELETE')
    expect(del?.headers['If-Match']).toBe('"3"')
    // The plan seen goes along: a plan made since in another tab is not
    // cancelled (review #2).
    expect(del?.body).toEqual({ send_at: schedule.send_at })
    expect(w.find('[data-test="schedule-info"]').exists()).toBe(false)
    expect(w.find('[data-test="open-schedule"]').exists()).toBe(true)
  })

  it('cannot be edited until the plan is cancelled', async () => {
    const { w } = await campaign({ [`GET /api/campaigns/${id}`]: [ok(scheduled)] })
    expect(w.find('[data-test="scheduled-lock"]').text()).toContain('önce planı iptal edin')
    expect(w.find('[data-test="edit-brief"]').attributes('disabled')).toBeDefined()
    expect(w.find('[data-test="generate-segment"]').attributes('disabled')).toBeDefined()
    expect(w.find('[data-test="generate-content"]').attributes('disabled')).toBeDefined()
    expect(w.find('[data-test="save-content"]').attributes('disabled')).toBeDefined()
  })

  it('says when it could not start because nobody was left', async () => {
    const failed = { ...approved, schedule: { ...schedule, failure: 'audience_empty' } }
    const { w } = await campaign({ [`GET /api/campaigns/${id}`]: [ok(failed)] })
    expect(w.find('[data-test="schedule-failure"]').text()).toContain('ulaşılabilecek kimse')
  })

  it('shows on the dashboard how late a send started (the system was down)', async () => {
    // The dashboard opens a live stream; a silent stand-in is enough here.
    vi.stubGlobal('EventSource', class {
      onmessage = null
      onerror = null
      addEventListener() {}
      close() {}
    })
    const late = {
      ...approved, status: 'sending', schedule, send_started_at: '2026-12-02T11:07:00Z',
    }
    const { w } = await campaign({ [`GET /api/campaigns/${id}`]: [ok(late)] })
    const text = w.find('[data-test="schedule-delay"]').text()
    expect(text).toContain('14:00')
    expect(text).toContain('14:07')
    expect(text).toContain('7 dk')
  })
})

describe('review fixes', () => {
  const silentStream = class {
    onmessage = null
    onerror = null
    addEventListener() {}
    close() {}
  }

  it('reuses the idempotency key when a cancel is retried', async () => {
    const { w, sent } = await campaign({
      [`GET /api/campaigns/${id}`]: [ok(scheduled)],
      [`DELETE /api/campaigns/${id}/schedule`]: [{ status: 503, body: { error: { code: 'DB_UNAVAILABLE', message: 'x' } } }, ok(approved)],
    })
    await w.find('[data-test="cancel-schedule"]').trigger('click')
    await flushPromises()
    await w.find('[data-test="cancel-schedule"]').trigger('click')
    await flushPromises()
    const keys = sent.filter((s) => s.method === 'DELETE').map((s) => s.headers['Idempotency-Key'])
    expect(keys).toHaveLength(2)
    expect(keys[0]).toBe(keys[1])
  })

  it('shows the plan as it is now when a cancel meets a newer one', async () => {
    const newer = { ...scheduled, schedule: { ...schedule, send_at: '2026-12-02T15:00:00Z' } }
    const { w } = await campaign({
      [`GET /api/campaigns/${id}`]: [ok(scheduled), ok(newer)],
      [`DELETE /api/campaigns/${id}/schedule`]: [{ status: 409, body: { error: { code: 'VERSION_CONFLICT', message: 'x' } } }],
    })
    await w.find('[data-test="cancel-schedule"]').trigger('click')
    await flushPromises()
    expect(w.find('[data-test="schedule-info"]').text()).toContain('18:00')
  })

  it('follows the plan into the send when its moment comes', async () => {
    vi.useFakeTimers({ toFake: ['Date', 'setInterval', 'clearInterval', 'setTimeout', 'clearTimeout'] })
    vi.setSystemTime(new Date('2026-12-02T10:59:50Z'))
    vi.stubGlobal('EventSource', silentStream)
    const sending = { ...scheduled, status: 'sending', send_started_at: '2026-12-02T11:00:01Z' }
    const { w } = await campaign({ [`GET /api/campaigns/${id}`]: [ok(scheduled), ok(sending)] })
    expect(w.find('[data-test="schedule-info"]').exists()).toBe(true)
    vi.setSystemTime(new Date('2026-12-02T11:00:10Z'))
    await vi.advanceTimersByTimeAsync(10_000)
    await flushPromises()
    expect(w.find('[data-test="schedule-info"]').exists()).toBe(false)
    expect(w.find('[data-test="schedule-delay"]').exists()).toBe(true)
  })

  it('keeps the earliest moment current while the form stays open', async () => {
    vi.useFakeTimers({ toFake: ['Date', 'setInterval', 'clearInterval'] })
    vi.setSystemTime(new Date('2026-12-02T07:00:00Z'))
    const { w } = await campaign({ [`GET /api/campaigns/${id}`]: [ok(approved)] })
    await w.find('[data-test="open-schedule"]').trigger('click')
    expect(w.find('[data-test="schedule-at"]').attributes('min')).toBe('2026-12-02T10:01')
    vi.setSystemTime(new Date('2026-12-02T07:10:00Z'))
    await vi.advanceTimersByTimeAsync(10_000)
    expect(w.find('[data-test="schedule-at"]').attributes('min')).toBe('2026-12-02T10:11')
  })

  it('does not plan while a generation runs', async () => {
    const { w } = await campaign({ [`GET /api/campaigns/${id}`]: [ok({ ...approved, generation: { in_progress: true } })] })
    expect(w.find('[data-test="open-schedule"]').attributes('disabled')).toBeDefined()
  })

  it('shows the approval time in Istanbul time', async () => {
    const { w } = await campaign({ [`GET /api/campaigns/${id}`]: [ok(approved)] })
    expect(w.find('[data-test="approved"]').text()).toContain('2 Aralık 2026 09:30')
  })
})

describe('the campaign list', () => {
  it('shows the planned state and moment', async () => {
    stub({
      'GET /api/meta': [ok(meta)],
      'GET /api/campaigns': [ok({ items: [{ id, brief_excerpt: 'Sepet', status: 'scheduled', channels: ['sms'], version: 3, created_at: '2026-12-02T06:00:00Z', updated_at: '2026-12-02T06:00:00Z', send_at: '2026-12-02T11:00:00Z' }], next_cursor: '' })],
    })
    const router = createAppRouter(createMemoryHistory())
    await router.push('/')
    const w = mount(CampaignListView, { global: { plugins: [router, createPinia()] } })
    await flushPromises()
    const text = w.text()
    expect(text).toContain('Planlandı')
    expect(text).toContain('2 Aralık 2026 14:00')
  })
})
