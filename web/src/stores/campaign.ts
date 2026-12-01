import { defineStore } from 'pinia'
import { ref } from 'vue'

import { ApiError, errorFromEvent, newIdempotencyKey, request, toApiError, type FieldError } from '../api/client'
import { postSSE } from '../api/sse'
import type {
  CampaignDetail,
  ChannelName,
  ContentField,
  ContentTexts,
  LLMCall,
  Preview,
  SegmentInput,
  SendResult,
} from '../api/types'

/** A content generation as the page follows it (R7b–d). */
export interface ContentRun {
  status: 'idle' | 'waiting' | 'streaming' | 'done' | 'error'
  /** The call whose text is shown; a new one clears the draft. */
  attempt: number
  draft: ContentTexts
  /** Discarded drafts: the call, why, and the field errors (no raw text). */
  discarded: { n: number; reason: string; errors: FieldError[] }[]
  error: ApiError | null
}

export const emptyTexts = (): ContentTexts => ({ sms_text: '', email_subject: '', email_body: '' })

export interface CampaignChanges {
  brief?: string
  channels?: ChannelName[]
  cta_url?: string
}

// The open campaign. Every edit sends the version the user saw; a stale
// version comes back as VERSION_CONFLICT instead of overwriting (S7).
export const useCampaignStore = defineStore('campaign', () => {
  const detail = ref<CampaignDetail | null>(null)
  const loading = ref(false)
  const error = ref<ApiError | null>(null)

  async function load(id: string): Promise<void> {
    loading.value = true
    try {
      detail.value = (await request<CampaignDetail>(`/api/campaigns/${id}`)).data
      error.value = null
    } catch (e) {
      detail.value = null
      error.value = toApiError(e)
    } finally {
      loading.value = false
    }
  }

  async function patch(changes: CampaignChanges): Promise<void> {
    const current = detail.value
    if (!current) return
    const r = await request<CampaignDetail>(`/api/campaigns/${current.id}`, {
      method: 'PATCH',
      body: changes,
      ifMatch: current.version,
    })
    detail.value = r.data
  }

  // Re-reads the campaign without touching the loading and error state, to
  // follow a generation running in another tab. A failure keeps the current
  // view; the next refresh tries again.
  async function refresh(): Promise<void> {
    const current = detail.value
    if (!current) return
    try {
      detail.value = (await request<CampaignDetail>(`/api/campaigns/${current.id}`)).data
    } catch {
      // keep what is shown
    }
  }

  // The LLM turns the brief into the audience rule (R2). The version the
  // user saw goes along: an edit made meanwhile wins (D13).
  const generating = ref(false)
  async function generateSegment(): Promise<void> {
    const current = detail.value
    if (!current || generating.value) return
    generating.value = true
    try {
      const r = await request<CampaignDetail>(`/api/campaigns/${current.id}/segment`, {
        method: 'POST',
        body: {},
        ifMatch: current.version,
      })
      detail.value = r.data
    } finally {
      generating.value = false
    }
  }

  // Values corrected by a person go through the same validator (Y7, R5c).
  async function putSegment(input: SegmentInput): Promise<void> {
    const current = detail.value
    if (!current) return
    const r = await request<CampaignDetail>(`/api/campaigns/${current.id}/segment`, {
      method: 'PUT',
      body: input,
      ifMatch: current.version,
    })
    detail.value = r.data
  }

  const idleRun = (): ContentRun => ({ status: 'idle', attempt: 0, draft: emptyTexts(), discarded: [], error: null })
  const content = ref<ContentRun>(idleRun())

  // Streams the content generation (R7): the draft fills as the model writes;
  // a discarded draft is cleared; only the validated result replaces the
  // campaign (R7c). Without a terminal event the stream broke (NETWORK).
  async function generateContent(): Promise<void> {
    const current = detail.value
    const run = content.value
    if (!current || run.status === 'waiting' || run.status === 'streaming') return
    content.value = { status: 'waiting', attempt: 1, draft: emptyTexts(), discarded: [], error: null }
    let ended = false
    try {
      await postSSE(`/api/campaigns/${current.id}/content`, { body: {}, ifMatch: current.version }, (e) => {
        const data = JSON.parse(e.data) as Record<string, unknown>
        const r = content.value
        const n = Number(data.n ?? 0)
        switch (e.event) {
          case 'attempt':
            if (n > r.attempt) {
              r.attempt = n
              r.draft = emptyTexts()
              r.status = 'waiting'
            }
            break
          case 'field_delta':
            if (n === r.attempt || n === 0) {
              const field = data.field as ContentField
              if (field in r.draft) r.draft[field] += String(data.text ?? '')
              r.status = 'streaming'
            }
            break
          case 'draft_discarded':
            r.discarded.push({ n, reason: String(data.reason ?? ''), errors: (data.errors as FieldError[] | null) ?? [] })
            if (n === r.attempt) r.draft = emptyTexts()
            break
          case 'result':
            detail.value = data as unknown as CampaignDetail
            r.status = 'done'
            ended = true
            break
          case 'error':
            r.status = 'error'
            r.error = errorFromEvent(data)
            ended = true
            break
        }
      })
      if (!ended) {
        content.value.status = 'error'
        content.value.error = new ApiError(0, 'NETWORK', 'the stream ended early')
      }
    } catch (e) {
      content.value.status = 'error'
      content.value.error = toApiError(e)
    }
  }

  /**
   * "Tekrar dene" after a failed generation reads the campaign first (R39c,
   * D13). True when the fresh campaign is the answer: the failure was a
   * version conflict, or a broken stream had saved its result after all; the
   * error is cleared then. False when a new generation should start: it goes
   * with the version just read.
   */
  async function refreshForContentRetry(): Promise<boolean> {
    const failed = content.value.error?.code
    const before = detail.value?.content?.id ?? null
    await refresh()
    if (failed === 'VERSION_CONFLICT' || (detail.value?.content?.id ?? null) !== before) {
      content.value = idleRun()
      return true
    }
    return false
  }

  // One Idempotency-Key per action, kept until the action succeeds: a retry
  // after a lost answer repeats the same request and gets the server's first
  // answer instead of acting twice (R39b, D13).
  const actionKeys = new Map<string, string>()
  function actionKey(action: string): string {
    let key = actionKeys.get(action)
    if (!key) {
      key = newIdempotencyKey()
      actionKeys.set(action, key)
    }
    return key
  }

  // Approval locks the campaign at the version the person saw; every
  // warning is accepted by its id, with the reason (R13, R13g).
  async function approve(acks: string[], note: string): Promise<void> {
    const current = detail.value
    if (!current) return
    const body = note === '' ? { acks } : { acks, note }
    const action = `approve:${current.id}:${current.version}:${JSON.stringify(body)}`
    const r = await request<CampaignDetail>(`/api/campaigns/${current.id}/approve`, {
      method: 'POST',
      body,
      ifMatch: current.version,
      idempotencyKey: actionKey(action),
    })
    actionKeys.delete(action)
    detail.value = r.data
  }

  // Send queues the approved campaign (R14a); the page reads it again for the
  // dashboard.
  async function send(): Promise<SendResult | null> {
    const current = detail.value
    if (!current) return null
    const action = `send:${current.id}:${current.version}`
    const r = await request<SendResult>(`/api/campaigns/${current.id}/send`, {
      method: 'POST',
      body: {},
      ifMatch: current.version,
      idempotencyKey: actionKey(action),
    })
    actionKeys.delete(action)
    await refresh()
    return r.data
  }

  // Texts written or edited by a person go through the same checks (R11).
  async function putContent(texts: ContentTexts): Promise<void> {
    const current = detail.value
    if (!current) return
    const r = await request<CampaignDetail>(`/api/campaigns/${current.id}/content`, {
      method: 'PUT',
      body: texts,
      ifMatch: current.version,
    })
    detail.value = r.data
  }

  // R32d: every recorded model call of the open campaign, oldest first.
  async function loadLLMCalls(): Promise<LLMCall[]> {
    const current = detail.value
    if (!current) throw new ApiError(0, 'NOT_FOUND', 'no campaign')
    return (await request<{ calls: LLMCall[] }>(`/api/campaigns/${current.id}/llm-calls`)).data.calls
  }

  async function loadPreview(userId?: number): Promise<Preview> {
    const current = detail.value
    if (!current) throw new ApiError(0, 'NOT_FOUND', 'no campaign')
    const q = userId ? `?user_id=${userId}` : ''
    return (await request<Preview>(`/api/campaigns/${current.id}/preview${q}`)).data
  }

  return {
    detail, loading, error, load, refresh, patch,
    generating, generateSegment, putSegment,
    content, generateContent, refreshForContentRetry, putContent, loadPreview, loadLLMCalls,
    approve, send,
  }
})
