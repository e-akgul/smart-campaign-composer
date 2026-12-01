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

  // D32, Faz 6 review #1: a request that changes data carries a key from
  // src/api/keys.ts; one that forgot it is refused before it leaves, instead
  // of going out with a fresh key that no retry would ever repeat.
  it('refuses a change without an Idempotency-Key', async () => {
    let called = 0
    const fetchImpl = (async () => {
      called++
      return new Response('{}', { status: 200 })
    }) as typeof fetch
    for (const method of ['POST', 'PUT', 'PATCH', 'DELETE'] as const) {
      await expect(request('/api/x', { method }, fetchImpl)).rejects.toThrow(/Idempotency-Key/)
    }
    expect(called).toBe(0)
    await request('/api/x', {}, fetchImpl)
    expect(called).toBe(1)
  })

  it('maps the error envelope to an ApiError with Turkish text', async () => {
    const body = { error: { code: 'BRIEF_TOO_SHORT', message: 'short', params: { min: 10, length: 4 } } }
    const fetchImpl = (async () => new Response(JSON.stringify(body), { status: 422 })) as typeof fetch
    const err = await request('/api/x', { method: 'POST', idempotencyKey: 'key-0000002' }, fetchImpl).catch((e: unknown) => e)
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
