import { flushPromises, mount } from '@vue/test-utils'
import { createPinia } from 'pinia'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { createMemoryHistory } from 'vue-router'

import { SSEParser, type SSEEvent } from '../api/sse'
import { createAppRouter } from '../router'
import vectors from '../shared/text-vectors.json'
import { fieldLength, worstCaseLength } from '../text/count'
import CampaignView from '../views/CampaignView.vue'
import { meta } from './helpers'

afterEach(() => vi.unstubAllGlobals())

const id = '11111111-2222-4333-8444-555555555555'

const segment = {
  id: '22222222-3333-4444-8555-666666666666',
  seq: 1,
  source: 'human',
  rule: {
    schema_version: 'segment.v1',
    status: 'ok',
    reason: '',
    conditions: [{ field: 'city', op: 'in', values: ['istanbul'] }],
    unmapped: [],
    channel_hint: 'none',
  },
  counts: {
    as_of: '2026-11-30T09:00:00Z',
    total_users: 5000,
    matched: 291,
    sms: { reachable: 192, excluded: { no_consent: 90, invalid_contact: 8, duplicate_address: 1 } },
    email: { reachable: 215, excluded: { no_consent: 68, invalid_contact: 7, duplicate_address: 1 } },
  },
  warnings: [],
  created_at: '2026-11-30T09:00:00Z',
}

const env = {
  sms_footer: '',
  variables: vectors.content_variables,
  bounds: { sms: { first_name: 40, last_name: 9, city: 10 }, email: { first_name: 40, last_name: 9, city: 10 } },
}

const detail = {
  id,
  brief: 'Sepette ürün bırakanlara %30 indirim hatırlatması gönder.',
  channels: ['sms', 'email'],
  cta_url: null,
  status: 'draft',
  version: 2,
  created_at: '2026-11-30T09:00:00Z',
  updated_at: '2026-11-30T09:00:00Z',
  send_started_at: null,
  completed_at: null,
  generation: { in_progress: false },
  segment,
  content: null,
  content_env: env,
}

const savedContent = (texts: Record<string, string>, warnings: unknown[] = []) => ({
  id: '33333333-4444-4555-8666-777777777777',
  seq: 1,
  source: 'llm',
  content: texts,
  warnings,
  lengths: { sms: 0, subject: 0, body: 0 },
  digest: 'x'.repeat(64),
  created_at: '2026-11-30T09:00:00Z',
})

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
    response: new Response(body, { status: 200, headers: { 'Content-Type': 'text/event-stream' } }),
    send(event: string, data: unknown) {
      ctrl.enqueue(enc.encode(`event: ${event}\ndata: ${JSON.stringify(data)}\n\n`))
    },
    close() {
      ctrl.close()
    },
  }
}

function stub(details: unknown[], stream?: ReturnType<typeof eventStream>) {
  const sent: { method: string; url: string }[] = []
  vi.stubGlobal('fetch', async (url: string, init: RequestInit = {}) => {
    const method = init.method ?? 'GET'
    sent.push({ method, url })
    if (url === '/api/meta') return new Response(JSON.stringify(meta), { status: 200 })
    if (method === 'GET' && url === `/api/campaigns/${id}`) {
      const body = details.length > 1 ? details.shift() : details[0]
      return new Response(JSON.stringify(body), { status: 200, headers: { ETag: '"2"' } })
    }
    if (method === 'POST' && url === `/api/campaigns/${id}/content` && stream) return stream.response
    return new Response(JSON.stringify({ error: { code: 'NOT_FOUND', message: 'x' } }), { status: 404 })
  })
  return sent
}

async function render() {
  const router = createAppRouter(createMemoryHistory())
  await router.push(`/kampanyalar/${id}`)
  const w = mount(CampaignView, { props: { id }, global: { plugins: [router, createPinia()] } })
  await flushPromises()
  return w
}

describe('SSEParser', () => {
  const text =
    'event: started\ndata: {"campaign_id":"x"}\n\n: ping\n\n' +
    'event: field_delta\r\ndata: {"n":1,"field":"sms_text","text":"Mer\\nhaba"}\r\n\r\n' +
    'event: result\ndata: {"a":1}\ndata: {"b":2}\n\n'
  const want: SSEEvent[] = [
    { event: 'started', data: '{"campaign_id":"x"}' },
    { event: 'field_delta', data: '{"n":1,"field":"sms_text","text":"Mer\\nhaba"}' },
    { event: 'result', data: '{"a":1}\n{"b":2}' },
  ]

  it('gives the same events at every split point', () => {
    for (let i = 0; i <= text.length; i++) {
      const p = new SSEParser()
      expect([...p.push(text.slice(0, i)), ...p.push(text.slice(i))]).toEqual(want)
    }
  })
})

