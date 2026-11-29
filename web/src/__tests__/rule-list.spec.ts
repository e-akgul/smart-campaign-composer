import { mount } from '@vue/test-utils'
import { describe, expect, it } from 'vitest'

import type { Rule } from '../api/types'
import RuleList from '../components/RuleList.vue'
import { meta } from './helpers'

const rule = (city: string): Rule => ({
  schema_version: 'segment.v1',
  status: 'ok',
  // The model's free text says İstanbul; the UI must show the validated rule.
  reason: 'İstanbul kullanıcıları',
  conditions: [
    { field: 'city', op: 'in', values: [city] },
    { field: 'cart_add_count', op: 'gte', value: 1, window_days: 30 },
    { field: 'purchase_count', op: 'eq', value: 0, window_days: 30 },
  ],
  unmapped: [],
  channel_hint: 'none',
})

describe('RuleList', () => {
  it('renders the sample rule in Turkish', () => {
    const w = mount(RuleList, { props: { rule: rule('istanbul'), cities: meta.cities } })
    expect(w.findAll('li').map((li) => li.text())).toEqual([
      'Şehir: İstanbul',
      'Son 30 günde sepete ekleme: en az 1',
      'Son 30 günde satın alma: yok',
    ])
  })

  // R5a: the text comes from the rule, not from the model's explanation.
  it('shows Ankara when the rule says Ankara', () => {
    const w = mount(RuleList, { props: { rule: rule('ankara'), cities: meta.cities } })
    expect(w.text()).toContain('Şehir: Ankara')
    expect(w.text()).not.toContain('İstanbul')
  })
})
