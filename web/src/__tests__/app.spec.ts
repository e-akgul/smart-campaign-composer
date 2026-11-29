import { flushPromises, mount } from '@vue/test-utils'
import { describe, expect, it } from 'vitest'
import { createMemoryHistory } from 'vue-router'

import App from '../App.vue'
import { createAppRouter } from '../router'

async function render(path: string) {
  const router = createAppRouter(createMemoryHistory())
  await router.push(path)
  await router.isReady()
  const wrapper = mount(App, { global: { plugins: [router] } })
  await flushPromises()
  return wrapper
}

describe('App', () => {
  it('renders the Turkish home screen', async () => {
    const wrapper = await render('/')
    expect(wrapper.find('h1').text()).toBe('Smart Campaign Composer')
    expect(wrapper.text()).toContain('Kampanya hazırlama')
  })

  it('renders NotFound for unknown routes', async () => {
    const wrapper = await render('/olmayan-sayfa')
    expect(wrapper.find('h1').text()).toBe('Sayfa bulunamadı')
    expect(wrapper.find('a').attributes('href')).toBe('/')
  })
})
