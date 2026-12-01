import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { createMemoryHistory } from 'vue-router'

import { createAppRouter } from '../router'
import vectors from '../shared/text-vectors.json'
import { useCampaignStore } from '../stores/campaign'
import CampaignView from '../views/CampaignView.vue'
import { meta } from './helpers'

// The flow audit, group 2: what a person could lose or do to the wrong
// campaign.

afterEach(() => {
  vi.unstubAllGlobals()
  vi.restoreAllMocks()
})

const id = '11111111-2222-4333-8444-555555555555'
const other = '22222222-3333-4444-8555-666666666666'
const counts = {
  as_of: '2026-12-02T06:00:00Z', total_users: 5000, matched: 291,
  sms: { reachable: 192, excluded: { no_consent: 90, invalid_contact: 8, duplicate_address: 1 } },
  email: { reachable: 215, excluded: { no_consent: 68, invalid_contact: 7, duplicate_address: 1 } },
}
const segment = {
  id: 's1', seq: 1, source: 'human', counts, warnings: [], created_at: '2026-12-02T06:00:00Z',
  rule: { schema_version: 'segment.v1', status: 'ok', reason: '', unmapped: [], channel_hint: 'none', conditions: [] },
}
const texts = { sms_text: '{{first_name}}, %30 indirim!', email_subject: 'Sepetinde %30 indirim', email_body: 'Merhaba {{first_name}},' }
const content = {
  id: 'c1', seq: 1, source: 'llm', content: texts, variants: {}, warnings: [], lengths: { sms: 40, subject: 21, body: 24 },
  digest: 'x'.repeat(64), created_at: '2026-12-02T06:00:00Z',
}
const env = {
  sms_footer: '', variables: vectors.content_variables,
  bounds: { sms: { first_name: 10, last_name: 9, city: 8 }, email: { first_name: 10, last_name: 9, city: 8 } },
}
const draft = {
  id, brief: 'Sepette ürün bırakanlara %30 indirim hatırlatması gönder.', channels: ['sms', 'email'], cta_url: null,
  status: 'draft', version: 3, created_at: '2026-12-02T06:00:00Z', updated_at: '2026-12-02T06:00:00Z',
  send_started_at: null, completed_at: null, generation: { in_progress: false }, segment, content,
  content_env: env, approval: null, schedule: null, content_languages: ['tr'], ab_test: false,
  readiness: { ready: true, blockers: [], warnings: [] },
}
const approved = {
  ...draft, status: 'approved', readiness: null,
  approval: { approved_at: '2026-12-02T06:30:00Z', approved_by: 'demo-operator', channels: ['sms', 'email'], sms_footer: '', accepted_warnings: [], note: null },
}

type Sent = { method: string; url: string }
type Answer = (method: string, url: string) => Response | Promise<Response> | null
function stub(details: Record<string, unknown[]>, answer: Answer = () => null): Sent[] {
  const sent: Sent[] = []
  vi.stubGlobal('fetch', async (url: string, init: RequestInit = {}) => {
    const method = init.method ?? 'GET'
    sent.push({ method, url })
    if (url === '/api/meta') return new Response(JSON.stringify(meta))
    const a = await answer(method, url)
    if (a) return a
    const key = url.replace('/api/campaigns/', '')
    const q = method === 'GET' ? details[key] : undefined
    if (q) {
      const body = q.length > 1 ? q.shift() : q[0]
      return new Response(JSON.stringify(body), { status: 200, headers: { ETag: '"3"' } })
    }
    return new Response(JSON.stringify({ calls: [] }), { status: 200 })
  })
  return sent
}

async function page(at = id) {
  const router = createAppRouter(createMemoryHistory())
  await router.push(`/kampanyalar/${at}`)
  const w = mount(CampaignView, { props: { id: at }, global: { plugins: [router, createPinia()] } })
  await flushPromises()
  return { w, router }
}

const conflict = () => new Response(JSON.stringify({ error: { code: 'VERSION_CONFLICT', message: 'x' } }), { status: 409 })

