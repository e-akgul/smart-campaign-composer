import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

import LLMCallsPanel from '../components/LLMCallsPanel.vue'
import { useCampaignStore } from '../stores/campaign'
import { stubFetch } from './helpers'

const id = '11111111-1111-4111-8111-111111111111'

function call(over: Record<string, unknown>) {
  return {
    id: 'c' + String(over.attempt ?? 1), step: 'segment', run_id: 'r1', attempt: 1, kind: 'initial', outcome: 'valid',
    provider: 'mock', prompt_version: 'segment.v1', model: 'claude-opus-5-5', served_model: null, fallback_used: false,
    effort: 'low', stream: false, latency_ms: 12, first_event_ms: null, http_status: null, input_tokens: 40,
    output_tokens: 60, stop_reason: 'end_turn', refusal_category: null, error_code: null, validation_errors: [],
    raw_output: '{}', created_at: '2026-12-01T00:00:00Z', ...over,
  }
}

async function mountOpen() {
  const store = useCampaignStore()
  store.detail = { id } as never
  const w = mount(LLMCallsPanel)
  const details = w.find('[data-test="llm-calls"]').element as HTMLDetailsElement
  details.open = true
  await w.find('[data-test="llm-calls"]').trigger('toggle')
  await flushPromises()
  return w
}

describe('AI log (R32d)', () => {
  beforeEach(() => setActivePinia(createPinia()))
  afterEach(() => vi.unstubAllGlobals())

  it('lists every call with Turkish labels and the validation errors', async () => {
    stubFetch({
      [`/api/campaigns/${id}/llm-calls`]: {
        calls: [
          call({ attempt: 1, outcome: 'invalid', validation_errors: [{ path: '/conditions/0/values/0', code: 'UNKNOWN_CITY', params: { value: 'Atlantis' } }] }),
          call({ attempt: 2, kind: 'repair', outcome: 'valid' }),
          call({ attempt: 1, step: 'content', stream: true, first_event_ms: 80, served_model: 'claude-fallback', fallback_used: true }),
        ],
      },
    })
    const w = await mountOpen()
    const items = w.findAll('[data-test="llm-call"]')
    expect(items).toHaveLength(3)
    expect(items[0]!.text()).toContain('Kitle')
    expect(items[0]!.text()).toContain('Geçersiz')
    expect(items[0]!.find('[data-test="llm-call-issues"]').text()).toContain('/conditions/0/values/0')
    expect(items[0]!.find('[data-test="llm-call-issues"]').text()).not.toContain('UNKNOWN_CITY')
    expect(items[1]!.text()).toContain('onarım')
    expect(items[2]!.text()).toContain('İçerik')
    expect(items[2]!.text()).toContain('ilk veri 80 ms')
    expect(items[2]!.text()).toContain('yedek model')
  })

  it('prints the raw output as text, never as HTML (R30b)', async () => {
    stubFetch({ [`/api/campaigns/${id}/llm-calls`]: { calls: [call({ raw_output: '<img src=x onerror="alert(1)">' })] } })
    const w = await mountOpen()
    const raw = w.find('[data-test="llm-call-raw"]')
    expect(raw.text()).toBe('<img src=x onerror="alert(1)">')
    expect(w.find('img').exists()).toBe(false)
  })

  it('says when there is no call yet', async () => {
    stubFetch({ [`/api/campaigns/${id}/llm-calls`]: { calls: [] } })
    const w = await mountOpen()
    expect(w.find('[data-test="llm-calls-empty"]').exists()).toBe(true)
  })
})
