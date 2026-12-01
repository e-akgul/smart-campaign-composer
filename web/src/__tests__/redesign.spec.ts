import { flushPromises, mount } from '@vue/test-utils'
import { createPinia } from 'pinia'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { createMemoryHistory } from 'vue-router'

import { createAppRouter } from '../router'
import { campaignTitle } from '../text/title'
import CampaignListView from '../views/CampaignListView.vue'
import CampaignView from '../views/CampaignView.vue'
import NewCampaignView from '../views/NewCampaignView.vue'
import vectors from '../shared/text-vectors.json'
import { meta } from './helpers'

// The redesign (D29): a title from the brief, the step rail, the summary of
// what goes out, the audience funnel, the live draft preview, the status
// filter of the list and the example briefs.

afterEach(() => {
  vi.unstubAllGlobals()
  vi.useRealTimers()
})

type Reply = { status: number; body: unknown }
function stub(routes: Record<string, Reply[]>): string[] {
  const urls: string[] = []
  vi.stubGlobal('fetch', async (url: string, init: RequestInit = {}) => {
    const method = init.method ?? 'GET'
    urls.push(`${method} ${url}`)
    const q = routes[`${method} ${url}`] ?? routes[`${method} ${url.split('?')[0]}`]
    const r = (q && (q.length > 1 ? q.shift() : q[0])) ?? { status: 404, body: { error: { code: 'NOT_FOUND', message: 'x' } } }
    return new Response(JSON.stringify(r.body), { status: r.status, headers: { ETag: '"2"' } })
  })
  return urls
}
const ok = (body: unknown) => ({ status: 200, body })

const id = '11111111-2222-4333-8444-555555555555'
const brief = "Son 30 günde sepetine ürün ekleyip alışveriş yapmayan İstanbul'daki kullanıcılara %30 indirim hatırlatması gönder. Samimi ama kısa olsun."
const counts = {
  as_of: '2026-12-02T06:00:00Z', total_users: 5000, matched: 291,
  sms: { reachable: 192, excluded: { no_consent: 90, invalid_contact: 8, duplicate_address: 1 } },
  email: { reachable: 215, excluded: { no_consent: 68, invalid_contact: 7, duplicate_address: 1 } },
}
const segment = {
  id: 's1', seq: 1, source: 'llm', counts, warnings: [], created_at: '2026-12-02T06:00:00Z',
  rule: { schema_version: 'segment.v1', status: 'ok', reason: '', unmapped: [], channel_hint: 'none', conditions: [{ field: 'city', op: 'in', values: ['istanbul'] }] },
}
const content = {
  id: 'c1', seq: 1, source: 'llm', warnings: [], lengths: { sms: 90, subject: 40, body: 60 }, digest: 'x'.repeat(64), created_at: '2026-12-02T06:00:00Z',
  content: { sms_text: '{{first_name}}, sepetin seni bekliyor!', email_subject: 'Sepetinde %30 indirim', email_body: 'Merhaba {{first_name}},' },
}
const env = {
  sms_footer: '', variables: vectors.content_variables,
  bounds: { sms: { first_name: 40, last_name: 9, city: 8 }, email: { first_name: 40, last_name: 9, city: 8 } },
}
const base = {
  id, brief, channels: ['sms', 'email'], cta_url: null, status: 'draft', version: 2,
  created_at: '2026-12-02T06:00:00Z', updated_at: '2026-12-02T06:00:00Z', send_started_at: null, completed_at: null,
  generation: { in_progress: false }, segment, content: null, content_env: env, approval: null, schedule: null,
  readiness: { ready: false, blockers: [{ code: 'CONTENT_REQUIRED' }], warnings: [] },
}