describe('another campaign is opened', () => {
  it('does not show the previous one while the next one loads', async () => {
    let release: (r: Response) => void = () => {}
    stub({ [id]: [approved] }, (method, url) =>
      method === 'GET' && url === `/api/campaigns/${other}` ? new Promise<Response>((r) => { release = r }) : null,
    )
    const { w } = await page()
    expect(w.find('[data-test="open-send"]').exists()).toBe(true)
    await w.setProps({ id: other })
    await flushPromises()
    // Nothing of the campaign left behind can be acted on.
    expect(w.find('[data-test="open-send"]').exists()).toBe(false)
    expect(w.find('[data-test="campaign-title"]').exists()).toBe(false)
    release(new Response(JSON.stringify({ ...draft, id: other, brief: 'Ankara için başka bir kampanya.' }), { status: 200, headers: { ETag: '"3"' } }))
    await flushPromises()
    expect(w.find('[data-test="campaign-title"]').text()).toContain('Ankara')
  })
})

describe('unsaved edits', () => {
  it('cannot be thrown away by generating the content again', async () => {
    stub({ [id]: [draft] })
    const { w } = await page()
    expect(w.find('[data-test="generate-content"]').attributes('disabled')).toBeUndefined()
    await w.find('[data-test="edit-sms_text"]').setValue('Kendi düzeltmem')
    expect(w.find('[data-test="generate-content"]').attributes('disabled')).toBeDefined()
  })

  it('are not lost by leaving the page without a question', async () => {
    stub({ [id]: [draft] })
    const confirm = vi.fn(() => false)
    vi.stubGlobal('confirm', confirm)
    const { w, router } = await page()
    await w.find('[data-test="edit-sms_text"]').setValue('Kendi düzeltmem')
    await router.push('/')
    expect(confirm).toHaveBeenCalled()
    expect(router.currentRoute.value.path).toBe(`/kampanyalar/${id}`)
  })
})

describe('a conflict', () => {
  it('offers to load the campaign as it is now instead of repeating the send', async () => {
    const sent = stub({ [id]: [approved, { ...approved, version: 4 }] }, (method, url) =>
      method === 'POST' && url.endsWith('/send') ? conflict() : null,
    )
    const { w } = await page()
    await w.find('[data-test="open-send"]').trigger('click')
    await w.find('[data-test="confirm-send"]').trigger('click')
    await flushPromises()
    const dialog = w.find('[data-test="send-dialog"]')
    expect(dialog.text()).not.toContain('Tekrar dene')
    // Review B #12: the same request cannot be sent again from here either.
    expect(dialog.find('[data-test="confirm-send"]').attributes('disabled')).toBeDefined()
    await dialog.find('[data-test="reload-campaign"]').trigger('click')
    await flushPromises()
    expect(sent.filter((s) => s.method === 'GET' && s.url === `/api/campaigns/${id}`)).toHaveLength(2)
  })
})

describe('while this tab writes the content', () => {
  it('keeps send, plan and a new audience shut', async () => {
    stub({ [id]: [approved] }, (method, url) =>
      method === 'POST' && url.endsWith('/content') ? new Promise<Response>(() => {}) : null,
    )
    const { w } = await page()
    await w.find('[data-test="generate-content"]').trigger('click')
    await flushPromises()
    expect(w.find('[data-test="open-send"]').attributes('disabled')).toBeDefined()
    expect(w.find('[data-test="open-schedule"]').attributes('disabled')).toBeDefined()
    expect(w.find('[data-test="generate-segment"]').attributes('disabled')).toBeDefined()
    // It is this tab's stream, not another tab's.
    expect(w.find('[data-test="generating-elsewhere"]').exists()).toBe(false)
  })
})

describe('a brief changed after the audience', () => {
  it('says the audience was made from the earlier brief', async () => {
    const changed = { ...draft, version: 4, brief: 'Ankara’daki kullanıcılara %30 indirim hatırlatması gönder.' }
    stub({ [id]: [draft] }, (method) => (method === 'PATCH' ? new Response(JSON.stringify(changed), { status: 200, headers: { ETag: '"4"' } }) : null))
    const { w } = await page()
    expect(w.find('[data-test="audience-stale"]').exists()).toBe(false)
    await w.find('[data-test="edit-brief"]').trigger('click')
    await w.find('#brief').setValue(changed.brief)
    const save = w.findAll('button').find((b) => b.text() === 'Kaydet')
    await save?.trigger('click')
    await flushPromises()
    expect(w.find('[data-test="audience-stale"]').text()).toContain('önceki brief')
  })
})