describe('worst-case counter', () => {
  // R8b: the editor counts like the backend validator (shared vectors).
  it.each(vectors.worst_case)('measures $name', ({ template, bounds, footer, length }) => {
    expect(worstCaseLength(template, bounds as Record<string, number>, footer, vectors.content_variables)).toBe(length)
  })
})

describe('field length', () => {
  // R8b, R9: the editor measures a text the way the server checks it (shared
  // vectors): trimmed, the subject on one line, canonical variables, the body
  // at least as written.
  it.each(vectors.field_length)('measures $name', ({ field, text, bounds, footer, length }) => {
    expect(fieldLength(field, text, bounds as Record<string, number>, footer, vectors.content_variables)).toBe(length)
  })
})

/** Like stub, with a queue of streams, the If-Match sent and a preview. */
function stubSeq(details: unknown[], streams: ReturnType<typeof eventStream>[], preview?: unknown) {
  const sent: { method: string; url: string; ifMatch: string | null }[] = []
  vi.stubGlobal('fetch', async (url: string, init: RequestInit = {}) => {
    const method = init.method ?? 'GET'
    sent.push({ method, url, ifMatch: new Headers(init.headers).get('If-Match') })
    if (url === '/api/meta') return new Response(JSON.stringify(meta), { status: 200 })
    if (method === 'GET' && url === `/api/campaigns/${id}`) {
      const body = details.length > 1 ? details.shift() : details[0]
      return new Response(JSON.stringify(body), { status: 200 })
    }
    if (method === 'GET' && url.startsWith(`/api/campaigns/${id}/preview`) && preview) {
      return new Response(JSON.stringify(preview), { status: 200 })
    }
    const next = streams.shift()
    if (method === 'POST' && url === `/api/campaigns/${id}/content` && next) return next.response
    return new Response(JSON.stringify({ error: { code: 'NOT_FOUND', message: 'x' } }), { status: 404 })
  })
  return sent
}

const line = (r: { method: string; url: string; ifMatch: string | null }) => `${r.method} ${r.url}${r.ifMatch ? ' ' + r.ifMatch : ''}`

describe('content retry', () => {
  // D13, R39c: after a version conflict "Tekrar dene" reads the campaign
  // again instead of sending the same stale version once more.
  it('reloads instead of generating again after a version conflict', async () => {
    const s = eventStream()
    const sent = stubSeq([detail, { ...detail, version: 3 }], [s])
    const w = await render()
    await w.find('[data-test="generate-content"]').trigger('click')
    s.send('started', { campaign_id: id })
    s.send('error', { code: 'VERSION_CONFLICT', message: 'x', params: { current_version: 3 } })
    s.close()
    await flushPromises()
    const before = sent.length
    await w.find('[data-test="content-error"] button').trigger('click')
    await flushPromises()
    expect(sent.slice(before).map(line)).toEqual([`GET /api/campaigns/${id}`])
    expect(w.find('[data-test="content-error"]').exists()).toBe(false)
  })

  // R7d, D13: a stream that broke is retried with the version read first.
  it('retries a broken stream with the version it reads first', async () => {
    const first = eventStream()
    const second = eventStream()
    const sent = stubSeq([detail, { ...detail, version: 3 }], [first, second])
    const w = await render()
    await w.find('[data-test="generate-content"]').trigger('click')
    first.send('started', { campaign_id: id })
    first.close()
    await flushPromises()
    expect(w.find('[data-test="content-error"]').exists()).toBe(true)
    const before = sent.length
    await w.find('[data-test="content-error"] button').trigger('click')
    await flushPromises()
    expect(sent.slice(before).map(line)).toEqual([`GET /api/campaigns/${id}`, `POST /api/campaigns/${id}/content "3"`])
  })

  // R7c: when the broken stream had saved its result after all, the fresh
  // campaign shows it and no new (paid) generation starts.
  it('shows a result the broken stream had saved', async () => {
    const first = eventStream()
    const saved = { ...detail, version: 3, content: savedContent({ sms_text: 'Kaydedildi', email_subject: 'Konu', email_body: 'Gövde' }) }
    const sent = stubSeq([detail, saved], [first])
    const w = await render()
    await w.find('[data-test="generate-content"]').trigger('click')
    first.send('started', { campaign_id: id })
    first.close()
    await flushPromises()
    const before = sent.length
    await w.find('[data-test="content-error"] button').trigger('click')
    await flushPromises()
    expect(sent.slice(before).map(line)).toEqual([`GET /api/campaigns/${id}`])
    expect(w.find('[data-test="content-error"]').exists()).toBe(false)
    expect(w.find('[data-test="content-provenance"]').exists()).toBe(true)
  })
})

