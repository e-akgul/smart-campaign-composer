import { flushPromises, mount } from '@vue/test-utils'
import { createPinia } from 'pinia'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { createMemoryHistory } from 'vue-router'

import { watchCampaign } from '../api/live'
import type { Snapshot } from '../api/types'
import { createAppRouter } from '../router'
import vectors from '../shared/text-vectors.json'
import { dashboardRows } from '../stores/dashboard'
import CampaignView from '../views/CampaignView.vue'
import { meta } from './helpers'

afterEach(() => {
  vi.unstubAllGlobals()
  vi.useRealTimers()
})

const id = '11111111-2222-4333-8444-555555555555'

const counts = {
  as_of: '2026-11-30T09:00:00Z',
  total_users: 5000,
  matched: 2405,
  sms: { reachable: 1607, excluded: { no_consent: 700, invalid_contact: 90, duplicate_address: 8 } },
  email: { reachable: 1788, excluded: { no_consent: 560, invalid_contact: 50, duplicate_address: 7 } },
}

const base = {
  id,
  brief: 'Türkçe konuşan ve son 6 ayda alışveriş yapan kullanıcılara %10 indirim duyurusu gönder.',
  channels: ['sms', 'email'],
  cta_url: null,
  version: 3,
  created_at: '2026-11-30T09:00:00Z',
  updated_at: '2026-11-30T09:00:00Z',
  send_started_at: null,
  completed_at: null,
  generation: { in_progress: false },
  segment: {
    id: 's1', seq: 1, source: 'llm', counts, warnings: [], created_at: '2026-11-30T09:00:00Z',
    rule: { schema_version: 'segment.v1', status: 'ok', reason: '', conditions: [], unmapped: [], channel_hint: 'none' },
  },
  content: {
    id: 'c1', seq: 1, source: 'llm', warnings: [], lengths: { sms: 90, subject: 40, body: 120 }, digest: 'x'.repeat(64),
    created_at: '2026-11-30T09:00:00Z',
    content: { sms_text: '{{first_name}}, %10 indirim!', email_subject: 'Yeni sezon', email_body: 'Merhaba {{first_name}},' },
  },
  content_env: {
    sms_footer: '', variables: vectors.content_variables,
    bounds: { sms: { first_name: 40, last_name: 9, city: 10 }, email: { first_name: 40, last_name: 9, city: 10 } },
  },
  approval: null,
}

const warnings = [
  { id: 'BROAD_AUDIENCE', source: 'segment', code: 'BROAD_AUDIENCE', params: { matched: 4493, total: 5000 } },
  { id: 'PERCENT_NOT_IN_BRIEF:sms_text:percent:50', source: 'content', code: 'PERCENT_NOT_IN_BRIEF', params: { field: 'sms_text', value: '%50' } },
]

const draft = (readiness: unknown) => ({ ...base, status: 'draft', readiness })
const approved = {
  ...base,
  status: 'approved',
  readiness: null,
  approval: {
    approved_at: '2026-11-30T10:00:00Z', approved_by: 'demo-operator', channels: ['sms', 'email'], sms_footer: '',
    accepted_warnings: [], note: null,
  },
}
const sending = { ...approved, status: 'sending', send_started_at: '2026-11-30T10:01:00Z' }

type Sent = { method: string; url: string; key: string | null; ifMatch: string | null; body: unknown }

/** fetch stub: detail reads in order (the last repeats), answers for POSTs in order. */
function stub(details: unknown[], posts: (unknown | 'network')[] = []) {
  const sent: Sent[] = []
  vi.stubGlobal('fetch', async (url: string, init: RequestInit = {}) => {
    const method = init.method ?? 'GET'
    const h = new Headers(init.headers)
    sent.push({ method, url, key: h.get('Idempotency-Key'), ifMatch: h.get('If-Match'), body: init.body ? JSON.parse(String(init.body)) : null })
    if (url === '/api/meta') return new Response(JSON.stringify({ ...meta, send_rate_per_second: 90 }), { status: 200 })
    if (method === 'GET' && url === `/api/campaigns/${id}`) {
      const body = details.length > 1 ? details.shift() : details[0]
      return new Response(JSON.stringify(body), { status: 200 })
    }
    if (method === 'POST') {
      const next = posts.shift()
      if (next === 'network') throw new TypeError('Failed to fetch')
      if (next) {
        const [status, body] = next as [number, unknown]
        return new Response(JSON.stringify(body), { status })
      }
    }
    return new Response(JSON.stringify({ error: { code: 'NOT_FOUND', message: 'x' } }), { status: 404 })
  })
  return sent
}

