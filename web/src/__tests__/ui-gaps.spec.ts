import { flushPromises, mount } from '@vue/test-utils'
import { createPinia } from 'pinia'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { createMemoryHistory } from 'vue-router'

import { ApiError } from '../api/client'
import App from '../App.vue'
import ErrorBanner from '../components/ErrorBanner.vue'
import { createAppRouter } from '../router'
import { trimSpace } from '../text/count'
import CampaignView from '../views/CampaignView.vue'
import NewCampaignView from '../views/NewCampaignView.vue'
import { meta } from './helpers'

afterEach(() => vi.unstubAllGlobals())

interface Sent {
  method: string
  url: string
  headers: Record<string, string>
  body: unknown
}
type Reply = { status: number; body: unknown }
type Answer = Reply | 'network' | 'pending' | Promise<Reply> | (() => Response)

/** A fetch stub answering by "METHOD path" from queues; the last answer of a
 * queue repeats. */
function stub(routes: Record<string, Answer[]>): Sent[] {
  const sent: Sent[] = []
  vi.stubGlobal('fetch', async (url: string, init: RequestInit = {}) => {
    const method = init.method ?? 'GET'
    sent.push({ method, url, headers: (init.headers ?? {}) as Record<string, string>, body: init.body ? JSON.parse(String(init.body)) : null })
    const q = routes[`${method} ${url.split('?')[0]}`]
    const answer: Answer = (q && (q.length > 1 ? q.shift() : q[0])) ?? { status: 404, body: { error: { code: 'NOT_FOUND', message: 'x' } } }
    if (answer === 'network') throw new TypeError('Failed to fetch')
    if (answer === 'pending') return new Promise<Response>(() => {})
    if (typeof answer === 'function') return answer()
    const reply = await answer
    return new Response(JSON.stringify(reply.body), { status: reply.status, headers: { ETag: '"1"' } })
  })
  return sent
}
const ok = (body: unknown) => ({ status: 200, body })

/** A streamed answer the test feeds event by event. */
function eventStream() {
  const enc = new TextEncoder()
  let ctrl!: ReadableStreamDefaultController<Uint8Array>
  const body = new ReadableStream<Uint8Array>({
    start(c) {
      ctrl = c
    },
  })
  return {
    response: () => new Response(body, { status: 200, headers: { 'Content-Type': 'text/event-stream' } }),
    send(event: string, data: unknown) {
      ctrl.enqueue(enc.encode(`event: ${event}\ndata: ${JSON.stringify(data)}\n\n`))
    },
    close() {
      ctrl.close()
    },
  }
}
const failure = (status: number, code: string, params: Record<string, unknown> = {}) => ({ status, body: { error: { code, message: 'x', params } } })

async function newCampaign() {
  const router = createAppRouter(createMemoryHistory())
  await router.push('/kampanyalar/yeni')
  const w = mount(NewCampaignView, { global: { plugins: [router, createPinia()] } })
  await flushPromises()
  return w
}

