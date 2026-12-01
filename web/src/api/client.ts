// The one HTTP client of the app. Every request that changes data carries an
// Idempotency-Key (D10, D13); edits carry the campaign version as If-Match.
// Errors arrive as machine codes (Y24) and are rendered in Turkish by
// i18n/errors.ts.

export interface FieldError {
  path: string
  code: string
  params?: Record<string, unknown>
}

export class ApiError extends Error {
  readonly status: number
  readonly code: string
  readonly params: Record<string, unknown>
  readonly errors: FieldError[]

  constructor(status: number, code: string, message: string, params: Record<string, unknown> = {}, errors: FieldError[] = []) {
    super(message)
    this.status = status
    this.code = code
    this.params = params
    this.errors = errors
  }
}

export interface RequestOptions {
  method?: 'GET' | 'POST' | 'PUT' | 'PATCH' | 'DELETE'
  body?: unknown
  /** The campaign version the user saw (sent as If-Match). */
  ifMatch?: number
  /** Reuse the key when retrying the same user action (R39b). */
  idempotencyKey?: string
  signal?: AbortSignal
}

export interface ApiResponse<T> {
  data: T
  /** The campaign version from the ETag header, when present. */
  version: number | null
  /** The server repeated its first answer to this key (D13): the body may be older than the campaign is now. */
  replayed: boolean
}

/** A fresh key: 32 hex characters. */
export function newIdempotencyKey(): string {
  return crypto.randomUUID().replaceAll('-', '')
}

interface ErrorEnvelope {
  error?: { code?: string; message?: string; params?: Record<string, unknown>; errors?: FieldError[] }
}

export async function request<T>(path: string, opts: RequestOptions = {}, fetchImpl: typeof fetch = fetch): Promise<ApiResponse<T>> {
  const method = opts.method ?? 'GET'
  const headers: Record<string, string> = { Accept: 'application/json' }
  let body: string | undefined
  if (method !== 'GET') {
    headers['Content-Type'] = 'application/json'
    // D32: a change carries the key of its action (src/api/keys.ts). A fresh
    // key made here would never be repeated by a retry.
    if (!opts.idempotencyKey) throw new Error(`${method} ${path}: a request that changes data needs an Idempotency-Key from src/api/keys.ts`)
    headers['Idempotency-Key'] = opts.idempotencyKey
    body = JSON.stringify(opts.body ?? {})
  }
  if (opts.ifMatch !== undefined) headers['If-Match'] = `"${opts.ifMatch}"`

  let res: Response
  try {
    res = await fetchImpl(path, { method, headers, body, signal: opts.signal })
  } catch (e) {
    if (e instanceof DOMException && e.name === 'AbortError') throw e
    throw new ApiError(0, 'NETWORK', 'network error')
  }
  const text = await res.text()
  let json: unknown = null
  if (text) {
    try {
      json = JSON.parse(text)
    } catch {
      json = null
    }
  }
  if (!res.ok) throw errorFromBody(res.status, res.statusText, json)
  const tag = res.headers.get('ETag')
  const version = tag ? Number(tag.replaceAll('"', '')) : null
  return { data: json as T, version: Number.isFinite(version) ? version : null, replayed: res.headers.get('Idempotent-Replayed') === 'true' }
}

/** The ApiError of an error envelope (or of a body that is not one). */
export function errorFromBody(status: number, statusText: string, json: unknown): ApiError {
  const err = (json as ErrorEnvelope | null)?.error
  return new ApiError(status, err?.code ?? 'INTERNAL', err?.message ?? statusText, err?.params ?? {}, err?.errors ?? [])
}

/** An error event of a stream, in the envelope's shape. */
export function errorFromEvent(data: unknown): ApiError {
  return errorFromBody(0, 'stream error', { error: data })
}

/** Any thrown value as an ApiError (unexpected errors become INTERNAL). */
export function toApiError(e: unknown): ApiError {
  if (e instanceof ApiError) return e
  return new ApiError(0, 'INTERNAL', e instanceof Error ? e.message : 'unexpected error')
}