async function page(detail: unknown) {
  stub({ 'GET /api/meta': [ok(meta)], [`GET /api/campaigns/${id}`]: [ok(detail)], [`GET /api/campaigns/${id}/llm-calls`]: [ok({ calls: [] })] })
  const router = createAppRouter(createMemoryHistory())
  await router.push(`/kampanyalar/${id}`)
  const w = mount(CampaignView, { props: { id }, global: { plugins: [router, createPinia()] } })
  await flushPromises()
  return w
}

describe('campaign title', () => {
  it('is the first sentence of the brief, cut at a word within 80 code points', () => {
    const t = campaignTitle(brief)
    expect([...t].length).toBeLessThanOrEqual(80)
    expect(t.startsWith('Son 30 günde sepetine')).toBe(true)
    expect(t.endsWith('…')).toBe(true)
    expect(t).not.toContain('Samimi')
    expect(campaignTitle('Herkese yeni sezon duyurusu gönder, kısa ve samimi olsun.')).toBe('Herkese yeni sezon duyurusu gönder, kısa ve samimi olsun')
  })

  // Review #5, #11: astral characters are never split, NFD input is
  // counted after NFC, and a brief opening with "1." keeps its words.
  it('cuts by code point and keeps a numbered first sentence', () => {
    // A UTF-16 cut at 79 would split the emoji in half.
    const astral = `${'a'.repeat(78)}🎉🎉🎉`
    expect(campaignTitle(astral)).toBe(`${'a'.repeat(78)}🎉…`)
    expect([...campaignTitle(astral)].length).toBe(80)
    // s + U+0327 (NFD) becomes the single letter ş (NFC).
    expect(campaignTitle('Kis\u0327 indirimi herkese gönder.')).toBe('Kiş indirimi herkese gönder')
    expect(campaignTitle('1. Son 30 günde alışveriş yapanlara teşekkür gönder.')).toBe('1. Son 30 günde alışveriş yapanlara teşekkür gönder')
    expect(campaignTitle('. Herkese duyuru gönder.')).toBe('Herkese duyuru gönder')
    // Review 2 #13: a brief of punctuation only still gives the page a name.
    expect(campaignTitle('!!!!!!!!!!')).toBe('Adsız kampanya')
  })

  it('heads the campaign page', async () => {
    const w = await page(base)
    expect(w.find('[data-test="campaign-title"]').text()).toBe(campaignTitle(brief))
  })
})

describe('step rail', () => {
  it('marks what is done, the step to work on, and what is locked', async () => {
    const w = await page(base)
    const step = (n: string) => w.find(`[data-test="step-${n}"]`)
    expect(step('brief').classes()).toContain('done')
    expect(step('audience').classes()).toContain('done')
    expect(step('content').attributes('aria-current')).toBe('step')
    expect(step('approval').classes()).not.toContain('done')
    expect(step('send').classes()).toContain('locked')
    expect(step('audience').text()).toContain('192')
  })

  it('moves on to the send once it has started', async () => {
    vi.stubGlobal('EventSource', class { addEventListener() {} close() {} onerror = null })
    const w = await page({ ...base, status: 'sending', content, readiness: null, send_started_at: '2026-12-02T07:00:00Z', approval: { approved_at: '2026-12-02T06:50:00Z', approved_by: 'demo-operator', channels: ['sms', 'email'], sms_footer: '', accepted_warnings: [], note: null } })
    expect(w.find('[data-test="step-send"]').attributes('aria-current')).toBe('step')
    expect(w.find('[data-test="step-approval"]').classes()).toContain('done')
  })
})

describe('summary', () => {
  it('shows what goes out and what still blocks approval', async () => {
    const w = await page(base)
    const s = w.find('[data-test="summary"]').text()
    expect(s).toContain('192')
    expect(s).toContain('215')
    expect(s).toContain('407')
    expect(w.find('[data-test="summary-blockers"]').text()).toContain('İçerik henüz yok')
  })
})