describe('new campaign (R1b, R39b, R39c)', () => {
  it('counts the brief as the server does (trimmed) and says under the field what is wrong', async () => {
    stub({ 'GET /api/meta': [ok(meta)] })
    const w = await newCampaign()
    await w.find('textarea').setValue('   kısa   ')
    expect(w.find('[data-test="counter"]').text()).toBe('4 / 2000')
    expect(w.find('[data-test="brief-error"]').text()).toContain('en az 10')
    expect(w.find('[data-test="create"]').attributes('disabled')).toBeDefined()
  })

  it('shows the server refusal of the brief under the field, not as a general error', async () => {
    stub({ 'GET /api/meta': [ok(meta)], 'POST /api/campaigns': [failure(422, 'BRIEF_TOO_LONG', { max: 2000, length: 2001 })] })
    const w = await newCampaign()
    await w.find('textarea').setValue('Bu brief sunucuda uzun sayılacak bir metin.')
    await w.find('form').trigger('submit')
    await flushPromises()
    expect(w.find('[data-test="brief-error"]').text()).toContain('en fazla 2000')
    expect(w.find('[data-test="error"]').exists()).toBe(false)
  })

  it('creates once on a double click while the request is on its way', async () => {
    const sent = stub({ 'GET /api/meta': [ok(meta)], 'POST /api/campaigns': ['pending'] })
    const w = await newCampaign()
    await w.find('textarea').setValue('Sepette ürün bırakanlara %30 indirim hatırlatması gönder.')
    await w.find('form').trigger('submit')
    await w.find('form').trigger('submit')
    await flushPromises()
    expect(sent.filter((s) => s.method === 'POST')).toHaveLength(1)
    expect(w.find('[data-test="create"]').attributes('disabled')).toBeDefined()
  })

  it('retries a network error with the same key', async () => {
    const sent = stub({ 'GET /api/meta': [ok(meta)], 'POST /api/campaigns': ['network', 'pending'] })
    const w = await newCampaign()
    await w.find('textarea').setValue('Sepette ürün bırakanlara %30 indirim hatırlatması gönder.')
    await w.find('form').trigger('submit')
    await flushPromises()
    expect(w.find('[data-test="error"]').text()).toContain('Sunucuya ulaşılamadı')
    await w.find('[data-test="retry"]').trigger('click')
    await flushPromises()
    const posts = sent.filter((s) => s.method === 'POST')
    expect(posts).toHaveLength(2)
    expect(posts[1]!.headers['Idempotency-Key']).toBe(posts[0]!.headers['Idempotency-Key'])
  })

  // R33a: a changed brief is a new request; the old key would make the server
  // refuse it (IDEMPOTENCY_KEY_REUSED) or answer with the first one.
  it('sends a new key once the brief changes after a failure', async () => {
    const sent = stub({ 'GET /api/meta': [ok(meta)], 'POST /api/campaigns': ['network', 'pending'] })
    const w = await newCampaign()
    await w.find('textarea').setValue('Sepette ürün bırakanlara %30 indirim hatırlatması gönder.')
    await w.find('form').trigger('submit')
    await flushPromises()
    await w.find('textarea').setValue('Sepette ürün bırakanlara %25 indirim hatırlatması gönder.')
    await w.find('form').trigger('submit')
    await flushPromises()
    const posts = sent.filter((s) => s.method === 'POST')
    expect(posts).toHaveLength(2)
    expect(posts[1]!.headers['Idempotency-Key']).not.toBe(posts[0]!.headers['Idempotency-Key'])
  })

  // D32, Faz 6 review #2: the key belongs to the form's content. Going back to
  // the content of a request whose answer was lost repeats that request (the
  // server answers with the campaign it made, not a second one).
  it('uses the first key again when the form goes back to the same content', async () => {
    const sent = stub({ 'GET /api/meta': [ok(meta)], 'POST /api/campaigns': ['network', 'network', 'pending'] })
    const w = await newCampaign()
    const a = 'Sepette ürün bırakanlara %30 indirim hatırlatması gönder.'
    await w.find('textarea').setValue(a)
    await w.find('form').trigger('submit')
    await flushPromises()
    await w.find('textarea').setValue('Sepette ürün bırakanlara %25 indirim hatırlatması gönder.')
    await w.find('form').trigger('submit')
    await flushPromises()
    await w.find('textarea').setValue(a)
    await w.find('form').trigger('submit')
    await flushPromises()
    const keys = sent.filter((s) => s.method === 'POST').map((s) => s.headers['Idempotency-Key'])
    expect(keys).toHaveLength(3)
    expect(keys[1]).not.toBe(keys[0])
    expect(keys[2]).toBe(keys[0])
  })

  it('takes a new key after the campaign was created', async () => {
    const created = { status: 201, body: { id: 'c-1' } }
    const sent = stub({ 'GET /api/meta': [ok(meta)], 'POST /api/campaigns': [created, 'pending'] })
    const w = await newCampaign()
    await w.find('textarea').setValue('Sepette ürün bırakanlara %30 indirim hatırlatması gönder.')
    await w.find('form').trigger('submit')
    await flushPromises()
    await w.find('form').trigger('submit')
    await flushPromises()
    const keys = sent.filter((s) => s.method === 'POST').map((s) => s.headers['Idempotency-Key'])
    expect(keys).toHaveLength(2)
    expect(keys[1]).not.toBe(keys[0])
  })
})

describe('server facts (R39a)', () => {
  it('says when the server facts could not be loaded and loads them again', async () => {
    stub({ 'GET /api/meta': [failure(503, 'UNAVAILABLE'), ok(meta)], 'GET /api/campaigns': [ok({ items: [], next_cursor: '' })] })
    const router = createAppRouter(createMemoryHistory())
    await router.push('/')
    const w = mount(App, { global: { plugins: [router, createPinia()] } })
    await flushPromises()
    expect(w.find('[data-test="meta-error"]').text()).toContain('Sunucu şu an yanıt veremiyor')
    await w.find('[data-test="meta-error"] [data-test="retry"]').trigger('click')
    await flushPromises()
    expect(w.find('[data-test="meta-error"]').exists()).toBe(false)
  })
})

