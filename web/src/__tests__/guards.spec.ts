import { mount } from '@vue/test-utils'
import { describe, expect, it } from 'vitest'

import { ApiError } from '../api/client'
import { createActionKeys } from '../api/keys'
import ErrorBanner from '../components/ErrorBanner.vue'

// D32: guards for findings that came back more than once in the reviews.

const conflict = new ApiError(409, 'VERSION_CONFLICT', 'x')

describe('a version conflict', () => {
  it('is never offered as a retry, and is offered as a reload where one is heard', () => {
    const w = mount(ErrorBanner, { props: { error: conflict, retry: true, onRetry: () => {}, onReload: () => {} } })
    expect(w.text()).not.toContain('Tekrar dene')
    expect(w.find('[data-test="reload-campaign"]').exists()).toBe(true)
  })

  it('offers nothing that would do nothing', () => {
    const w = mount(ErrorBanner, { props: { error: conflict, retry: true } })
    expect(w.find('[data-test="retry"]').exists()).toBe(false)
    expect(w.find('[data-test="reload-campaign"]').exists()).toBe(false)
  })

  it('leaves other errors as they were', () => {
    const w = mount(ErrorBanner, { props: { error: new ApiError(0, 'NETWORK', 'x'), retry: true } })
    expect(w.find('[data-test="retry"]').exists()).toBe(true)
  })
})

// Every banner that offers a retry on a page that changes a campaign also
// listens for reload, so a conflict has a way out (7 findings).
const sources = import.meta.glob(['../components/*.vue', '../views/*.vue'], { query: '?raw', import: 'default', eager: true }) as Record<string, string>
// Banners whose requests carry no version cannot meet a conflict: reads, and
// the creation of a new campaign.
const noConflict = ['CampaignListView.vue', 'LLMCallsPanel.vue', 'RecipientPreview.vue', 'NewCampaignView.vue']

describe('every retrying banner', () => {
  it('listens for reload too', () => {
    const banners = Object.entries(sources).flatMap(([file, src]) =>
      [...src.matchAll(/<ErrorBanner\b[^>]*>/g)].map((m) => ({ file, tag: m[0] })),
    )
    expect(banners.length).toBeGreaterThan(5)
    for (const { file, tag } of banners) {
      if (!tag.includes('@retry') || noConflict.some((r) => file.endsWith(r))) continue
      expect(tag, file).toContain('@reload')
    }
  })
})

describe('an action key', () => {
  it('stays the same until the action is done, then a new one is made', () => {
    const keys = createActionKeys()
    const first = keys.key('schedule:c1:3:t1:14:00')
    expect(keys.key('schedule:c1:3:t1:14:00')).toBe(first)
    expect(keys.key('schedule:c1:3:t2:14:00')).not.toBe(first)
    keys.done('schedule:c1:3:t1:14:00')
    expect(keys.key('schedule:c1:3:t1:14:00')).not.toBe(first)
  })
})
