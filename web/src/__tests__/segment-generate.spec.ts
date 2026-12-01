import { flushPromises, mount } from '@vue/test-utils'
import { createPinia } from 'pinia'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { createMemoryHistory } from 'vue-router'

import { createAppRouter } from '../router'
import CampaignView from '../views/CampaignView.vue'
import { meta } from './helpers'

afterEach(() => vi.unstubAllGlobals())

const id = '11111111-2222-4333-8444-555555555555'
const injected = "İstanbul'; DROP TABLE users;--"

const detail = {
  id,
  brief: "Son 30 günde sepetine ürün ekleyip alışveriş yapmayan İstanbul'daki kullanıcılara %30 indirim hatırlatması gönder.",
  channels: ['sms', 'email'],
  cta_url: null,
  status: 'draft',
  version: 1,
  created_at: '2026-11-30T09:00:00Z',
  updated_at: '2026-11-30T09:00:00Z',
  send_started_at: null,
  completed_at: null,
  generation: { in_progress: false },
  segment: null,
}

interface Sent {
  method: string
  url: string
  headers: Record<string, string>
  body: unknown
}

type Answer = { status: number; body: unknown } | 'pending'

/** A fetch stub: GET meta answers at once; GET detail walks through
 * `details` (the last one repeats); each POST or PUT /segment takes the next
 * answer. */
function stub(answers: Answer[], details: unknown[] = [detail]): Sent[] {
  const sent: Sent[] = []
  vi.stubGlobal('fetch', async (url: string, init: RequestInit = {}) => {
    const method = init.method ?? 'GET'
    sent.push({ method, url, headers: (init.headers ?? {}) as Record<string, string>, body: init.body ? JSON.parse(String(init.body)) : null })
    let answer: Answer = { status: 404, body: { error: { code: 'NOT_FOUND', message: 'route not found' } } }
    if (url === '/api/meta') answer = { status: 200, body: meta }
    else if (method === 'GET' && url === `/api/campaigns/${id}`)
      answer = { status: 200, body: details.length > 1 ? details.shift() : details[0] }
    else if (method !== 'GET' && url === `/api/campaigns/${id}/segment`) answer = answers.shift() ?? answer
    if (answer === 'pending') return new Promise<Response>(() => {})
    return new Response(JSON.stringify(answer.body), { status: answer.status, headers: { ETag: '"1"' } })
  })
  return sent
}

const failure = (status: number, code: string, params: Record<string, unknown> = {}, errors: unknown[] = []) => ({
  status,
  body: { error: { code, message: 'x', params, errors } },
})

async function render() {
  const router = createAppRouter(createMemoryHistory())
  await router.push(`/kampanyalar/${id}`)
  const w = mount(CampaignView, { props: { id }, global: { plugins: [router, createPinia()] } })
  await flushPromises()
  return w
}