const id = '11111111-2222-4333-8444-555555555555'
const segment = {
  id: 's1', seq: 1, source: 'llm', llm: { attempts: 1 },
  rule: {
    status: 'ok', reason: '', unmapped: [], channel_hint: 'none',
    conditions: [{ field: 'city', op: 'in', values: ['istanbul'] }],
  },
  counts: {
    as_of: '2026-11-30T09:00:00Z', total_users: 5000, matched: 300,
    sms: { reachable: 192, excluded: { no_consent: 70, invalid_contact: 30, duplicate_address: 8 } },
    email: { reachable: 215, excluded: { no_consent: 60, invalid_contact: 20, duplicate_address: 5 } },
  },
  warnings: [],
  created_at: '2026-11-30T09:00:00Z',
}
const env = {
  sms_footer: '',
  variables: ['first_name', 'last_name', 'city'],
  bounds: { sms: { first_name: 10, last_name: 9, city: 10 }, email: { first_name: 10, last_name: 9, city: 10 } },
}
const content = {
  id: 'c1', seq: 1, source: 'llm', llm: { attempts: 1 },
  content: { sms_text: 'Merhaba {{first_name}}', email_subject: 'Konu', email_body: 'Gövde' },
  warnings: [], lengths: { sms: 0, subject: 0, body: 0 }, digest: 'x'.repeat(64), created_at: '2026-11-30T09:00:00Z',
}
const detail = {
  id, brief: 'Sepette ürün bırakanlara %30 indirim hatırlatması gönder.', channels: ['sms', 'email'], cta_url: null,
  status: 'draft', version: 3, created_at: '2026-11-30T09:00:00Z', updated_at: '2026-11-30T09:00:00Z',
  send_started_at: null, completed_at: null, generation: { in_progress: false }, segment, content, content_env: env,
  readiness: { ready: true, blockers: [], warnings: [] }, approval: null,
}

async function campaign(routes: Record<string, Answer[]>) {
  const sent = stub({ 'GET /api/meta': [ok(meta)], [`GET /api/campaigns/${id}`]: [ok(detail)], ...routes })
  const router = createAppRouter(createMemoryHistory())
  await router.push(`/kampanyalar/${id}`)
  const w = mount(CampaignView, { props: { id }, global: { plugins: [router, createPinia()] } })
  await flushPromises()
  return { w, sent }
}

describe('audience and channels (R4a, R4f)', () => {
  it('shows each channel reach and why the others are excluded', async () => {
    const { w } = await campaign({})
    const sms = w.find('[data-test="reach-sms"]').text()
    expect(sms).toContain('192 kişiye gidecek')
    expect(sms).toContain('İzin yok: 70')
    expect(sms).toContain('İletişim bilgisi geçersiz: 30')
    expect(sms).toContain('Aynı adres başka bir kişide: 8')
    const email = w.find('[data-test="reach-email"]').text()
    expect(email).toContain('215 kişiye gidecek')
    expect(email).toContain('Aynı adres başka bir kişide: 5')
  })

  it('turns a channel off with the version seen, and back on when the server refuses', async () => {
    const smsOnly = { ...detail, version: 4, channels: ['sms'] }
    const { w, sent } = await campaign({ [`PATCH /api/campaigns/${id}`]: [ok(smsOnly), failure(409, 'VERSION_CONFLICT')] })
    await w.find('[data-test="channel-email"]').setValue(false)
    await flushPromises()
    const patch = sent.find((s) => s.method === 'PATCH')
    expect(patch?.body).toEqual({ channels: ['sms'] })
    expect(patch?.headers['If-Match']).toBe('"3"')
    expect(w.find('[data-test="reach-email"]').exists()).toBe(false)

    await w.find('[data-test="channel-email"]').setValue(true)
    await flushPromises()
    expect((w.find('[data-test="channel-email"]').element as HTMLInputElement).checked).toBe(false)
  })
})