describe('audience funnel', () => {
  it('shows all users, the matched and the reach per channel, in Turkish number format', async () => {
    const w = await page(base)
    const f = w.find('[data-test="funnel"]').text()
    expect(f).toContain('5.000')
    expect(f).toContain('291')
    // Review #7: the number people see, not only the sentence for readers.
    expect(w.find('[data-test="reach-sms"] .v').text()).toBe('192')
    expect(w.find('[data-test="reach-email"] .v').text()).toBe('215')
    expect(w.find('[data-test="reach-sms"]').text()).toContain('192 kişiye gidecek')
    expect(w.find('[data-test="reach-email"]').text()).toContain('215 kişiye gidecek')
  })
})

describe('live draft preview', () => {
  it('shows the draft as an SMS and an e-mail, variables as named chips, while typing', async () => {
    const w = await page({ ...base, content, readiness: { ready: true, blockers: [], warnings: [] } })
    const sms = w.find('[data-test="live-sms"]')
    expect(sms.text()).toContain('sepetin seni bekliyor!')
    expect(sms.find('[data-test="var-first_name"]').text()).toBe('Ad')
    await w.find('[data-test="edit-sms_text"]').setValue('Merhaba {{city}}!')
    expect(w.find('[data-test="live-sms"]').text()).toContain('Merhaba')
    expect(w.find('[data-test="live-sms"] [data-test="var-city"]').text()).toBe('Şehir')
    expect(w.find('[data-test="live-subject"]').text()).toBe('Sepetinde %30 indirim')
  })
})

describe('campaign list', () => {
  it('filters by status on the server', async () => {
    const item = { id, brief_excerpt: 'Sepet', status: 'draft', channels: ['sms'], version: 2, created_at: '2026-12-02T06:00:00Z', updated_at: '2026-12-02T06:00:00Z' }
    const urls = stub({ 'GET /api/meta': [ok(meta)], 'GET /api/campaigns': [ok({ items: [item], next_cursor: '' })] })
    const router = createAppRouter(createMemoryHistory())
    await router.push('/')
    const w = mount(CampaignListView, { global: { plugins: [router, createPinia()] } })
    await flushPromises()
    await w.find('[data-test="filter-draft"]').trigger('click')
    await flushPromises()
    expect(urls).toContain('GET /api/campaigns?status=draft')
    expect(w.find('[data-test="filter-draft"]').attributes('aria-pressed')).toBe('true')
  })
})

describe('campaign list filter', () => {
  // Review #1: a slow answer of an earlier filter never lands under the
  // filter picked later.
  it('shows only the answer of the filter picked last', async () => {
    const draft = { id, brief_excerpt: 'Taslak kampanya.', status: 'draft', channels: ['sms'], version: 2, created_at: '2026-12-02T06:00:00Z', updated_at: '2026-12-02T06:00:00Z' }
    const done = { ...draft, id: '22222222-2222-4333-8444-555555555555', brief_excerpt: 'Biten kampanya.', status: 'completed' }
    let release: (r: Response) => void = () => {}
    vi.stubGlobal('fetch', async (url: string) => {
      if (url === '/api/meta') return new Response(JSON.stringify(meta))
      if (url === '/api/campaigns?status=draft') return new Promise<Response>((r) => { release = r })
      if (url === '/api/campaigns?status=completed') return new Response(JSON.stringify({ items: [done], next_cursor: '' }))
      return new Response(JSON.stringify({ items: [], next_cursor: '' }))
    })
    const router = createAppRouter(createMemoryHistory())
    await router.push('/')
    const w = mount(CampaignListView, { global: { plugins: [router, createPinia()] } })
    await flushPromises()
    await w.find('[data-test="filter-draft"]').trigger('click')
    await w.find('[data-test="filter-completed"]').trigger('click')
    await flushPromises()
    release(new Response(JSON.stringify({ items: [draft], next_cursor: 'x' })))
    await flushPromises()
    const names = w.findAll('[data-test="campaign"] .name').map((n) => n.text())
    expect(names).toEqual(['Biten kampanya'])
    expect(w.text()).not.toContain('Daha fazla')
  })
})