/** A stand-in for the browser's EventSource. */
class FakeSource {
  static all: FakeSource[] = []
  url: string
  closed = false
  onerror: (() => void) | null = null
  private handlers: Record<string, ((e: MessageEvent) => void)[]> = {}
  constructor(url: string) {
    this.url = url
    FakeSource.all.push(this)
  }
  addEventListener(type: string, fn: (e: MessageEvent) => void) {
    ;(this.handlers[type] ??= []).push(fn)
  }
  emit(s: Partial<Snapshot>) {
    for (const fn of this.handlers.snapshot ?? []) fn(new MessageEvent('snapshot', { data: JSON.stringify(s) }))
  }
  fail() {
    this.onerror?.()
  }
  close() {
    this.closed = true
  }
}

async function render() {
  const router = createAppRouter(createMemoryHistory())
  await router.push(`/kampanyalar/${id}`)
  const w = mount(CampaignView, { props: { id }, global: { plugins: [router, createPinia()] } })
  await flushPromises()
  return w
}

const snapshot = (over: Partial<Snapshot> = {}): Partial<Snapshot> => ({
  seq: 1,
  campaign_id: id,
  status: 'sending',
  version: 3,
  totals: { total: 3395, pending: 1500, in_flight: 120, retry: 40, sent: 1700, failed: 5, skipped: 30 },
  channels: {
    sms: { total: 1607, pending: 700, in_flight: 60, retry: 20, sent: 810, failed: 2, skipped: 15, sent_per_s: 82.4, requests_per_s: 90, attempts: 905, throttled: 26 },
    email: { total: 1788, pending: 800, in_flight: 60, retry: 20, sent: 890, failed: 3, skipped: 15, sent_per_s: 81.6, requests_per_s: 89.8, attempts: 990, throttled: 31 },
  },
  failure_reasons: { exhausted: 4, rejected: 1 },
  skip_reasons: { no_consent: 30 },
  progress: 0.51,
  as_of: '2026-11-30T10:01:20Z',
  ...over,
})