describe('content editor and preview', () => {
  // R9b, D22: the body counts at least as written: {{last_name}} is 13 code
  // points even when the longest last name has 9.
  it('counts the body at least as written', async () => {
    stubSeq([{ ...detail, version: 3, content: savedContent({ sms_text: 'abc', email_subject: 'Konu', email_body: '{{last_name}}' }) }], [])
    const w = await render()
    expect(w.find('[data-test="count-email_body"]').text()).toBe('13 / 5000')
  })

  // R9a: the subject is measured on one line, as the server stores it.
  it('counts the subject on one line', async () => {
    stubSeq([{ ...detail, version: 3, content: savedContent({ sms_text: 'abc', email_subject: 'Konu', email_body: 'Gövde' }) }], [])
    const w = await render()
    await w.find('[data-test="edit-email_subject"]').setValue('  Sepette   indirim  ')
    expect(w.find('[data-test="count-email_subject"]').text()).toBe('15 / 80')
  })

  // R8e, Y25: the part count includes the footer the SMS goes out with.
  it('gives the SMS parts with the footer', async () => {
    const withFooter = { ...env, sms_footer: 'RET yaz 4609' }
    stubSeq([{ ...detail, version: 3, content_env: withFooter, content: savedContent({ sms_text: 'a'.repeat(150), email_subject: 'Konu', email_body: 'Gövde' }) }], [])
    const w = await render()
    expect(w.find('[data-test="sms-info"]').text()).toContain('2 parça')
  })

  // R30b: recipient data stays text in the preview: the recipient list and
  // the rendered message.
  it('renders recipient names as text', async () => {
    const evil = '<img src=x onerror="alert(1)">'
    const rendered = { sms: `${evil}, sepetin seni bekliyor`, sms_length: 60, email_subject: `${evil}, %30`, email_body: `Merhaba ${evil}`, subject_length: 40, body_length: 40 }
    const preview = { worst_case: rendered, recipient: { ...rendered, user_id: 11 }, recipients: [{ id: 11, first_name: evil, last_name: 'Test' }] }
    stubSeq([{ ...detail, version: 3, content: savedContent({ sms_text: 'abc', email_subject: 'Konu', email_body: 'Gövde' }) }], [], preview)
    const w = await render()
    await w.find('[data-test="preview-load"]').trigger('click')
    await flushPromises()
    await w.find('[data-test="preview-recipient"]').setValue('11')
    await flushPromises()
    expect(w.find('img').exists()).toBe(false)
    expect(w.find('[data-test="preview-recipient"]').text()).toContain(evil)
    expect(w.find('[data-test="preview-sms"]').text()).toContain(evil)
    expect(w.find('[data-test="preview-body"]').text()).toContain(evil)
  })
})

