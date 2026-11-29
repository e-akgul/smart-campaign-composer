import { vi } from 'vitest'

export interface Call {
  url: string
  init: RequestInit
}

/** A fetch stub answering by path; records every call. */
export function stubFetch(routes: Record<string, unknown>): Call[] {
  const calls: Call[] = []
  vi.stubGlobal('fetch', async (url: string, init: RequestInit = {}) => {
    calls.push({ url, init })
    const path = url.split('?')[0] ?? url
    const body = routes[path]
    if (body === undefined) {
      return new Response(JSON.stringify({ error: { code: 'NOT_FOUND', message: 'route not found' } }), { status: 404 })
    }
    return new Response(JSON.stringify(body), { status: 200, headers: { ETag: '"1"' } })
  })
  return calls
}

export const meta = {
  llm: { provider: 'mock', reason: 'no_api_key' },
  limits: { brief_min: 10, brief_max: 2000, sms: 160, email_subject: 80, email_body: 5000 },
  cities: [
    { code: 'istanbul', display: 'İstanbul' },
    { code: 'ankara', display: 'Ankara' },
  ],
  languages: ['tr', 'en'],
  segment_fields: [],
}