describe('approval', () => {
  // R12c, R13g: every warning is ticked one by one and a reason is written
  // before "Onayla" works; the request carries the acks, the note and the
  // version the person saw.
  it('needs every warning accepted and a reason', async () => {
    const sent = stub([draft({ ready: true, blockers: [], warnings })], [[200, approved]])
    const w = await render()
    const button = () => w.find('[data-test="approve"]')
    expect(button().attributes('disabled')).toBeDefined()
    await w.find('[data-test="ack-BROAD_AUDIENCE"]').setValue(true)
    await w.find('[data-test="ack-PERCENT_NOT_IN_BRIEF"]').setValue(true)
    expect(button().attributes('disabled')).toBeDefined()
    await w.find('[data-test="approval-note"]').setValue('Geniş kitle ve oran bilerek seçildi.')
    expect(button().attributes('disabled')).toBeUndefined()
    await button().trigger('click')
    await flushPromises()
    const post = sent.find((r) => r.method === 'POST')
    expect(post?.url).toBe(`/api/campaigns/${id}/approve`)
    expect(post?.ifMatch).toBe('"3"')
    expect(post?.body).toEqual({ acks: warnings.map((x) => x.id), note: 'Geniş kitle ve oran bilerek seçildi.' })
    expect(w.find('[data-test="approved"]').exists()).toBe(true)
  })

  // R4e, R13a: a blocker is explained in Turkish and approval stays off.
  it('explains what blocks approval', async () => {
    stub([draft({ ready: false, blockers: [{ code: 'AUDIENCE_EMPTY' }], warnings: [] })])
    const w = await render()
    expect(w.find('[data-test="blockers"]').text()).toContain('Ulaşılabilecek kimse yok')
    expect(w.find('[data-test="approve"]').attributes('disabled')).toBeDefined()
  })

  // R39b, D13: after a lost answer the retry sends the same key, so the
  // server can repeat its first answer instead of acting twice.
  it('retries with the same Idempotency-Key', async () => {
    const sent = stub([draft({ ready: true, blockers: [], warnings: [] })], ['network', [200, approved]])
    const w = await render()
    await w.find('[data-test="approve"]').trigger('click')
    await flushPromises()
    expect(w.find('[data-test="approval"]').text()).toContain('Sunucuya ulaşılamadı')
    await w.find('[data-test="approve"]').trigger('click')
    await flushPromises()
    const keys = sent.filter((r) => r.method === 'POST').map((r) => r.key)
    expect(keys.length).toBe(2)
    expect(keys[0]).toBeTruthy()
    expect(keys[1]).toBe(keys[0])
  })

  // Y4: the reason is counted in code points like every text, so 500 emoji
  // fit; the browser's maxlength, which counts UTF-16 units, is not used.
  it('counts the reason in code points', async () => {
    stub([draft({ ready: true, blockers: [], warnings })])
    const w = await render()
    const button = () => w.find('[data-test="approve"]')
    await w.find('[data-test="ack-BROAD_AUDIENCE"]').setValue(true)
    await w.find('[data-test="ack-PERCENT_NOT_IN_BRIEF"]').setValue(true)
    const note = w.find('[data-test="approval-note"]')
    expect(note.attributes('maxlength')).toBeUndefined()
    await note.setValue('🌸'.repeat(500))
    expect(w.find('[data-test="note-count"]').text()).toBe('500 / 500')
    expect(button().attributes('disabled')).toBeUndefined()
    await note.setValue('🌸'.repeat(501))
    expect(w.find('[data-test="note-count"]').text()).toBe('501 / 500')
    expect(button().attributes('disabled')).toBeDefined()
  })

  // R30b: the reason is shown as text.
  it('shows the reason as text', async () => {
    const evil = '<img src=x onerror="alert(1)">'
    stub([{ ...approved, approval: { ...approved.approval, note: evil } }])
    const w = await render()
    expect(w.find('img').exists()).toBe(false)
    expect(w.find('[data-test="approved"]').text()).toContain(evil)
  })
})