describe('segment generation', () => {
  // R39b: a side-effecting button is disabled while its request runs.
  it('disables the button while the LLM works and sends the version seen', async () => {
    const sent = stub(['pending'])
    const w = await render()
    const button = w.find('[data-test="generate-segment"]')
    expect(button.text()).toBe('Kitleyi çıkar')
    await button.trigger('click')
    await flushPromises()
    expect(w.find('[data-test="generate-segment"]').attributes('disabled')).toBeDefined()
    expect(w.find('[data-test="generating"]').exists()).toBe(true)
    const post = sent.find((s) => s.method === 'POST')
    expect(post?.headers['If-Match']).toBe('"1"')
  })

  // R25c, user request: the injection value is shown as data, in Turkish,
  // with a retry; the retry sends the request again.
  it('shows an invalid LLM output in Turkish with the rejected value and a retry', async () => {
    const answer = failure(422, 'LLM_OUTPUT_INVALID', { attempts: 3 }, [
      { path: '/conditions/0/values/0', code: 'UNKNOWN_CITY', params: { value: injected } },
    ])
    const sent = stub([answer, answer])
    const w = await render()
    await w.find('[data-test="generate-segment"]').trigger('click')
    await flushPromises()
    const banner = w.find('[data-test="segment-error"]')
    expect(banner.text()).toContain('Model geçerli bir sonuç üretemedi (3 deneme).')
    expect(banner.text()).toContain(`"${injected}" listede bir şehir değil.`)
    await banner.find('button').trigger('click')
    await flushPromises()
    expect(sent.filter((s) => s.method === 'POST')).toHaveLength(2)
  })

  // R30b: a value or reason carrying markup stays text.
  it('renders markup in a rejected value and in a reason as text', async () => {
    const evil = '<img src=x onerror="alert(1)">'
    stub([
      failure(422, 'LLM_OUTPUT_INVALID', { attempts: 3 }, [{ path: '/conditions/0/values/0', code: 'UNKNOWN_CITY', params: { value: evil } }]),
      failure(422, 'SEGMENT_UNINTERPRETABLE', { reason: `<b>${evil}</b>` }),
    ])
    const w = await render()
    await w.find('[data-test="generate-segment"]').trigger('click')
    await flushPromises()
    expect(w.find('img').exists()).toBe(false)
    expect(w.find('[data-test="segment-error"]').text()).toContain(evil)

    await w.find('[data-test="generate-segment"]').trigger('click')
    await flushPromises()
    expect(w.find('b').exists()).toBe(false)
    expect(w.find('[data-test="uninterpretable-reason"]').text()).toBe(`<b>${evil}</b>`)
  })

  // R26f: every LLM failure class has its own Turkish text.
  it('shows each LLM failure in Turkish', async () => {
    stub([failure(503, 'LLM_UNAVAILABLE'), failure(409, 'GENERATION_IN_PROGRESS'), failure(422, 'LLM_REFUSED', { category: 'general_harms' })])
    const w = await render()
    for (const text of ['Dil modeli şu an yanıt vermiyor', 'bir üretim zaten sürüyor', 'Model bu isteği yanıtlamadı']) {
      await w.find('[data-test="generate-segment"]').trigger('click')
      await flushPromises()
      expect(w.find('[data-test="segment-error"]').text()).toContain(text)
    }
  })
})

const segment = {
  id: '22222222-3333-4444-8555-666666666666',
  seq: 1,
  source: 'llm',
  rule: {
    schema_version: 'segment.v1',
    status: 'ok',
    reason: '',
    conditions: [
      { field: 'city', op: 'in', values: ['istanbul'] },
      { field: 'cart_add_count', op: 'gte', value: 1, window_days: 30 },
      { field: 'purchase_count', op: 'eq', value: 0, window_days: 30 },
    ],
    unmapped: ['25-34 yaş arası'],
    channel_hint: 'sms',
  },
  counts: {
    as_of: '2026-11-30T09:00:00Z',
    total_users: 5000,
    matched: 291,
    sms: { reachable: 192, excluded: { no_consent: 90, invalid_contact: 8, duplicate_address: 1 } },
    email: { reachable: 215, excluded: { no_consent: 68, invalid_contact: 7, duplicate_address: 1 } },
  },
  warnings: [{ id: 'UNMAPPED_CRITERIA', code: 'UNMAPPED_CRITERIA', params: { items: ['25-34 yaş arası'] } }],
  llm: { attempts: 2, provider: 'mock', model: 'claude-opus-5-5', served_model: 'claude-opus-5-5', fallback_used: false },
  created_at: '2026-11-30T09:00:00Z',
}

