import { flushPromises, mount } from '@vue/test-utils'
import { createPinia } from 'pinia'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { createMemoryHistory } from 'vue-router'

import type { Warning } from '../api/types'
import { fieldMessageAt } from '../i18n/errors'
import { contentWarningText } from '../i18n/tr'
import { createAppRouter } from '../router'
import vectors from '../shared/text-vectors.json'
import CampaignView from '../views/CampaignView.vue'
import { meta } from './helpers'

// D30, R54: content per user language. A campaign can also write in
// English; the English set is edited in its own tab, streams into it, and an
// English-speaking recipient's preview says so.

afterEach(() => vi.unstubAllGlobals())

const id = '11111111-2222-4333-8444-555555555555'
const counts = {
  as_of: '2026-12-02T06:00:00Z', total_users: 5000, matched: 291,
  sms: { reachable: 192, excluded: { no_consent: 90, invalid_contact: 8, duplicate_address: 1 } },
  email: { reachable: 215, excluded: { no_consent: 68, invalid_contact: 7, duplicate_address: 1 } },
}
const segment = {
  id: 's1', seq: 1, source: 'human', counts, warnings: [], created_at: '2026-12-02T06:00:00Z',
  rule: { schema_version: 'segment.v1', status: 'ok', reason: '', unmapped: [], channel_hint: 'none', conditions: [] },
}
const tr = { sms_text: '{{first_name}}, sepetinde %30 indirim!', email_subject: 'Sepetinde %30 indirim', email_body: 'Merhaba {{first_name}},' }
const en = { sms_text: '{{first_name}}, 30% off your cart!', email_subject: '30% off your cart', email_body: 'Hi {{first_name}},' }
const env = {
  sms_footer: '', variables: vectors.content_variables,
  variables_by_language: {
    tr: vectors.content_variables,
    en: [{ name: 'first_name', fallback: 'Valued customer' }, { name: 'last_name', fallback: '' }, { name: 'city', fallback: 'your city' }],
  },
  bounds: { sms: { first_name: 10, last_name: 9, city: 8 }, email: { first_name: 10, last_name: 9, city: 8 } },
}
const contentVersion = (variants: Record<string, typeof en> = { en }) => ({
  id: 'c1', seq: 1, source: 'llm', content: tr, variants, warnings: [], lengths: { sms: 40, subject: 21, body: 24 },
  digest: 'x'.repeat(64), created_at: '2026-12-02T06:00:00Z',
})
const base = {
  id, brief: 'Sepette ürün bırakanlara %30 indirim hatırlatması gönder.', channels: ['sms', 'email'], cta_url: null,
  status: 'draft', version: 3, created_at: '2026-12-02T06:00:00Z', updated_at: '2026-12-02T06:00:00Z',
  send_started_at: null, completed_at: null, generation: { in_progress: false }, segment, content: null,
  content_env: env, approval: null, schedule: null, content_languages: ['tr', 'en'],
  readiness: { ready: true, blockers: [], warnings: [] },
}

type Sent = { method: string; url: string; body: unknown }
function stub(gets: unknown[], answer: (method: string, url: string) => Response | null = () => null): Sent[] {
  const sent: Sent[] = []
  vi.stubGlobal('fetch', async (url: string, init: RequestInit = {}) => {
    const method = init.method ?? 'GET'
    sent.push({ method, url, body: init.body ? JSON.parse(String(init.body)) : null })
    if (url === '/api/meta') return new Response(JSON.stringify(meta))
    const a = answer(method, url)
    if (a) return a
    if (method === 'GET' && url === `/api/campaigns/${id}`) {
      const body = gets.length > 1 ? gets.shift() : gets[0]
      return new Response(JSON.stringify(body), { status: 200, headers: { ETag: '"3"' } })
    }
    return new Response(JSON.stringify({ calls: [] }), { status: 200 })
  })
  return sent
}

async function page() {
  const router = createAppRouter(createMemoryHistory())
  await router.push(`/kampanyalar/${id}`)
  const w = mount(CampaignView, { props: { id }, global: { plugins: [router, createPinia()] } })
  await flushPromises()
  return w
}

describe('the language option', () => {
  it('turns English on with a PATCH and turns back on an error', async () => {
    const sent = stub([{ ...base, content_languages: ['tr'] }], (method) =>
      method === 'PATCH' ? new Response(JSON.stringify({ error: { code: 'VERSION_CONFLICT', message: 'x' } }), { status: 409 }) : null,
    )
    const w = await page()
    const box = w.find('[data-test="language-en"]')
    expect((box.element as HTMLInputElement).checked).toBe(false)
    await box.setValue(true)
    await flushPromises()
    const patch = sent.find((s) => s.method === 'PATCH')
    expect(patch?.body).toEqual({ content_languages: ['tr', 'en'] })
    expect((w.find('[data-test="language-en"]').element as HTMLInputElement).checked).toBe(false)
  })
})

