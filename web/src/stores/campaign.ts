import { defineStore } from 'pinia'
import { computed, ref } from 'vue'

import { ApiError, errorFromEvent, request, toApiError, type FieldError } from '../api/client'
import { createActionKeys } from '../api/keys'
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
  /** The other sets' drafts (D30), by set key. */
  drafts: Record<string, ContentTexts>
  /** The set whose text arrived last: the tab follows it. */
  active: string
  /** Discarded drafts: the call, why, and the field errors (no raw text). */
  discarded: { n: number; reason: string; errors: FieldError[] }[]
  error: ApiError | null
}

export const emptyTexts = (): ContentTexts => ({ sms_text: '', email_subject: '', email_body: '' })

export interface CampaignChanges {
  brief?: string
  channels?: ChannelName[]
  cta_url?: string
  content_languages?: string[]
  ab_test?: boolean
}

/** The body of PUT /content: the Turkish texts and the other sets (D30). */
export type ContentInput = ContentTexts & { variants?: Record<string, ContentTexts> }

// The open campaign. Every edit sends the version the user saw; a stale
// version comes back as VERSION_CONFLICT instead of overwriting (S7).
export const useCampaignStore = defineStore('campaign', () => {
  const detail = ref<CampaignDetail | null>(null)
  const loading = ref(false)
  const error = ref<ApiError | null>(null)

  // Work runs for one campaign; its answer may come back after the person
  // has opened another. Such an answer is dropped: it would show one
  // campaign's state on the other's page, and the next action would go with
  // the wrong id and version.
  // One Idempotency-Key per action, kept until it succeeds (D13, D32): the
  // action names the campaign, the version seen and the body.
  const keys = createActionKeys()

  function settle(id: string, d: CampaignDetail): boolean {
    if (detail.value?.id !== id) return false
    detail.value = d
    return true
  }

  // The answer of an action: a repeated one (the first answer was lost) may
  // be older than the campaign is now, so the campaign is read again
  // (audit, group 3).
  async function settleAnswer(id: string, r: { data: CampaignDetail; replayed: boolean }): Promise<void> {
    if (!r.replayed) {
      settle(id, r.data)
      return
    }
    if (detail.value?.id === id) await refresh()
  }

  // Each load is numbered; only the latest one lands (a slow answer for the
  // campaign opened before does not replace the one opened after).
  let loads = 0
  async function load(id: string): Promise<void> {
    const n = ++loads
    if (detail.value?.id !== id) {
      // The page now shows another campaign: the run of the one left behind
      // is not this page's, and nothing of it stays on screen to be acted
      // on while the next one loads (audit, group 2).
      content.value = idleRun()
      detail.value = null
    }
    loading.value = true
    try {
      const d = (await request<CampaignDetail>(`/api/campaigns/${id}`)).data
      if (n !== loads) return
      detail.value = d
      error.value = null
    } catch (e) {
      if (n !== loads) return
      detail.value = null
      error.value = toApiError(e)
    } finally {
      if (n === loads) loading.value = false
    }
  }

  async function patch(changes: CampaignChanges): Promise<void> {
    const current = detail.value
    if (!current) return
    const action = `patch:${current.id}:${current.version}:${JSON.stringify(changes)}`
    const r = await request<CampaignDetail>(`/api/campaigns/${current.id}`, {
      method: 'PATCH',
      body: changes,
      ifMatch: current.version,
      idempotencyKey: keys.key(action),
    })
    keys.done(action)
    settle(current.id, r.data)
    if (changes.brief !== undefined && current.segment && changes.brief !== current.brief) {
      briefChangedAfterAudience.value = current.id
    }
  }

  // Re-reads the campaign without touching the loading and error state, to
  // follow a generation running in another tab. A failure keeps the current
  // view; the next refresh tries again.
  async function refresh(): Promise<void> {
    const current = detail.value
    if (!current) return
    try {
      settle(current.id, (await request<CampaignDetail>(`/api/campaigns/${current.id}`)).data)
    } catch {
      // keep what is shown
    }
  }

  // The LLM turns the brief into the audience rule (R2). The version the
  // user saw goes along: an edit made meanwhile wins (D13).
  // The campaign whose audience is being generated here; the page of
  // another campaign is not busy with it.
  const generatingFor = ref<string | null>(null)
  const generating = computed(() => generatingFor.value !== null && generatingFor.value === detail.value?.id)
  // When this tab's audience generation started, and the error of one that
  // ended while its page was not shown: the panel picks both up when it
  // mounts again (audit, group 2).
  const generatingSince = ref(0)
  const segmentError = ref<{ id: string; error: ApiError } | null>(null)
  // A brief saved after the audience was made: the audience may no longer
  // fit it (audit, group 2). Per campaign, for this page's life.
  const briefChangedAfterAudience = ref<string | null>(null)
  // R8d: the content editor holds unsaved changes; approval waits for them.
  const contentDirty = ref(false)
  async function generateSegment(): Promise<void> {
    const current = detail.value
    if (!current || generating.value) return
    generatingFor.value = current.id
    generatingSince.value = Date.now()
    segmentError.value = null
    try {
      const action = `segment:${current.id}:${current.version}`
      const r = await request<CampaignDetail>(`/api/campaigns/${current.id}/segment`, {
        method: 'POST',
        body: {},
        ifMatch: current.version,
        idempotencyKey: keys.key(action),
      })
      keys.done(action)
      settle(current.id, r.data)
      if (briefChangedAfterAudience.value === current.id) briefChangedAfterAudience.value = null
    } catch (e) {
      segmentError.value = { id: current.id, error: toApiError(e) }
      throw e
    } finally {
      if (generatingFor.value === current.id) generatingFor.value = null
    }
  }

  // Values corrected by a person go through the same validator (Y7, R5c).
  async function putSegment(input: SegmentInput): Promise<void> {
    const current = detail.value
    if (!current) return
    const action = `put-segment:${current.id}:${current.version}:${JSON.stringify(input)}`
    const r = await request<CampaignDetail>(`/api/campaigns/${current.id}/segment`, {
      method: 'PUT',
      body: input,
      ifMatch: current.version,
      idempotencyKey: keys.key(action),
    })
    keys.done(action)
    settle(current.id, r.data)
    if (briefChangedAfterAudience.value === current.id) briefChangedAfterAudience.value = null
  }

  const idleRun = (): ContentRun => ({ status: 'idle', attempt: 0, draft: emptyTexts(), drafts: {}, active: 'tr', discarded: [], error: null })
  const content = ref<ContentRun>(idleRun())

  // Streams the content generation (R7): the draft fills as the model writes;
  // a discarded draft is cleared; only the validated result replaces the
  // campaign (R7c). Without a terminal event the stream broke (NETWORK).
  async function generateContent(): Promise<void> {
    const current = detail.value
    const run = content.value
    if (!current || run.status === 'waiting' || run.status === 'streaming') return
    content.value = { status: 'waiting', attempt: 1, draft: emptyTexts(), drafts: {}, active: 'tr', discarded: [], error: null }
    // This run; when the person opens another campaign the page gets a new
    // one, and what still arrives here is dropped.
    const mine = content.value
    const isMine = () => content.value === mine
    let ended = false
    try {
      await postSSE(`/api/campaigns/${current.id}/content`, { body: {}, ifMatch: current.version }, (e) => {
        if (!isMine()) return
        const data = JSON.parse(e.data) as Record<string, unknown>
        const r = content.value
        const n = Number(data.n ?? 0)
        switch (e.event) {
          case 'attempt':
            if (n > r.attempt) {
              r.attempt = n
              r.draft = emptyTexts()
              r.drafts = {}
              r.status = 'waiting'
            }
            break
          case 'field_delta':
            if (n === r.attempt || n === 0) {
              // "en__sms_text" is the English set's SMS (D30).
              const [key, name] = String(data.field).includes('__') ? String(data.field).split('__') : ['tr', String(data.field)]
              const field = name as ContentField
              const target = key === 'tr' ? r.draft : (r.drafts[key ?? ''] ??= emptyTexts())
              if (field in target) {
                target[field] += String(data.text ?? '')
                r.active = key ?? 'tr'
              }
              r.status = 'streaming'
            }
            break
          case 'draft_discarded':
            r.discarded.push({ n, reason: String(data.reason ?? ''), errors: (data.errors as FieldError[] | null) ?? [] })
            if (n === r.attempt) {
              r.draft = emptyTexts()
              r.drafts = {}
            }
            break
          case 'result':
            settle(current.id, data as unknown as CampaignDetail)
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
      if (!ended && isMine()) {
        content.value.status = 'error'
        content.value.error = new ApiError(0, 'NETWORK', 'the stream ended early')
      }
    } catch (e) {
      if (!isMine()) return
      content.value.status = 'error'
      content.value.error = toApiError(e)
    }
  }

  // The wait of a RATE_LIMITED error is over: the error box goes away (R36g).
  function dismissContentError(): void {
    if (content.value.status === 'error') content.value = idleRun()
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
  const actionKey = keys.key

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
    keys.done(action)
    await settleAnswer(current.id, r)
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
    keys.done(action)
    await refresh()
    return r.data
  }

  // D28: plan an approved campaign for a later moment (send_at with its
  // offset), or cancel the plan; both at the version the person saw.
  async function schedule(sendAt: string): Promise<void> {
    const current = detail.value
    if (!current) return
    // Plan and cancel keep the version; the last change of the campaign
    // tells a retry of the same request from a new one (Faz 5 review #1).
    const action = `schedule:${current.id}:${current.version}:${current.updated_at}:${sendAt}`
    const r = await request<CampaignDetail>(`/api/campaigns/${current.id}/schedule`, {
      method: 'POST',
      body: { send_at: sendAt },
      ifMatch: current.version,
      idempotencyKey: actionKey(action),
    })
    keys.done(action)
    await settleAnswer(current.id, r)
  }

  // The cancel names the plan seen: one made since in another tab is not
  // cancelled (VERSION_CONFLICT). A retry after a lost answer keeps its key.
  async function unschedule(): Promise<void> {
    const current = detail.value
    if (!current?.schedule) return
    const sendAt = current.schedule.send_at
    const action = `unschedule:${current.id}:${current.version}:${current.updated_at}:${sendAt}`
    const r = await request<CampaignDetail>(`/api/campaigns/${current.id}/schedule`, {
      method: 'DELETE',
      body: { send_at: sendAt },
      ifMatch: current.version,
      idempotencyKey: actionKey(action),
    })
    keys.done(action)
    await settleAnswer(current.id, r)
  }

  // Texts written or edited by a person go through the same checks (R11).
  async function putContent(texts: ContentInput): Promise<void> {
    const current = detail.value
    if (!current) return
    const action = `put-content:${current.id}:${current.version}:${JSON.stringify(texts)}`
    const r = await request<CampaignDetail>(`/api/campaigns/${current.id}/content`, {
      method: 'PUT',
      body: texts,
      ifMatch: current.version,
      idempotencyKey: keys.key(action),
    })
    keys.done(action)
    settle(current.id, r.data)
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
    detail, loading, error, load, refresh, patch, contentDirty,
    generating, generateSegment, putSegment,
    generatingSince, segmentError, briefChangedAfterAudience,
    content, generateContent, refreshForContentRetry, dismissContentError, putContent, loadPreview, loadLLMCalls,
    approve, send, schedule, unschedule,
  }
})