describe('generated audience', () => {
  it('shows the rule, the attempts, the unmapped criteria and the channel hint', async () => {
    stub([{ status: 200, body: { ...detail, version: 2, segment } }])
    const w = await render()
    await w.find('[data-test="generate-segment"]').trigger('click')
    await flushPromises()
    expect(w.findAll('[data-test="rule"] li').map((li) => li.text())).toEqual([
      'Şehir: İstanbul',
      'Son 30 günde sepete ekleme: en az 1',
      'Son 30 günde satın alma: yok',
    ])
    expect(w.find('[data-test="provenance"]').text()).toBe('2 denemede üretildi.')
    expect(w.find('[data-test="warning-UNMAPPED_CRITERIA"]').text()).toContain('25-34 yaş arası')
    expect(w.find('[data-test="channel-hint"]').text()).toContain('Brief SMS kanalını istiyor.')
    expect(w.find('[data-test="reach-sms"]').text()).toContain('192 kişiye gidecek')
    expect(w.find('[data-test="generate-segment"]').text()).toBe('Kitleyi yeniden çıkar')
  })

  // Y7, R5c: values are corrected with a form; the backend validates them.
  it('sends corrected values with the version seen and shows a refusal', async () => {
    const corrected = { ...segment, source: 'human', llm: undefined }
    const sent = stub([
      { status: 200, body: { ...detail, version: 2, segment } },
      failure(422, 'SEGMENT_INVALID', {}, [{ path: '/conditions/1/window_days', code: 'OUT_OF_RANGE' }]),
      { status: 200, body: { ...detail, version: 3, segment: corrected } },
    ])
    const w = await render()
    await w.find('[data-test="generate-segment"]').trigger('click')
    await flushPromises()
    await w.find('[data-test="edit-values"]').trigger('click')
    await w.find('[data-test="city-0-ankara"]').setValue(true)
    await w.find('[data-test="window-1"]').setValue('400')
    await w.find('[data-test="value-form"]').trigger('submit')
    await flushPromises()
    expect(w.find('[data-test="segment-error"]').text()).toContain('Değer izin verilen aralığın dışında.')

    await w.find('[data-test="window-1"]').setValue('7')
    await w.find('[data-test="value-form"]').trigger('submit')
    await flushPromises()
    const puts = sent.filter((x) => x.method === 'PUT')
    expect(puts).toHaveLength(2)
    expect(puts[1]?.headers['If-Match']).toBe('"2"')
    expect(puts[1]?.body).toEqual({
      conditions: [
        { field: 'city', op: 'in', values: ['istanbul', 'ankara'] },
        { field: 'cart_add_count', op: 'gte', value: 1, window_days: 7 },
        { field: 'purchase_count', op: 'eq', value: 0, window_days: 30 },
      ],
      unmapped: ['25-34 yaş arası'],
      channel_hint: 'sms',
    })
    expect(w.find('[data-test="provenance"]').text()).toBe('Değerler elle düzeltildi.')
    expect(w.find('[data-test="value-form"]').exists()).toBe(false)
  })
})