describe('sending', () => {
  // Y17, R14a: "Gönder" opens a confirmation with the numbers per channel;
  // the send carries the version; the dashboard follows.
  it('confirms with the numbers per channel and sends', async () => {
    const queued = { id, status: 'sending', version: 3, send_started_at: '2026-11-30T10:01:00Z', queued: { sms: 1607, email: 1788 } }
    const sent = stub([approved, sending], [[202, queued]])
    vi.stubGlobal('EventSource', FakeSource)
    const w = await render()
    await w.find('[data-test="open-send"]').trigger('click')
    const dialog = w.find('[data-test="send-dialog"]')
    expect(dialog.text()).toContain('SMS: 1.607 kişi')
    expect(dialog.text()).toContain('E-posta: 1.788 kişi')
    await w.find('[data-test="confirm-send"]').trigger('click')
    await flushPromises()
    const post = sent.find((r) => r.method === 'POST')
    expect(post?.url).toBe(`/api/campaigns/${id}/send`)
    expect(post?.ifMatch).toBe('"3"')
    expect(w.find('[data-test="dashboard"]').exists()).toBe(true)
  })

  // R39b, D13: a send whose answer was lost is retried with the same key,
  // so the server repeats its first answer instead of sending twice.
  it('retries the send with the same Idempotency-Key', async () => {
    const queued = { id, status: 'sending', version: 3, send_started_at: '2026-11-30T10:01:00Z', queued: { sms: 1607, email: 1788 } }
    const sent = stub([approved, sending], ['network', [202, queued]])
    vi.stubGlobal('EventSource', FakeSource)
    const w = await render()
    await w.find('[data-test="open-send"]').trigger('click')
    await w.find('[data-test="confirm-send"]').trigger('click')
    await flushPromises()
    expect(w.find('[data-test="send-dialog"]').text()).toContain('Sunucuya ulaşılamadı')
    await w.find('[data-test="confirm-send"]').trigger('click')
    await flushPromises()
    const keys = sent.filter((r) => r.method === 'POST').map((r) => r.key)
    expect(keys.length).toBe(2)
    expect(keys[0]).toBeTruthy()
    expect(keys[1]).toBe(keys[0])
    expect(w.find('[data-test="dashboard"]').exists()).toBe(true)
  })

  // R13b, S8: while sending nothing can be edited: the brief, the channels,
  // the audience, the content; only the preview stays.
  it('locks editing while sending', async () => {
    stub([sending])
    vi.stubGlobal('EventSource', FakeSource)
    const w = await render()
    const edits = w.findAll('button').filter((x) => /düzenle|çıkar|üret|kaydet|düzelt|uygula/i.test(x.text()))
    expect(edits.map((b) => b.text())).toEqual(
      expect.arrayContaining(["Brief'i düzenle", 'Kitleyi yeniden çıkar', 'İçeriği yeniden üret', 'Değişiklikleri kaydet']),
    )
    for (const b of edits) {
      expect(b.attributes('disabled'), b.text()).toBeDefined()
    }
    const boxes = w.findAll('input[type="checkbox"]')
    expect(boxes.length).toBe(4) // two channels, the English option and the A/B test (D30)
    for (const c of boxes) {
      expect(c.attributes('disabled')).toBeDefined()
    }
    for (const t of w.findAll('textarea')) {
      expect(t.attributes('disabled')).toBeDefined()
    }
  })
})

