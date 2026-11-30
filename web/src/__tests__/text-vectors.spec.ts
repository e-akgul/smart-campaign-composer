import { describe, expect, it } from 'vitest'

import vectors from '../shared/text-vectors.json'
import { countRunes, fits, smsInfo, trimSpace, truncate } from '../text/count'

interface SMSVector {
  name: string
  input?: string
  repeat?: string
  times?: number
  encoding: string
  units: number
  parts: number
}

const smsVectors: SMSVector[] = vectors.sms

// The same file drives backend/internal/textx; a mismatch on either side fails
// that side's tests (R8b).
describe('shared text vectors', () => {
  it.each(vectors.count)('counts $name', ({ input, runes }) => {
    expect(countRunes(input)).toBe(runes)
  })

  it.each(vectors.limits)('applies the limit $name', ({ repeat, times, limit, fits: want }) => {
    expect(fits(repeat.repeat(times), limit)).toBe(want)
  })

  it.each(vectors.truncate)('truncates $name', ({ input, max, output }) => {
    expect(truncate(input, max)).toBe(output)
  })

  it.each(smsVectors)('describes the SMS $name', (c) => {
    const input = c.repeat ? c.repeat.repeat(c.times ?? 0) : (c.input ?? '')
    expect(smsInfo(input)).toEqual({ encoding: c.encoding, units: c.units, parts: c.parts })
  })

  it.each(vectors.whitespace)('trims $name like the backend', ({ input, output }) => {
    expect(trimSpace(input)).toBe(output)
  })

  // Why String.prototype.trim is banned by the lint rules: its set differs.
  it('does not use String.prototype.trim, whose set differs from Go', () => {
    // eslint-disable-next-line no-restricted-properties -- the difference itself is under test
    expect('\ufeffabc'.trim()).toBe('abc')
    expect(trimSpace('\ufeffabc')).toBe('\ufeffabc')
    // eslint-disable-next-line no-restricted-properties -- the difference itself is under test
    expect('\u0085abc'.trim()).toBe('\u0085abc')
    expect(trimSpace('\u0085abc')).toBe('abc')
  })

  it('does not use String.length as the unit', () => {
    expect('🌸'.length).toBe(2)
    expect(countRunes('🌸')).toBe(1)
  })
})
