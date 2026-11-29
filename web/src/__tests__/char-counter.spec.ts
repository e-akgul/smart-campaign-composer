import { mount } from '@vue/test-utils'
import { describe, expect, it } from 'vitest'

import CharCounter from '../components/CharCounter.vue'

describe('CharCounter', () => {
  it('counts code points after NFC, not UTF-16 units', () => {
    const w = mount(CharCounter, { props: { text: 'ş🌸', max: 160 } })
    expect(w.text()).toBe('2 / 160')
  })

  it('marks an overflow', () => {
    const w = mount(CharCounter, { props: { text: 'ş'.repeat(161), max: 160 } })
    expect(w.find('[data-test="counter"]').classes()).toContain('over')
    expect(w.text()).toBe('161 / 160')
  })
})
