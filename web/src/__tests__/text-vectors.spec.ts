import { describe, expect, it } from 'vitest'

import vectors from '../shared/text-vectors.json'
import { countRunes, fits, smsInfo, truncate } from '../text/count'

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

  it('does not use String.length as the unit', () => {
    expect('🌸'.length).toBe(2)
    expect(countRunes('🌸')).toBe(1)
  })
})