describe('dashboard', () => {
  // R20a, R20c, R20e: counters, the two rates against the limit, the
  // reasons and the end, all from one snapshot.
  it('shows one snapshot: counters, rates and reasons', async () => {
    FakeSource.all = []
    stub([sending])
    vi.stubGlobal('EventSource', FakeSource)
    const w = await render()
    const source = FakeSource.all.at(-1)
    expect(source?.url).toBe(`/api/campaigns/${id}/events`)
    source?.emit(snapshot())
    await flushPromises()
    const sms = w.find('[data-test="row-sms"]').text()
    expect(sms).toContain('1607')
    expect(sms).toContain('90')
    expect(sms).toContain('82.4')
    expect(w.find('[data-test="dashboard"]').text()).toContain('90')
    expect(w.find('[data-test="failure-reasons"]').text()).toContain('Denemeler tükendi')
    expect(w.find('[data-test="connection"]').text()).toContain('Canlı')
    source?.emit(snapshot({ seq: 2, status: 'completed_with_failures', progress: 1 }))
    await flushPromises()
    expect(w.find('[data-test="finished"]').text()).toContain('Hatalarla tamamlandı')
    // Audit, group 3: nothing changes after the end, so the stream is closed.
    expect(source?.closed).toBe(true)
    // Review B #2: and the last rates are not left on screen as the rates of now.
    expect(w.find('[data-test="row-sms"]').text()).not.toContain('82.4')
  })

  // Audit, group 3: when the server cannot read the database the last
  // numbers stay, but the page does not call them live, and the rates of a
  // moment ago are not shown as the rates of now.
  it('says when the numbers cannot be updated', async () => {
    FakeSource.all = []
    stub([sending])
    vi.stubGlobal('EventSource', FakeSource)
    const w = await render()
    const source = FakeSource.all.at(-1)
    source?.emit(snapshot())
    await flushPromises()
    expect(w.find('[data-test="row-sms"]').text()).toContain('82.4')
    source?.emit({ ...snapshot({ seq: 2 }), stale: true } as Partial<Snapshot>)
    await flushPromises()
    const conn = w.find('[data-test="connection"]').text()
    expect(conn).not.toContain('Canlı')
    expect(conn).toContain('güncellenemiyor')
    expect(w.find('[data-test="row-sms"]').text()).not.toContain('82.4')
    expect(source?.closed).toBe(false)
    source?.emit(snapshot({ seq: 3 }))
    await flushPromises()
    expect(w.find('[data-test="connection"]').text()).toContain('Canlı')
  })

  // D29: each channel gets a card with its counters and a per-second rate
  // chart against the limit, built up from the snapshots as they come.
  it('shows a card per channel with its rate over time', async () => {
    FakeSource.all = []
    stub([sending])
    vi.stubGlobal('EventSource', FakeSource)
    const w = await render()
    const source = FakeSource.all.at(-1)
    source?.emit(snapshot())
    source?.emit(snapshot({ seq: 2 }))
    await flushPromises()
    const card = w.find('[data-test="channel-card-sms"]')
    expect(card.text()).toContain('810')
    expect(card.text()).toContain('SMS')
    // Review #8: one point per snapshot, the later (lower) rate lower down.
    source?.emit(snapshot({ seq: 3, channels: { ...snapshot().channels, sms: { ...snapshot().channels!.sms!, requests_per_s: 30 } } }))
    await flushPromises()
    const points = (card.find('[data-test="rate-line"]').attributes('d') ?? '').slice(1).split(' L').map((p) => p.split(',').map(Number))
    expect(points).toHaveLength(3)
    expect(points[2]![1]).toBeGreaterThan(points[1]![1]!)
    expect(card.find('[data-test="rate-limit"]').exists()).toBe(true)
    // Review #3: skipped messages show on the channel's own card.
    expect(card.find('[data-test="card-skipped"]').text()).toBe('15')
    expect(w.find('[data-test="sent-total"]').text()).toContain('1.700')
  })

  // D30, R53: with more than one text set the dashboard counts each; the
  // winner cannot be named without opens or clicks, and it says so.
  it('shows the counters of each text set', async () => {
    FakeSource.all = []
    stub([sending])
    vi.stubGlobal('EventSource', FakeSource)
    const w = await render()
    const c = (sent: number) => ({ total: 100, pending: 100 - sent, in_flight: 0, retry: 0, sent, failed: 0, skipped: 0 })
    FakeSource.all.at(-1)?.emit(snapshot({ variants: { tr: c(40), tr_b: { ...c(38), total: 96, pending: 58 } } } as Partial<Snapshot>))
    await flushPromises()
    const v = w.find('[data-test="variants"]').text()
    expect(v).toContain('Türkçe A')
    expect(v).toContain('Türkçe B')
    expect(v).toContain('40')
    expect(v).toContain('38')
    expect(v).toContain('açılma')
    // The share is within the language: A and B of Turkish add up to 100.
    expect(v).toContain('%51')
    expect(v).toContain('%49')
  })

  it('does not speak of an A/B test when the sets are only languages', async () => {
    FakeSource.all = []
    stub([sending])
    vi.stubGlobal('EventSource', FakeSource)
    const w = await render()
    const c = (sent: number) => ({ total: 100, pending: 100 - sent, in_flight: 0, retry: 0, sent, failed: 0, skipped: 0 })
    FakeSource.all.at(-1)?.emit(snapshot({ variants: { tr: c(40), en: c(10) } } as Partial<Snapshot>))
    await flushPromises()
    expect(w.find('[data-test="variants"]').exists()).toBe(true)
    expect(w.find('[data-test="ab-note"]').exists()).toBe(false)
  })

  // D29: once the send has started, the dashboard comes first and the
  // setup (brief, audience, content) folds into a summary.
  it('puts the dashboard first and folds the setup', async () => {
    FakeSource.all = []
    stub([sending])
    vi.stubGlobal('EventSource', FakeSource)
    const w = await render()
    const html = w.html()
    expect(html.indexOf('data-test="dashboard"')).toBeLessThan(html.indexOf('data-test="setup"'))
    expect(w.find('[data-test="setup"]').attributes('open')).toBeUndefined()
  })

  // R14a, D24: right after the send the worker is still creating the
  // messages; the dashboard says so instead of showing empty counters.
  it('says when the messages are being queued', async () => {
    FakeSource.all = []
    stub([sending])
    vi.stubGlobal('EventSource', FakeSource)
    const w = await render()
    const source = FakeSource.all.at(-1)
    const empty = { total: 0, pending: 0, in_flight: 0, retry: 0, sent: 0, failed: 0, skipped: 0 }
    source?.emit(snapshot({ expanding: true, totals: empty, channels: {}, failure_reasons: {}, skip_reasons: {}, progress: 0 }))
    await flushPromises()
    expect(w.find('[data-test="expanding"]').text()).toContain('kuyruğa alınıyor')
    expect(w.find('[data-test="row-sms"]').exists()).toBe(false)
    expect(w.find('[data-test="progress"]').exists()).toBe(false)
    source?.emit(snapshot({ seq: 2, expanding: false }))
    await flushPromises()
    expect(w.find('[data-test="expanding"]').exists()).toBe(false)
    expect(w.find('[data-test="row-sms"]').text()).toContain('1607')
  })

  // R20c: every row adds up to its total, and every number lands in its
  // own column (the fixture's numbers differ per column).
  it('computes rows that add up', () => {
    const rows = dashboardRows(snapshot() as Snapshot)
    for (const r of rows) {
      expect(r.pending + r.inFlight + r.retry + r.sent + r.failed + r.skipped).toBe(r.total)
    }
    expect(rows.map((r) => r.name)).toEqual(['sms', 'email', 'total'])
    const counts = (r: (typeof rows)[number]) => [r.total, r.pending, r.inFlight, r.retry, r.sent, r.failed, r.skipped]
    expect(counts(rows[0])).toEqual([1607, 700, 60, 20, 810, 2, 15])
    expect(counts(rows[1])).toEqual([1788, 800, 60, 20, 890, 3, 15])
    expect(counts(rows[2])).toEqual([3395, 1500, 120, 40, 1700, 5, 30])
    expect(rows[0].requestsPerSecond).toBeCloseTo(90)
    expect(rows[0].sentPerSecond).toBeCloseTo(82.4)
    expect(rows[2].requestsPerSecond).toBeCloseTo(179.8)
    expect(rows[2].sentPerSecond).toBeCloseTo(164)
  })
})

describe('live connection', () => {
  // R20d, D7: after an error the connection comes back with a backoff of at
  // most 2 s, and the new stream's first snapshot is taken even though its
  // sequence starts over.
  it('reconnects and takes the new first snapshot', async () => {
    vi.useFakeTimers()
    const made: FakeSource[] = []
    const got: number[] = []
    const states: string[] = []
    const stop = watchCampaign(
      id,
      (s) => got.push(s.seq),
      (s) => states.push(s),
      (url) => {
        const f = new FakeSource(url)
        made.push(f)
        return f as unknown as EventSource
      },
    )
    made[0]?.emit(snapshot({ seq: 7 }))
    made[0]?.fail()
    expect(states.at(-1)).toBe('reconnecting')
    expect(made[0]?.closed).toBe(true)
    for (let i = 0; i < 4; i++) {
      vi.advanceTimersByTime(2000)
      made.at(-1)?.fail()
    }
    const before = made.length
    vi.advanceTimersByTime(2000)
    expect(made.length).toBe(before + 1)
    made.at(-1)?.emit(snapshot({ seq: 1 }))
    expect(got).toEqual([7, 1])
    expect(states.at(-1)).toBe('live')
    stop()
    expect(made.at(-1)?.closed).toBe(true)
  })
})
