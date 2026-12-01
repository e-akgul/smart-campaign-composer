// Server-sent events over fetch (D7, D23). Content generation is a POST, so
// EventSource cannot be used; its automatic reconnect would also start a new,
// paid LLM call. SSEParser is pure and tested at every chunk boundary.
import { ApiError, errorFromBody } from './client'
import { freshKey } from './keys'

export interface SSEEvent {
  event: string
  data: string
}

/** Incremental parser: push text as it arrives, get the complete events. */
export class SSEParser {
  private buf = ''
  private event = ''
  private data: string[] = []

  push(chunk: string): SSEEvent[] {
    this.buf += chunk
    const out: SSEEvent[] = []
    for (;;) {
      const m = /\r\n|\n|\r/.exec(this.buf)
      if (!m) break
      // A lone \r at the end may be the first half of \r\n: wait for more.
      if (m[0] === '\r' && m.index === this.buf.length - 1) break
      const line = this.buf.slice(0, m.index)
      this.buf = this.buf.slice(m.index + m[0].length)
      if (line === '') {
        if (this.data.length > 0) out.push({ event: this.event || 'message', data: this.data.join('\n') })
        this.event = ''
        this.data = []
        continue
      }
      if (line.startsWith(':')) continue // comment, e.g. ": ping"
      const i = line.indexOf(':')
      const field = i < 0 ? line : line.slice(0, i)
      let value = i < 0 ? '' : line.slice(i + 1)
      if (value.startsWith(' ')) value = value.slice(1)
      if (field === 'event') this.event = value
      else if (field === 'data') this.data.push(value)
    }
    return out
  }
}

export interface PostSSEOptions {
  body?: unknown
  ifMatch?: number
  signal?: AbortSignal
}

/**
 * POSTs and reads the event stream. A non-stream answer (an error before the
 * stream started) is thrown as an ApiError, like request() does; a broken
 * connection is NETWORK.
 */
export async function postSSE(path: string, opts: PostSSEOptions, onEvent: (e: SSEEvent) => void, fetchImpl: typeof fetch = fetch): Promise<void> {
  const headers: Record<string, string> = {
    Accept: 'text/event-stream',
    'Content-Type': 'application/json',
    'Idempotency-Key': freshKey(),
  }
  if (opts.ifMatch !== undefined) headers['If-Match'] = `"${opts.ifMatch}"`
  let res: Response
  try {
    res = await fetchImpl(path, { method: 'POST', headers, body: JSON.stringify(opts.body ?? {}), signal: opts.signal })
  } catch (e) {
    if (e instanceof DOMException && e.name === 'AbortError') throw e
    throw new ApiError(0, 'NETWORK', 'network error')
  }
  if (!res.ok || !(res.headers.get('Content-Type') ?? '').startsWith('text/event-stream') || !res.body) {
    const text = await res.text()
    let json: unknown = null
    try {
      json = text ? JSON.parse(text) : null
    } catch {
      json = null
    }
    throw errorFromBody(res.status, res.statusText, json)
  }
  const reader = res.body.getReader()
  const decoder = new TextDecoder()
  const parser = new SSEParser()
  try {
    for (;;) {
      const { value, done } = await reader.read()
      if (done) break
      for (const e of parser.push(decoder.decode(value, { stream: true }))) onEvent(e)
    }
  } catch (e) {
    if (e instanceof DOMException && e.name === 'AbortError') throw e
    throw new ApiError(0, 'NETWORK', 'the stream broke')
  }
  for (const e of parser.push(decoder.decode())) onEvent(e)
}