describe('rate limit wait (R36g)', () => {
  // The wait the API sends is counted down, and the message goes away when
  // it is over: "4 sn sonra" left on the screen would soon be untrue.
  it('counts the wait down and takes the message away when it is over', async () => {
    vi.useFakeTimers()
    try {
      const w = mount(ErrorBanner, { props: { error: new ApiError(429, 'RATE_LIMITED', 'x', { retry_after: 3 }) } })
      expect(w.text()).toContain('3 sn sonra')
      await vi.advanceTimersByTimeAsync(1000)
      expect(w.text()).toContain('2 sn sonra')
      await vi.advanceTimersByTimeAsync(2000)
      expect(w.find('[data-test="error"]').exists()).toBe(false)

      // A new refusal shows again with its own wait.
      await w.setProps({ error: new ApiError(429, 'RATE_LIMITED', 'x', { retry_after: 5 }) })
      expect(w.text()).toContain('5 sn sonra')
    } finally {
      vi.useRealTimers()
    }
  })

  it('leaves the other errors as they are', async () => {
    vi.useFakeTimers()
    try {
      const w = mount(ErrorBanner, { props: { error: new ApiError(503, 'UNAVAILABLE', 'x') } })
      await vi.advanceTimersByTimeAsync(60_000)
      expect(w.find('[data-test="error"]').text()).toContain('Sunucu şu an yanıt veremiyor')
    } finally {
      vi.useRealTimers()
    }
  })

  // A retry during the wait would only be refused again.
  it('offers no retry while the wait runs', () => {
    const w = mount(ErrorBanner, { props: { error: new ApiError(429, 'RATE_LIMITED', 'x', { retry_after: 3 }), retry: true } })
    expect(w.find('[data-test="retry"]').exists()).toBe(false)
    w.unmount()
  })

  // Without a wait in the answer the text has no number and no placeholder.
  it('says "biraz sonra" when the wait is unknown', () => {
    const w = mount(ErrorBanner, { props: { error: new ApiError(429, 'RATE_LIMITED', 'x') } })
    expect(w.text()).toContain('Biraz sonra tekrar deneyin')
    expect(w.text()).not.toMatch(/[{}]/)
  })

  // A screen reader reads an alert again when its text changes; the ticking
  // seconds stay outside what it reads.
  it('keeps the text a screen reader reads still while the seconds tick', async () => {
    vi.useFakeTimers()
    try {
      const w = mount(ErrorBanner, { props: { error: new ApiError(429, 'RATE_LIMITED', 'x', { retry_after: 3 }) } })
      const spoken = () => {
        const el = w.find('[role="alert"]').element.cloneNode(true) as HTMLElement
        el.querySelectorAll('[aria-hidden="true"]').forEach((n) => n.remove())
        return trimSpace(el.textContent ?? '')
      }
      const before = spoken()
      expect(before).toContain('3 sn sonra')
      await vi.advanceTimersByTimeAsync(1000)
      expect(w.text()).toContain('2 sn sonra')
      expect(spoken()).toBe(before)
    } finally {
      vi.useRealTimers()
    }
  })

  // The audience and the content panels drop the whole error box when the
  // wait is over, not only its text.
  it('takes the error box of both panels away when the wait is over', async () => {
    vi.useFakeTimers({ toFake: ['setInterval', 'clearInterval'] })
    try {
      const { w } = await campaign({
        [`POST /api/campaigns/${id}/segment`]: [failure(429, 'RATE_LIMITED', { retry_after: 2 })],
        [`POST /api/campaigns/${id}/content`]: [failure(429, 'RATE_LIMITED', { retry_after: 2 })],
      })
      await w.find('[data-test="generate-segment"]').trigger('click')
      await flushPromises()
      await w.find('[data-test="generate-content"]').trigger('click')
      await flushPromises()
      expect(w.find('[data-test="segment-error"]').exists()).toBe(true)
      expect(w.find('[data-test="content-error"]').exists()).toBe(true)
      await vi.advanceTimersByTimeAsync(2000)
      expect(w.find('[data-test="segment-error"]').exists()).toBe(false)
      expect(w.find('[data-test="content-error"]').exists()).toBe(false)
    } finally {
      vi.useRealTimers()
    }
  })
})