describe('content generation', () => {
  it('needs an audience first', async () => {
    stub([{ ...detail, segment: null, content_env: null }])
    const w = await render()
    expect(w.find('[data-test="generate-content"]').attributes('disabled')).toBeDefined()
  })

  // R7b: "hazırlanıyor" until the first piece, then the draft grows piece by
  // piece.
  it('shows the draft as it streams', async () => {
    const s = eventStream()
    stub([detail], s)
    const w = await render()
    await w.find('[data-test="generate-content"]').trigger('click')
    s.send('started', { campaign_id: id })
    s.send('attempt', { n: 1, kind: 'initial', wait_ms: 0 })
    await flushPromises()
    expect(w.find('[data-test="content-waiting"]').exists()).toBe(true)
    const seen = new Set<string>()
    for (const piece of ['{{first_name}}', ', sepetin', ' seni', ' bekliyor', '! %30', ' indirim']) {
      s.send('field_delta', { n: 1, field: 'sms_text', text: piece })
      await flushPromises()
      seen.add(w.find('[data-test="draft-sms_text"]').text())
    }
    expect(seen.size).toBeGreaterThanOrEqual(5)
    expect(w.find('[data-test="content-waiting"]').exists()).toBe(false)
    expect(w.find('[data-test="generate-content"]').attributes('disabled')).toBeDefined()
  })

  // R7c, R25: a discarded draft disappears, with a note; the next call
  // starts from empty.
  it('clears a discarded draft', async () => {
    const s = eventStream()
    stub([detail], s)
    const w = await render()
    await w.find('[data-test="generate-content"]').trigger('click')
    s.send('started', { campaign_id: id })
    s.send('attempt', { n: 1, kind: 'initial', wait_ms: 0 })
    s.send('field_delta', { n: 1, field: 'sms_text', text: 'eski taslak' })
    s.send('draft_discarded', { n: 1, reason: 'invalid', errors: [{ path: '/sms_text', code: 'SMS_TOO_LONG', params: { length: 190, limit: 160 } }] })
    s.send('attempt', { n: 2, kind: 'repair', wait_ms: 0 })
    s.send('field_delta', { n: 2, field: 'sms_text', text: 'yeni' })
    await flushPromises()
    expect(w.find('[data-test="draft-sms_text"]').text()).toBe('yeni')
    expect(w.find('[data-test="draft-discarded"]').text()).toContain('SMS en kötü durumda 190 karakter')
  })

  // R7c: the note says why the draft went away. A stream that broke off or
  // UX: while the model writes, the page says so and the draft streams into
  // the same SMS bubble and e-mail card the editor shows afterwards, so the
  // layout does not jump when the result arrives.
  it('shows the model writing into the preview shapes', async () => {
    const s = eventStream()
    stub([detail], s)
    const w = await render()
    await w.find('[data-test="generate-content"]').trigger('click')
    s.send('started', { campaign_id: id })
    s.send('attempt', { n: 1, kind: 'initial', wait_ms: 0 })
    s.send('field_delta', { n: 1, field: 'sms_text', text: '{{first_name}}, sepetin' })
    await flushPromises()
    expect(w.find('[data-test="content-status"]').text()).toContain('Model metni yazıyor')
    s.send('field_delta', { n: 1, field: 'sms_text', text: ' seni bekliyor!' })
    await flushPromises()
    const bubble = w.find('[data-test="live-sms"]')
    expect(bubble.find('[data-test="draft-sms_text"]').text()).toBe('Ad, sepetin seni bekliyor!')
    expect(bubble.find('[data-test="var-first_name"]').text()).toBe('Ad')
    // Review 2 #3: the same two-column frame while streaming and after.
    expect(bubble.element.closest('.compose')).not.toBeNull()
    s.send('result', { ...detail, version: 3, content: savedContent({ sms_text: '{{first_name}}, sepetin seni bekliyor!', email_subject: 'Konu', email_body: 'Gövde' }) })
    s.close()
    await flushPromises()
    expect(w.find('[data-test="live-sms"]').element.closest('.compose')).not.toBeNull()
  })

  // UX: the SMS note is plain Turkish, not encoding names.
  it('explains the SMS parts without technical terms', async () => {
    stub([{ ...detail, version: 3, content: savedContent({ sms_text: 'Şimdi alışverişe başla', email_subject: 'Konu', email_body: 'Gövde' }) }])
    const w = await render()
    const info = w.find('[data-test="sms-info"]').text()
    expect(info).not.toMatch(/UCS|GSM/)
    expect(info).toContain('Türkçe')
    expect(info).toContain('1 parça')
  })

  // Review 2 #7: no part count for an empty SMS; with a personal field the
  // count is a minimum, the names can raise it.
  it('gives the part count only when it means something', async () => {
    stub([{ ...detail, version: 3, content: savedContent({ sms_text: '{{first_name}}, sepetin bekliyor', email_subject: 'Konu', email_body: 'Gövde' }) }])
    const w = await render()
    expect(w.find('[data-test="sms-info"]').text()).toContain('en az 1 parça')
    await w.find('[data-test="edit-sms_text"]').setValue('')
    expect(w.find('[data-test="sms-info"]').exists()).toBe(false)
  })

  // Review 2 #2: text written by hand is not thrown away by a generation.
  it('does not generate over unsaved handwritten text', async () => {
    stub([detail])
    const w = await render()
    await w.find('[data-test="write-content"]').trigger('click')
    expect(w.find('[data-test="generate-content"]').attributes('disabled')).toBeUndefined()
    await w.find('[data-test="edit-sms_text"]').setValue('Kendi metnim')
    expect(w.find('[data-test="generate-content"]').attributes('disabled')).toBeDefined()
  })

  // UX: personal fields are added with a click; the template syntax stays
  // out of the person's way.
  it('inserts a personal field where the cursor is', async () => {
    stub([{ ...detail, version: 3, content: savedContent({ sms_text: 'Merhaba !', email_subject: 'Konu', email_body: 'Gövde' }) }])
    const w = await render()
    const sms = w.find('[data-test="edit-sms_text"]')
    const el = sms.element as HTMLTextAreaElement
    el.focus()
    el.setSelectionRange(8, 8)
    await sms.trigger('focus')
    await w.find('[data-test="insert-first_name"]').trigger('click')
    expect(el.value).toBe('Merhaba {{first_name}}!')
  })

  // ran out of time was cut, not invalid; saying "invalid" would blame the
  // text for a connection problem.
  it('says a draft that broke off was cut, not invalid', async () => {
    const s = eventStream()
    stub([detail], s)
    const w = await render()
    await w.find('[data-test="generate-content"]').trigger('click')
    s.send('started', { campaign_id: id })
    s.send('attempt', { n: 1, kind: 'initial', wait_ms: 0 })
    s.send('field_delta', { n: 1, field: 'sms_text', text: 'yarım' })
    s.send('draft_discarded', { n: 1, reason: 'retryable_error', errors: [] })
    await flushPromises()
    const note = w.find('[data-test="draft-discarded"]').text()
    expect(note).toContain('1. taslak yarıda kesildi')
    expect(note).not.toContain('geçersiz')

    s.send('attempt', { n: 2, kind: 'retry', wait_ms: 0 })
    s.send('draft_discarded', { n: 2, reason: 'timeout', errors: [] })
    await flushPromises()
    expect(w.find('[data-test="draft-discarded"]').text()).toContain('2. taslak yarıda kesildi')

    s.send('attempt', { n: 3, kind: 'retry', wait_ms: 0 })
    s.send('draft_discarded', { n: 3, reason: 'invalid', errors: [] })
    await flushPromises()
    expect(w.find('[data-test="draft-discarded"]').text()).toContain('3. taslak geçersizdi')
  })

  // R7d: an error replaces the draft with a Turkish message and a retry.
  it('replaces the draft with the error', async () => {
    const s = eventStream()
    stub([detail], s)
    const w = await render()
    await w.find('[data-test="generate-content"]').trigger('click')
    s.send('started', { campaign_id: id })
    s.send('field_delta', { n: 1, field: 'sms_text', text: 'yarım' })
    s.send('error', { code: 'LLM_UNAVAILABLE', message: 'x', params: { attempts: 3 } })
    s.close()
    await flushPromises()
    expect(w.find('[data-test="draft-sms_text"]').exists()).toBe(false)
    const err = w.find('[data-test="content-error"]')
    expect(err.text()).toContain('Dil modeli şu an yanıt vermiyor')
    expect(err.find('button').text()).toBe('Tekrar dene')
  })

  // R25c: when the model cannot write the content, the person can: the
  // editor opens empty, its texts go through the server's checks and become
  // the campaign's content.
  it('lets the content be written by hand after a failed generation', async () => {
    const s = eventStream()
    const texts = {
      sms_text: '{{first_name}}, sepetin seni bekliyor!',
      email_subject: 'Sepetin seni bekliyor',
      email_body: 'Merhaba {{first_name}},\n\nSepetin seni bekliyor.',
    }
    const written = { ...detail, version: 3, content: { ...savedContent(texts), source: 'human' } }
    const sent: { method: string; url: string; ifMatch: string | null; body: unknown }[] = []
    vi.stubGlobal('fetch', async (url: string, init: RequestInit = {}) => {
      const method = init.method ?? 'GET'
      sent.push({ method, url, ifMatch: new Headers(init.headers).get('If-Match'), body: init.body ? JSON.parse(String(init.body)) : null })
      if (url === '/api/meta') return new Response(JSON.stringify(meta), { status: 200 })
      if (method === 'GET' && url === `/api/campaigns/${id}`) return new Response(JSON.stringify(detail), { status: 200 })
      if (method === 'POST' && url === `/api/campaigns/${id}/content`) return s.response
      if (method === 'PUT' && url === `/api/campaigns/${id}/content`) return new Response(JSON.stringify(written), { status: 200 })
      return new Response(JSON.stringify({ error: { code: 'NOT_FOUND', message: 'x' } }), { status: 404 })
    })
    const w = await render()
    await w.find('[data-test="generate-content"]').trigger('click')
    s.send('started', { campaign_id: id })
    s.send('error', { code: 'LLM_OUTPUT_INVALID', message: 'x', params: { attempts: 3 } })
    s.close()
    await flushPromises()
    await w.find('[data-test="write-content"]').trigger('click')
    await w.find('[data-test="edit-sms_text"]').setValue(texts.sms_text)
    await w.find('[data-test="edit-email_subject"]').setValue(texts.email_subject)
    await w.find('[data-test="edit-email_body"]').setValue(texts.email_body)
    await w.find('[data-test="content-editor"]').trigger('submit')
    await flushPromises()
    const put = sent.find((r) => r.method === 'PUT')
    expect(put?.url).toBe(`/api/campaigns/${id}/content`)
    expect(put?.ifMatch).toBe('"2"')
    expect(put?.body).toEqual(texts)
    expect(w.find('[data-test="content-provenance"]').text()).toContain('Elle yazıldı')
  })

  // R30b: markup from the model stays text, in the draft and in the result.
  it('renders markup as text', async () => {
    const evil = '<img src=x onerror="alert(1)">'
    const s = eventStream()
    stub([detail], s)
    const w = await render()
    await w.find('[data-test="generate-content"]').trigger('click')
    s.send('started', { campaign_id: id })
    s.send('field_delta', { n: 1, field: 'email_body', text: evil })
    await flushPromises()
    expect(w.find('img').exists()).toBe(false)
    expect(w.find('[data-test="draft-email_body"]').text()).toBe(evil)
    s.send('result', { ...detail, version: 3, content: savedContent({ sms_text: evil, email_subject: 'Konu', email_body: evil }) })
    s.close()
    await flushPromises()
    expect(w.find('img').exists()).toBe(false)
  })

  // R12, user request: the warnings of the saved content, in Turkish, with
  // their values.
  it('lists the R12 warnings', async () => {
    const warnings = [
      { id: 'a', code: 'PERCENT_NOT_IN_BRIEF', params: { field: 'sms_text', value: '%50' } },
      { id: 'b', code: 'OFFER_MISSING', params: { channel: 'sms', value: '%30' } },
      { id: 'c', code: 'URL_NOT_IN_BRIEF', params: { field: 'email_body', value: 'kampanya.example.com/sepet' } },
    ]
    stub([{ ...detail, version: 3, content: savedContent({ sms_text: '%50 indirim', email_subject: 'Konu', email_body: 'Gövde' }, warnings) }])
    const w = await render()
    const list = w.find('[data-test="content-warnings"]')
    expect(list.find('[data-test="content-warning-PERCENT_NOT_IN_BRIEF"]').text()).toContain('%50')
    expect(list.find('[data-test="content-warning-OFFER_MISSING"]').text()).toContain('%30')
    expect(list.find('[data-test="content-warning-URL_NOT_IN_BRIEF"]').text()).toContain('kampanya.example.com/sepet')
  })

  // Y4, R8d: the SMS counter measures the worst case of the audience.
  it('counts the SMS in the worst case', async () => {
    stub([{ ...detail, version: 3, content: savedContent({ sms_text: '{{first_name}} abc', email_subject: 'Konu', email_body: 'Gövde' }) }])
    const w = await render()
    expect(w.find('[data-test="count-sms_text"]').text()).toBe('44 / 160')
    await w.find('[data-test="edit-sms_text"]').setValue('{{first_name}} abcdef')
    expect(w.find('[data-test="count-sms_text"]').text()).toBe('47 / 160')
  })
})
