import { flushPromises, mount } from '@vue/test-utils'
import { createPinia } from 'pinia'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { createMemoryHistory } from 'vue-router'

import { createAppRouter } from '../router'
import CampaignListView from '../views/CampaignListView.vue'
import { stubFetch } from './helpers'

afterEach(() => vi.unstubAllGlobals())

async function render() {
  const router = createAppRouter(createMemoryHistory())
  await router.push('/')
  const w = mount(CampaignListView, { global: { plugins: [router, createPinia()] } })
  await flushPromises()
  return w
}

const campaign = (brief: string) => ({
  id: '11111111-2222-4333-8444-555555555555',
  brief_excerpt: brief,
  status: 'draft',
  channels: ['sms', 'email'],
  version: 1,
  created_at: '2026-11-30T09:00:00Z',
  updated_at: '2026-11-30T09:00:00Z',
})

describe('CampaignListView', () => {
  it('shows the empty state', async () => {
    stubFetch({ '/api/campaigns': { items: [], next_cursor: '' } })
    const w = await render()
    expect(w.find('[data-test="empty"]').exists()).toBe(true)
  })

  // R30b: text from users or the model is rendered as text, never as HTML.
  it('renders a brief with markup as plain text', async () => {
    const evil = '<img src=x onerror="alert(1)"> %30 indirim'
    stubFetch({ '/api/campaigns': { items: [campaign(evil)], next_cursor: '' } })
    const w = await render()
    expect(w.find('img').exists()).toBe(false)
    expect(w.find('[data-test="campaign"] .name').text()).toBe(evil)
    expect(w.text()).toContain('Taslak')
  })

  it('shows a Turkish error with a retry button when the API fails', async () => {
    stubFetch({})
    const w = await render()
    expect(w.find('[data-test="error"]').text()).toContain('Aranan kayıt bulunamadı.')
    expect(w.find('[data-test="error"] button').text()).toBe('Tekrar dene')
  })
})