describe('content editor (R8d)', () => {
  it('shows the characters left, and refuses to save or approve past the limit', async () => {
    const { w } = await campaign({})
    const used = Number(w.find('[data-test="count-sms_text"]').text().split(' / ')[0])
    expect(w.find('[data-test="remaining-sms_text"]').text()).toBe(`${160 - used} karakter kaldı`)
    await w.find('[data-test="edit-sms_text"]').setValue('{{first_name}} ' + 'a'.repeat(150))
    expect(w.find('[data-test="remaining-sms_text"]').text()).toContain('aşıyor')
    expect(w.find('[data-test="save-content"]').attributes('disabled')).toBeDefined()
    expect(w.find('[data-test="approve"]').attributes('disabled')).toBeDefined()
    expect(w.find('[data-test="unsaved-content"]').exists()).toBe(true)
  })

  // Saving ends the unsaved state: approval opens again.
  it('opens approval again once the edit is saved', async () => {
    const texts = { ...content.content, sms_text: 'Merhaba {{first_name}}, yeni' }
    const saved = { ...detail, version: 4, content: { ...content, id: 'c2', seq: 2, source: 'human', content: texts } }
    const { w } = await campaign({ [`PUT /api/campaigns/${id}/content`]: [ok(saved)] })
    await w.find('[data-test="edit-sms_text"]').setValue(texts.sms_text)
    expect(w.find('[data-test="approve"]').attributes('disabled')).toBeDefined()
    await w.find('[data-test="content-editor"]').trigger('submit')
    await flushPromises()
    expect(w.find('[data-test="unsaved-content"]').exists()).toBe(false)
    expect(w.find('[data-test="approve"]').attributes('disabled')).toBeUndefined()
  })

  // R13: what goes out is the approved text; while the editor shows another,
  // unsaved one, the send waits and says why.
  it('holds the send of an approved campaign while the editor has unsaved changes', async () => {
    const approval = { approved_at: '2026-11-30T10:00:00Z', approved_by: 'demo-operator', accepted_warnings: [], note: '' }
    const { w } = await campaign({ [`GET /api/campaigns/${id}`]: [ok({ ...detail, status: 'approved', approval })] })
    expect(w.find('[data-test="open-send"]').attributes('disabled')).toBeUndefined()
    await w.find('[data-test="edit-sms_text"]').setValue('Merhaba {{first_name}}, değişti')
    expect(w.find('[data-test="open-send"]').attributes('disabled')).toBeDefined()
    expect(w.find('[data-test="unsaved-content"]').text()).toContain('onaylanan')
  })
})

describe('another campaign opened meanwhile', () => {
  const other = '99999999-8888-4777-8666-555555555555'
  const otherDetail = { ...detail, id: other, brief: 'Ankara için ayrı bir kampanya.', version: 7 }

  // A late answer for the campaign left behind never lands on the page of
  // the one opened since; that page is not busy with the other's work.
  it('keeps a late audience answer of the old campaign off the new page', async () => {
    let answer!: (r: Reply) => void
    const late = new Promise<Reply>((resolve) => {
      answer = resolve
    })
    const { w } = await campaign({
      [`POST /api/campaigns/${id}/segment`]: [late],
      [`GET /api/campaigns/${other}`]: [ok(otherDetail)],
    })
    await w.find('[data-test="generate-segment"]').trigger('click')
    await flushPromises()
    await w.setProps({ id: other })
    await flushPromises()
    expect(w.text()).toContain('Ankara için ayrı bir kampanya.')
    expect(w.find('[data-test="generate-segment"]').attributes('disabled')).toBeUndefined()

    answer(ok({ ...detail, version: 4 }))
    await flushPromises()
    expect(w.text()).toContain('Ankara için ayrı bir kampanya.')
    expect(w.text()).toContain('sürüm 7')
  })

  it('keeps the old campaign content stream off the new page', async () => {
    const s = eventStream()
    const { w } = await campaign({
      [`POST /api/campaigns/${id}/content`]: [s.response],
      [`GET /api/campaigns/${other}`]: [ok(otherDetail)],
    })
    await w.find('[data-test="generate-content"]').trigger('click')
    s.send('started', { campaign_id: id })
    s.send('attempt', { n: 1, kind: 'initial', wait_ms: 0 })
    s.send('field_delta', { n: 1, field: 'sms_text', text: 'Eski kampanyanın taslağı' })
    await flushPromises()
    expect(w.find('[data-test="draft-sms_text"]').text()).toBe('Eski kampanyanın taslağı')

    await w.setProps({ id: other })
    await flushPromises()
    expect(w.find('[data-test="draft-sms_text"]').exists()).toBe(false)

    s.send('result', { ...detail, version: 9 })
    s.close()
    await flushPromises()
    expect(w.text()).toContain('Ankara için ayrı bir kampanya.')
    expect(w.text()).toContain('sürüm 7')
    expect(w.find('[data-test="content-error"]').exists()).toBe(false)
  })
})