describe('an audience error', () => {
  it('is still shown after going to another campaign and back', async () => {
    let fail: (r: Response) => void = () => {}
    stub({ [id]: [{ ...draft, segment: null, content: null }], [other]: [{ ...draft, id: other, segment: null, content: null }] }, (method, url) =>
      method === 'POST' && url === `/api/campaigns/${id}/segment` ? new Promise<Response>((r) => { fail = r }) : null,
    )
    const { w } = await page()
    await w.find('[data-test="generate-segment"]').trigger('click')
    await w.setProps({ id: other })
    await flushPromises()
    await w.setProps({ id })
    await flushPromises()
    fail(new Response(JSON.stringify({ error: { code: 'LLM_UNAVAILABLE', message: 'x' } }), { status: 503 }))
    await flushPromises()
    expect(w.find('[data-test="segment-error"]').exists()).toBe(true)
  })
})

describe('a repeated plan request', () => {
  it('loads the campaign as it is now, not the stored answer', async () => {
    const at = '2026-12-02T09:00:00Z'
    const planned = { ...approved, status: 'scheduled', version: 4, schedule: { send_at: at, estimate: { sms: 192 }, failure: null } }
    const sending = { ...planned, status: 'sending', version: 5, send_started_at: at }
    // The first answer was lost; the retry gets the stored one, but the plan
    // has started since.
    const sent = stub({ [id]: [approved, sending] }, (method, url) =>
      method === 'POST' && url.endsWith('/schedule')
        ? new Response(JSON.stringify(planned), { status: 200, headers: { ETag: '"4"', 'Idempotent-Replayed': 'true' } })
        : null,
    )
    setActivePinia(createPinia())
    const store = useCampaignStore()
    await store.load(id)
    await store.schedule(at)
    expect(sent.filter((s) => s.method === 'GET' && s.url === `/api/campaigns/${id}`)).toHaveLength(2)
    expect(store.detail?.status).toBe('sending')
  })
})

describe('the brief being rewritten', () => {
  // Review B #4: the page is reused for the next campaign; the draft of the
  // one left behind cannot be saved onto it.
  it('is not carried to another campaign', async () => {
    stub({ [id]: [draft], [other]: [{ ...draft, id: other, brief: 'Ankara için başka bir kampanya metni.' }] })
    const { w } = await page()
    await w.find('[data-test="edit-brief"]').trigger('click')
    await w.find('#brief').setValue('A kampanyasının yarım kalmış taslağı')
    await w.setProps({ id: other })
    await flushPromises()
    expect(w.find('#brief').exists()).toBe(false)
    await w.find('[data-test="edit-brief"]').trigger('click')
    expect((w.find('#brief').element as HTMLTextAreaElement).value).toContain('Ankara')
  })

  // Review B #13: a conflict on saving offers to load the campaign as it is
  // now; it does not call that "try again".
  it('offers to load the campaign on a conflict', async () => {
    stub({ [id]: [draft] }, (method) => (method === 'PATCH' ? conflict() : null))
    const { w } = await page()
    await w.find('[data-test="edit-brief"]').trigger('click')
    await w.find('#brief').setValue('Ankara’daki kullanıcılara %30 indirim hatırlatması gönder.')
    await w.findAll('button').find((b) => b.text() === 'Kaydet')?.trigger('click')
    await flushPromises()
    expect(w.find('[data-test="reload-campaign"]').exists()).toBe(true)
    expect(w.text()).not.toContain('Tekrar dene')
  })
})

