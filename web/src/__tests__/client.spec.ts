import { afterEach, describe, expect, it, vi } from 'vitest'

import { ApiError, request } from '../api/client'
import { errorMessage, fieldMessage } from '../i18n/errors'

afterEach(() => vi.unstubAllGlobals())

describe('api client', () => {
  it('sends JSON, an Idempotency-Key and If-Match on edits', async () => {
    const seen: RequestInit[] = []
    const fetchImpl = (async (_url: string, init: RequestInit) => {
      seen.push(init)
      return new Response('{"ok":true}', { status: 200, headers: { ETag: '"7"' } })
    }) as typeof fetch
    const r = await request('/api/x', { method: 'PATCH', body: { a: 1 }, ifMatch: 6, idempotencyKey: 'key-0000001' }, fetchImpl)
    const h = seen[0]?.headers as Record<string, string>
    expect(h['Content-Type']).toBe('application/json')
    expect(h['Idempotency-Key']).toBe('key-0000001')
    expect(h['If-Match']).toBe('"6"')
    expect(seen[0]?.body).toBe('{"a":1}')
    expect(r.version).toBe(7)
  })

  it('creates a fresh key per call unless one is given', async () => {
    const keys: string[] = []
    const fetchImpl = (async (_url: string, init: RequestInit) => {
      keys.push((init.headers as Record<string, string>)['Idempotency-Key'] ?? '')
      return new Response('{}', { status: 200 })
    }) as typeof fetch
    await request('/api/x', { method: 'POST' }, fetchImpl)
    await request('/api/x', { method: 'POST' }, fetchImpl)
    expect(keys[0]).toMatch(/^[0-9a-f]{32}$/)
    expect(keys[0]).not.toBe(keys[1])
  })

  it('maps the error envelope to an ApiError with Turkish text', async () => {
    const body = { error: { code: 'BRIEF_TOO_SHORT', message: 'short', params: { min: 10, length: 4 } } }
    const fetchImpl = (async () => new Response(JSON.stringify(body), { status: 422 })) as typeof fetch
    const err = await request('/api/x', { method: 'POST' }, fetchImpl).catch((e: unknown) => e)
    expect(err).toBeInstanceOf(ApiError)
    const e = err as ApiError
    expect(e.status).toBe(422)
    expect(errorMessage(e.code, e.params)).toBe('Brief en az 10 karakter olmalı; şu an 4 karakter.')
  })

  it('reports a network failure as NETWORK', async () => {
    const fetchImpl = (async () => {
      throw new TypeError('Failed to fetch')
    }) as typeof fetch
    const err = (await request('/api/x', {}, fetchImpl).catch((e: unknown) => e)) as ApiError
    expect(err.code).toBe('NETWORK')
    expect(errorMessage(err.code)).toContain('ulaşılamadı')
  })

  it('falls back to a generic text for unknown codes', () => {
    expect(errorMessage('SOMETHING_NEW')).toBe(errorMessage('INTERNAL'))
    expect(fieldMessage('UNKNOWN_CITY', { value: 'Istanbull' })).toBe('"Istanbull" listede bir şehir değil.')
  })
})
