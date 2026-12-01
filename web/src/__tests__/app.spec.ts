import { flushPromises, mount } from '@vue/test-utils'
import { createPinia } from 'pinia'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { createMemoryHistory } from 'vue-router'

import App from '../App.vue'
import { createAppRouter } from '../router'
import { meta, stubFetch } from './helpers'

afterEach(() => vi.unstubAllGlobals())

async function render(path: string) {
  stubFetch({ '/api/meta': meta, '/api/campaigns': { items: [], next_cursor: '' } })
  const router = createAppRouter(createMemoryHistory())
  await router.push(path)
  await router.isReady()
  const wrapper = mount(App, { global: { plugins: [router, createPinia()] } })
  await flushPromises()
  return wrapper
}

describe('App', () => {
  it('shows the campaign list and the active LLM provider (R28g)', async () => {
    const wrapper = await render('/')
    expect(wrapper.find('h1').text()).toBe('Kampanyalar')
    expect(wrapper.find('[data-test="provider"]').text()).toBe('Deneme modeli')
  })

  it('renders NotFound for unknown routes', async () => {
    const wrapper = await render('/olmayan-sayfa')
    expect(wrapper.find('h1').text()).toBe('Sayfa bulunamadı')
  })
})