describe('new campaign', () => {
  it('fills the brief from an example', async () => {
    stub({ 'GET /api/meta': [ok(meta)] })
    const router = createAppRouter(createMemoryHistory())
    await router.push('/kampanyalar/yeni')
    const w = mount(NewCampaignView, { global: { plugins: [router, createPinia()] } })
    await flushPromises()
    await w.findAll('[data-test="example-brief"]')[0]?.trigger('click')
    expect((w.find('#brief').element as HTMLTextAreaElement).value).toContain('sepetine ürün')
    expect(w.find('[data-test="create"]').attributes('disabled')).toBeUndefined()
  })
})

describe('next step', () => {
  it('names the one thing to do next', async () => {
    const noSegment = { ...base, segment: null, readiness: { ready: false, blockers: [{ code: 'SEGMENT_REQUIRED' }], warnings: [] } }
    expect((await page(noSegment)).find('[data-test="next-step"]').text()).toContain('Kitleyi çıkar')
    expect((await page(base)).find('[data-test="next-step"]').text()).toContain('İçeriği üret')
    const ready = { ...base, content, readiness: { ready: true, blockers: [], warnings: [] } }
    expect((await page(ready)).find('[data-test="next-step"]').text()).toContain('Onayla')
    const warned = { ...ready, readiness: { ready: true, blockers: [], warnings: [{ id: 'a', source: 'content', code: 'PERCENT_NOT_IN_BRIEF', params: { field: 'sms_text', value: '%50' } }] } }
    const w = await page(warned)
    expect(w.find('[data-test="next-step"]').text()).toContain('1 uyarıyı')
    expect(w.find('[data-test="summary-blockers"]').text()).toContain('1 uyarı onayda tek tek kabul edilmeli')
  })
})

describe('next step on a narrow screen', () => {
  // Review 2 #9: the side column is hidden on a phone; a short next-step
  // line under the step rail carries it there.
  it('is also given under the step rail', async () => {
    const w = await page(base)
    expect(w.find('[data-test="next-step-compact"]').text()).toContain('İçeriği üret')
  })
})

describe('a planned campaign', () => {
  const approval = { approved_at: '2026-12-02T06:50:00Z', approved_by: 'demo-operator', channels: ['sms', 'email'], sms_footer: '', accepted_warnings: [], note: null }
  const planned = {
    ...base, status: 'scheduled', content, readiness: null, approval,
    schedule: { send_at: '2026-12-02T11:00:00Z', estimate: { sms: 190, email: 214 }, failure: null },
  }

  it('says when it goes out, in the banner and the step rail, and offers the cancel there', async () => {
    const w = await page(planned)
    const banner = w.find('[data-test="scheduled-lock"]').text()
    expect(banner).toContain('14:00')
    expect(banner).toContain('iptal')
    expect(w.find('[data-test="banner-cancel-schedule"]').exists()).toBe(true)
    expect(w.find('[data-test="step-send"]').text()).toContain('14:00')
    expect(w.find('[data-test="summary"]').text()).not.toContain('onayı kaldırır')
  })

  // Review 2 #4: the banner's cancel names the plan seen, like the panel's;
  // a 409 re-reads the campaign.
  it('cancels from the banner with the version and moment seen, and re-reads on a conflict', async () => {
    const urls: { method: string; url: string; ifMatch: string | null; body: unknown }[] = []
    const gets = [ok(planned), ok({ ...planned, schedule: { ...planned.schedule, send_at: '2026-12-02T12:00:00Z' } })]
    vi.stubGlobal('fetch', async (url: string, init: RequestInit = {}) => {
      const method = init.method ?? 'GET'
      urls.push({ method, url, ifMatch: new Headers(init.headers).get('If-Match'), body: init.body ? JSON.parse(String(init.body)) : null })
      if (url === '/api/meta') return new Response(JSON.stringify(meta))
      if (method === 'DELETE') return new Response(JSON.stringify({ error: { code: 'VERSION_CONFLICT', message: 'x' } }), { status: 409 })
      if (url === `/api/campaigns/${id}`) {
        const r = gets.length > 1 ? gets.shift()! : gets[0]!
        return new Response(JSON.stringify(r.body), { status: 200, headers: { ETag: '"2"' } })
      }
      return new Response(JSON.stringify({ calls: [] }))
    })
    const router = createAppRouter(createMemoryHistory())
    await router.push(`/kampanyalar/${id}`)
    const w = mount(CampaignView, { props: { id }, global: { plugins: [router, createPinia()] } })
    await flushPromises()
    await w.find('[data-test="banner-cancel-schedule"]').trigger('click')
    await flushPromises()
    const del = urls.find((u) => u.method === 'DELETE')
    expect(del?.ifMatch).toBe('"2"')
    expect(del?.body).toEqual({ send_at: '2026-12-02T11:00:00Z' })
    expect(w.find('[data-test="scheduled-lock"]').text()).toContain('15:00')
  })
})