// Faz 5 closing review.
describe('a plan request whose answer was lost', () => {
  // #1: plan and cancel do not change the version. Once the campaign has
  // changed, the same moment chosen again is a new request, not the repeat
  // of the lost one (which the server would answer with its stored answer).
  it('is not repeated after the campaign changed', async () => {
    vi.useFakeTimers({ toFake: ['Date'] })
    vi.setSystemTime(new Date('2026-12-02T07:00:00Z'))
    try {
      const at = '2026-12-02T09:00:00Z'
      const keys: string[] = []
      let n = 0
      const later = { ...approved, updated_at: '2026-12-02T07:05:00Z' }
      vi.stubGlobal('fetch', async (url: string, init: RequestInit = {}) => {
        const method = init.method ?? 'GET'
        if (url === '/api/meta') return new Response(JSON.stringify(meta))
        if (method === 'POST' && url.endsWith('/schedule')) {
          keys.push((init.headers as Record<string, string>)['Idempotency-Key'])
          if (++n === 1) throw new TypeError('network')
          return new Response(JSON.stringify({ ...approved, status: 'scheduled' }), { status: 200, headers: { ETag: '"3"' } })
        }
        return new Response(JSON.stringify(n === 0 ? approved : later), { status: 200, headers: { ETag: '"3"' } })
      })
      setActivePinia(createPinia())
      const store = useCampaignStore()
      await store.load(id)
      await expect(store.schedule(at)).rejects.toBeTruthy()
      // Meanwhile the campaign changed (the lost request did go through and
      // was cancelled elsewhere); the page reads it again.
      await store.refresh()
      await store.schedule(at)
      expect(keys).toHaveLength(2)
      expect(keys[1]).not.toBe(keys[0])
    } finally {
      vi.useRealTimers()
    }
  })
})

describe('a content save that meets a newer campaign', () => {
  // #2: the editor offers to load the campaign as it is now and keeps the
  // text being written; the next save goes with the new version.
  it('can load the campaign and save again without losing the text', async () => {
    const ifMatch: string[] = []
    let puts = 0
    vi.stubGlobal('fetch', async (url: string, init: RequestInit = {}) => {
      const method = init.method ?? 'GET'
      if (url === '/api/meta') return new Response(JSON.stringify(meta))
      if (method === 'PUT' && url.endsWith('/content')) {
        ifMatch.push((init.headers as Record<string, string>)['If-Match'])
        if (++puts === 1) return conflict()
        return new Response(JSON.stringify({ ...draft, version: 5 }), { status: 200, headers: { ETag: '"5"' } })
      }
      if (url === `/api/campaigns/${id}`) {
        const v = puts === 0 ? draft : { ...draft, version: 4, brief: draft.brief + ' Kısa olsun.' }
        return new Response(JSON.stringify(v), { status: 200, headers: { ETag: `"${v.version}"` } })
      }
      return new Response(JSON.stringify({ calls: [] }), { status: 200 })
    })
    const { w } = await page()
    await w.find('[data-test="edit-sms_text"]').setValue('Kendi düzeltmem: %30 indirim')
    await w.find('[data-test="content-editor"]').trigger('submit')
    await flushPromises()
    const editor = w.find('[data-test="content-editor"]')
    await editor.find('[data-test="reload-campaign"]').trigger('click')
    await flushPromises()
    expect((w.find('[data-test="edit-sms_text"]').element as HTMLTextAreaElement).value).toBe('Kendi düzeltmem: %30 indirim')
    await w.find('[data-test="content-editor"]').trigger('submit')
    await flushPromises()
    expect(ifMatch).toEqual(['"3"', '"4"'])
  })
})

describe('an open send or plan', () => {
  // #3: what goes out is the approved text; an edit made after opening
  // the dialog or the form holds them too.
  it('waits while the content has unsaved edits', async () => {
    vi.useFakeTimers({ toFake: ['Date'] })
    vi.setSystemTime(new Date('2026-12-02T07:00:00Z'))
    try {
      stub({ [id]: [approved] })
      const { w } = await page()
      await w.find('[data-test="open-send"]').trigger('click')
      expect(w.find('[data-test="confirm-send"]').attributes('disabled')).toBeUndefined()
      await w.find('[data-test="open-schedule"]').trigger('click')
      await w.find('[data-test="schedule-at"]').setValue('2026-12-02T14:00')
      expect(w.find('[data-test="confirm-schedule"]').attributes('disabled')).toBeUndefined()
      await w.find('[data-test="edit-sms_text"]').setValue('Kendi düzeltmem')
      expect(w.find('[data-test="confirm-send"]').attributes('disabled')).toBeDefined()
      expect(w.find('[data-test="confirm-schedule"]').attributes('disabled')).toBeDefined()
    } finally {
      vi.useRealTimers()
    }
  })
})