describe('value correction retry (R39f)', () => {
  // R39f, R39c: after a failed save of corrected values, "Tekrar dene" saves
  // the same values again; it never asks the LLM for a new rule (which would
  // throw the person's edits away).
  it('retries the save, not the generation', async () => {
    const corrected = { ...segment, source: 'human', llm: undefined }
    const sent = stub([
      { status: 200, body: { ...detail, version: 2, segment } },
      failure(503, 'UNAVAILABLE'),
      { status: 200, body: { ...detail, version: 3, segment: corrected } },
    ])
    const w = await render()
    await w.find('[data-test="generate-segment"]').trigger('click')
    await flushPromises()
    await w.find('[data-test="edit-values"]').trigger('click')
    await w.find('[data-test="window-1"]').setValue('7')
    await w.find('[data-test="value-form"]').trigger('submit')
    await flushPromises()
    expect(w.find('[data-test="segment-error"]').text()).toContain('Sunucu şu an yanıt veremiyor')
    await w.find('[data-test="segment-error"] [data-test="retry"]').trigger('click')
    await flushPromises()
    expect(sent.filter((x) => x.method === 'POST')).toHaveLength(1) // the first generation only
    const puts = sent.filter((x) => x.method === 'PUT')
    expect(puts).toHaveLength(2)
    expect(puts[1]?.body).toEqual(puts[0]?.body)
    expect(puts[1]?.headers['If-Match']).toBe('"2"')
    expect(w.find('[data-test="provenance"]').text()).toBe('Değerler elle düzeltildi.')
  })

  async function failedSave(answers: Answer[], details?: unknown[]) {
    const sent = stub([{ status: 200, body: { ...detail, version: 2, segment } }, ...answers], details)
    const w = await render()
    await w.find('[data-test="generate-segment"]').trigger('click')
    await flushPromises()
    await w.find('[data-test="edit-values"]').trigger('click')
    await w.find('[data-test="window-1"]').setValue('7')
    await w.find('[data-test="value-form"]').trigger('submit')
    await flushPromises()
    return { w, sent }
  }
  const puts = (sent: Sent[]) => sent.filter((x) => x.method === 'PUT')

  // The form is still open after the failure; what it holds now is what the
  // person wants saved.
  it('retries with the values the form holds now', async () => {
    const corrected = { ...segment, source: 'human', llm: undefined }
    const { w, sent } = await failedSave([failure(503, 'UNAVAILABLE'), { status: 200, body: { ...detail, version: 3, segment: corrected } }])
    await w.find('[data-test="window-1"]').setValue('14')
    await w.find('[data-test="segment-error"] [data-test="retry"]').trigger('click')
    await flushPromises()
    expect(puts(sent)).toHaveLength(2)
    expect((puts(sent)[1]?.body as { conditions: { window_days?: number }[] }).conditions[1]?.window_days).toBe(14)
    expect(puts(sent)[1]?.headers['If-Match']).toBe('"2"')
  })

  // Giving up the edit gives up its failed save too: nothing is left to
  // retry with values the person threw away.
  it('drops the failed save when the edit is cancelled', async () => {
    const { w, sent } = await failedSave([failure(503, 'UNAVAILABLE')])
    expect(w.find('[data-test="segment-error"]').exists()).toBe(true)
    await w.find('[data-test="cancel-values"]').trigger('click')
    await flushPromises()
    expect(w.find('[data-test="segment-error"]').exists()).toBe(false)
    expect(w.find('[data-test="value-form"]').exists()).toBe(false)
    expect(puts(sent)).toHaveLength(1)
  })

  // R39b: a second click while the save runs does nothing.
  it('saves once on a double click of "Tekrar dene"', async () => {
    const { w, sent } = await failedSave([failure(503, 'UNAVAILABLE'), 'pending'])
    const retry = w.find('[data-test="segment-error"] [data-test="retry"]')
    void retry.trigger('click')
    void retry.trigger('click')
    await flushPromises()
    expect(puts(sent)).toHaveLength(2)
  })

  // S7, D13: after a conflict the page shows the rule the other tab saved;
  // the form with the old values closes, so a later save cannot put them
  // over that rule unseen.
  it('closes the form with the old values after a version conflict', async () => {
    const theirs = {
      ...segment,
      id: '33333333-4444-4555-8666-777777777777',
      rule: { ...segment.rule, conditions: [{ field: 'city', op: 'in', values: ['ankara'] }, ...segment.rule.conditions.slice(1)] },
    }
    const { w, sent } = await failedSave([failure(409, 'VERSION_CONFLICT')], [detail, { ...detail, version: 3, segment: theirs }])
    expect(w.find('[data-test="segment-error"]').text()).toContain('siz bakarken değişti')
    // D32: a conflict offers the reload, not a retry.
    expect(w.find('[data-test="segment-error"] [data-test="retry"]').exists()).toBe(false)
    await w.find('[data-test="segment-error"] [data-test="reload-campaign"]').trigger('click')
    await flushPromises()
    expect(w.find('[data-test="value-form"]').exists()).toBe(false)
    expect(w.find('[data-test="rule"]').text()).toContain('Ankara')
    expect(puts(sent)).toHaveLength(1)
  })
})

describe('generation in another tab', () => {
  // R33d: the lease of another tab disables the button; the page follows it
  // and enables the button when that generation ends, without a reload.
  it('follows the other generation and enables the button when it ends', async () => {
    vi.useFakeTimers({ toFake: ['setInterval', 'clearInterval'] })
    try {
      const busy = { ...detail, generation: { in_progress: true } }
      const sent = stub([], [busy, busy, detail])
      const w = await render()
      expect(w.find('[data-test="generating-elsewhere"]').exists()).toBe(true)
      expect(w.find('[data-test="generate-segment"]').attributes('disabled')).toBeDefined()

      await w.find('[data-test="refresh-generation"]').trigger('click')
      await flushPromises()
      expect(w.find('[data-test="generating-elsewhere"]').exists()).toBe(true)

      vi.advanceTimersByTime(2000)
      await flushPromises()
      expect(w.find('[data-test="generating-elsewhere"]').exists()).toBe(false)
      expect(w.find('[data-test="generate-segment"]').attributes('disabled')).toBeUndefined()
      const reads = sent.filter((x) => x.method === 'GET' && x.url === `/api/campaigns/${id}`)
      expect(reads).toHaveLength(3)

      vi.advanceTimersByTime(10000)
      await flushPromises()
      expect(sent.filter((x) => x.method === 'GET' && x.url === `/api/campaigns/${id}`)).toHaveLength(3)
    } finally {
      vi.useRealTimers()
    }
  })
})