describe('the English set', () => {
  it('has its own tab, and saving sends both sets', async () => {
    const saved = { ...base, version: 4, content: contentVersion() }
    const sent = stub([{ ...base, content: contentVersion() }], (method) =>
      method === 'PUT' ? new Response(JSON.stringify(saved), { status: 200, headers: { ETag: '"4"' } }) : null,
    )
    const w = await page()
    expect(w.find('[data-test="edit-sms_text"]').element).toHaveProperty('value', tr.sms_text)
    await w.find('[data-test="set-tab-en"]').trigger('click')
    expect(w.find('[data-test="edit-sms_text"]').element).toHaveProperty('value', en.sms_text)
    expect(w.find('[data-test="live-sms"]').text()).toContain('30% off')
    await w.find('[data-test="edit-sms_text"]').setValue('{{first_name}}, 30% off today!')
    // The tab with an unsaved change is marked.
    expect(w.find('[data-test="set-tab-en"]').text()).toContain('•')
    // Review V1 #9: with both sets filled, the button is usable.
    expect(w.find('[data-test="save-content"]').attributes('disabled')).toBeUndefined()
    await w.find('[data-test="content-editor"]').trigger('submit')
    await flushPromises()
    const put = sent.find((s) => s.method === 'PUT')
    expect(put?.body).toEqual({ ...tr, variants: { en: { ...en, sms_text: '{{first_name}}, 30% off today!' } } })
  })

  it('measures the English set with the English fallbacks', async () => {
    stub([{ ...base, content: contentVersion() }])
    const w = await page()
    await w.find('[data-test="set-tab-en"]').trigger('click')
    await w.find('[data-test="edit-sms_text"]').setValue('{{first_name}}')
    // "Valued customer" is 15 code points, the Turkish fallback 18.
    expect(w.find('[data-test="count-sms_text"]').text()).toBe('15 / 160')
  })

  it('is marked as missing when the campaign writes English but the content has none', async () => {
    stub([{ ...base, content: contentVersion({}), readiness: { ready: false, blockers: [{ code: 'CONTENT_SETS_INCOMPLETE', params: { missing: ['en'] } }], warnings: [] } }])
    const w = await page()
    expect(w.find('[data-test="set-tab-en"]').text()).toContain('eksik')
    expect(w.find('[data-test="summary-blockers"]').text()).toContain('Eksik metin: İngilizce')
  })
})

describe('streaming', () => {
  it('writes the English fields into the English tab', async () => {
    const enc = new TextEncoder()
    let ctrl!: ReadableStreamDefaultController<Uint8Array>
    const body = new ReadableStream<Uint8Array>({ start: (c) => { ctrl = c } })
    const send = (event: string, data: unknown) => ctrl.enqueue(enc.encode(`event: ${event}\ndata: ${JSON.stringify(data)}\n\n`))
    stub([base], (method, url) =>
      method === 'POST' && url.endsWith('/content') ? new Response(body, { status: 200, headers: { 'Content-Type': 'text/event-stream' } }) : null,
    )
    const w = await page()
    await w.find('[data-test="generate-content"]').trigger('click')
    send('started', { campaign_id: id })
    send('attempt', { n: 1, kind: 'initial', wait_ms: 0 })
    send('field_delta', { n: 1, field: 'sms_text', text: 'Türkçe' })
    send('field_delta', { n: 1, field: 'en__sms_text', text: 'English' })
    await flushPromises()
    // The tab of the set being written follows the stream.
    expect(w.find('[data-test="live-sms"]').text()).toContain('English')
    await w.find('[data-test="set-tab-tr"]').trigger('click')
    expect(w.find('[data-test="live-sms"]').text()).toContain('Türkçe')
  })
})

describe('warnings and preview', () => {
  it('names the English field in a warning', () => {
    const w = { id: 'PERCENT_NOT_IN_BRIEF:en/sms_text:percent:50', code: 'PERCENT_NOT_IN_BRIEF', params: { field: 'en/sms_text', value: '50%' } } as Warning
    expect(contentWarningText(w)).toContain('İngilizce SMS')
  })

  it('says a recipient gets the English text', async () => {
    stub([{ ...base, content: contentVersion() }], (_m, url) =>
      url.startsWith(`/api/campaigns/${id}/preview`)
        ? new Response(JSON.stringify({
          worst_case: { variant: 'tr', sms: 'x', sms_length: 1, email_subject: 's', email_body: 'b', subject_length: 1, body_length: 1 },
          recipient: { user_id: 7, variant: 'en', sms: 'Ada, 30% off', sms_length: 12, email_subject: '30% off', email_body: 'Hi Ada', subject_length: 7, body_length: 6 },
          recipients: [{ id: 7, first_name: 'Ada', last_name: 'Y' }],
        }))
        : null,
    )
    const w = await page()
    await w.find('[data-test="preview-load"]').trigger('click')
    await flushPromises()
    await w.find('[data-test="preview-recipient"]').setValue('7')
    await flushPromises()
    expect(w.find('[data-test="preview-variant"]').text()).toContain('İngilizce')
  })
})

