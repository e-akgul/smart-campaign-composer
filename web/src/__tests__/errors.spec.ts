import { describe, expect, it } from 'vitest'

import { errorMessage, errorMessages, fieldMessages } from '../i18n/errors'

// R26f, Y24, R41: the person sees a Turkish sentence for every error code,
// never the technical detail behind it: no HTTP status, no English API words,
// no code name, no unfilled placeholder.
const technical = /\b(?:[1-5]\d\d|http|https?:\/\/(?!$)|api|json|error|timeout|request|status|exception|null|undefined)\b/i
const llmCodes = [
  'LLM_OUTPUT_INVALID',
  'LLM_REFUSED',
  'LLM_UNAVAILABLE',
  'LLM_TIMEOUT',
  'LLM_REQUEST_REJECTED',
  'LLM_AUTH_FAILED',
  'SEGMENT_UNINTERPRETABLE',
]

describe('error texts', () => {
  it('has a Turkish text for every LLM failure class', () => {
    for (const code of llmCodes) {
      const text = errorMessage(code, { attempts: 3, category: 'general_harms' })
      expect(text, code).not.toBe('')
      expect(text, code).not.toContain(code)
      expect(text, code).toMatch(/[çğıöşüİ]/i)
    }
  })

  it('shows no technical detail in any error text', () => {
    for (const [code, text] of Object.entries({ ...errorMessages, ...fieldMessages })) {
      expect(technical.test(text.replace(/https:\/\//g, '')), `${code}: ${text}`).toBe(false)
      expect(text, code).not.toMatch(/[A-Z]{3,}_[A-Z]+/)
    }
  })

  it('fills its placeholders', () => {
    const text = errorMessage('LLM_OUTPUT_INVALID', { attempts: 3 })
    expect(text).toContain('3')
    expect(text).not.toMatch(/[{}]/)
  })
})

describe('rate limit text (R36g)', () => {
  it('fills the wait the API sends in params.retry_after', () => {
    const text = errorMessage('RATE_LIMITED', { retry_after: 30 })
    expect(text).toContain('30 sn')
    expect(text).not.toMatch(/[{}]/)
  })
})