describe('an audience that could not be read from the brief', () => {
  it('shows the model\'s reason as its own, offers to edit the brief, and drops the empty note', async () => {
    const urls = stub({
      'GET /api/meta': [ok(meta)],
      [`GET /api/campaigns/${id}`]: [ok({ ...base, segment: null, readiness: null })],
      [`POST /api/campaigns/${id}/segment`]: [{ status: 422, body: { error: { code: 'SEGMENT_UNINTERPRETABLE', message: 'x', params: { reason: 'Şehir ya da ölçüt bulunamadı.' } } } }],
    })
    void urls
    const router = createAppRouter(createMemoryHistory())
    await router.push(`/kampanyalar/${id}`)
    const w = mount(CampaignView, { props: { id }, global: { plugins: [router, createPinia()] } })
    await flushPromises()
    await w.find('[data-test="generate-segment"]').trigger('click')
    await flushPromises()
    expect(w.find('[data-test="model-reason"]').text()).toContain('Modelin açıklaması')
    expect(w.find('[data-test="uninterpretable-reason"]').text()).toBe('Şehir ya da ölçüt bulunamadı.')
    expect(w.find('[data-test="no-segment"]').exists()).toBe(false)
    await w.find('[data-test="edit-brief-from-error"]').trigger('click')
    expect(w.find('#brief').exists()).toBe(true)
    // Review 2 #1: a second click keeps what was typed.
    await w.find('#brief').setValue('İstanbul ve Ankara için yeni bir istek yazıyorum.')
    await w.find('[data-test="edit-brief-from-error"]').trigger('click')
    expect((w.find('#brief').element as HTMLTextAreaElement).value).toBe('İstanbul ve Ankara için yeni bir istek yazıyorum.')
  })
})

describe('campaign list rows', () => {
  it('shows the rest of the brief under the title and short Istanbul times', async () => {
    vi.useFakeTimers({ toFake: ['Date'] })
    vi.setSystemTime(new Date('2026-12-02T12:00:00Z'))
    const long = { id, brief_excerpt: "Herkese yeni sezon duyurusu gönder. Ankara'dakiler için ayrı.", status: 'draft', channels: ['sms'], version: 2, created_at: '2026-12-02T08:05:00Z', updated_at: '2026-12-02T09:30:00Z' }
    stub({ 'GET /api/meta': [ok(meta)], 'GET /api/campaigns': [ok({ items: [long], next_cursor: '' })] })
    const router = createAppRouter(createMemoryHistory())
    await router.push('/')
    const w = mount(CampaignListView, { global: { plugins: [router, createPinia()] } })
    await flushPromises()
    expect(w.find('[data-test="campaign-detail"]').text()).toContain("Ankara'dakiler için ayrı")
    expect(w.find('[data-test="campaign"]').text()).toContain('Bugün 11:05')
  })
})