describe('review V1', () => {
  // #1, #12: the option waits while an edit is unsaved or the model works.
  it('keeps the language option shut while an edit is unsaved', async () => {
    stub([{ ...base, content_languages: ['tr'], content: contentVersion({}) }])
    const w = await page()
    expect(w.find('[data-test="language-en"]').attributes('disabled')).toBeUndefined()
    await w.find('[data-test="edit-sms_text"]').setValue('Yeni metin')
    expect(w.find('[data-test="language-en"]').attributes('disabled')).toBeDefined()
  })

  it('keeps the language option shut while the model works', async () => {
    stub([{ ...base, content_languages: ['tr'], generation: { in_progress: true } }])
    const w = await page()
    expect(w.find('[data-test="language-en"]').attributes('disabled')).toBeDefined()
  })

  // #2: writing by hand, turning English on gives an empty English tab.
  it('gives the hand-written content an English tab when English is turned on', async () => {
    const withEN = { ...base, version: 4, content_languages: ['tr', 'en'], readiness: { ready: false, blockers: [{ code: 'CONTENT_REQUIRED' }], warnings: [] } }
    stub([{ ...base, content_languages: ['tr'], readiness: { ready: false, blockers: [{ code: 'CONTENT_REQUIRED' }], warnings: [] } }], (method) =>
      method === 'PATCH' ? new Response(JSON.stringify(withEN), { status: 200, headers: { ETag: '"4"' } }) : null,
    )
    const w = await page()
    await w.find('[data-test="write-content"]').trigger('click')
    expect(w.find('[data-test="set-tab-en"]').exists()).toBe(false)
    await w.find('[data-test="language-en"]').setValue(true)
    await flushPromises()
    await w.find('[data-test="set-tab-en"]').trigger('click')
    expect(w.find('[data-test="edit-sms_text"]').element).toHaveProperty('value', '')
  })

  // #5: a field error names its set.
  it('names the set of a field error', () => {
    expect(fieldMessageAt('/en/email_body', 'BODY_TOO_LONG', { length: 5001, limit: 5000 })).toMatch(/^İngilizce: /)
    expect(fieldMessageAt('/email_body', 'BODY_TOO_LONG', { length: 5001, limit: 5000 })).not.toMatch(/^İngilizce/)
  })
})

describe('A/B test (R53)', () => {
  it('turns the A/B test on with a PATCH', async () => {
    const sent = stub([{ ...base, ab_test: false }], (method) =>
      method === 'PATCH' ? new Response(JSON.stringify({ ...base, version: 4, ab_test: true }), { status: 200, headers: { ETag: '"4"' } }) : null,
    )
    const w = await page()
    await w.find('[data-test="ab-test"]').setValue(true)
    await flushPromises()
    expect(sent.find((s) => s.method === 'PATCH')?.body).toEqual({ ab_test: true })
  })

  it('gives each language an A and a B tab', async () => {
    const b = { ...tr, sms_text: '{{first_name}}, %30 indirim: B' }
    const enB = { ...en, sms_text: '{{first_name}}, 30% off: B' }
    stub([{ ...base, ab_test: true, content: contentVersion({ tr_b: b, en, en_b: enB }) }])
    const w = await page()
    expect(w.find('[data-test="set-tab-tr"]').text()).toContain('Türkçe A')
    await w.find('[data-test="set-tab-en_b"]').trigger('click')
    expect(w.find('[data-test="edit-sms_text"]').element).toHaveProperty('value', enB.sms_text)
    await w.find('[data-test="set-tab-tr_b"]').trigger('click')
    expect(w.find('[data-test="live-sms"]').text()).toContain(': B')
  })
})

describe('review V2', () => {
  it('keeps the A/B option shut while an edit is unsaved or the model works', async () => {
    stub([{ ...base, content: contentVersion() }])
    const w = await page()
    expect(w.find('[data-test="ab-test"]').attributes('disabled')).toBeUndefined()
    await w.find('[data-test="edit-sms_text"]').setValue('Yeni metin')
    expect(w.find('[data-test="ab-test"]').attributes('disabled')).toBeDefined()
  })

  it('says in the send dialog that the audience is split', async () => {
    const approved = { ...base, status: 'approved', ab_test: true, content: contentVersion(), readiness: null,
      approval: { approved_at: '2026-12-02T06:30:00Z', approved_by: 'demo-operator', channels: ['sms', 'email'], sms_footer: '', accepted_warnings: [], note: null } }
    stub([approved])
    const w = await page()
    await w.find('[data-test="open-send"]').trigger('click')
    expect(w.find('[data-test="send-ab"]').text()).toContain('ikiye bölünür')
  })
})
