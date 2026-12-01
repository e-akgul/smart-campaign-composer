// Shapes of the API responses (docs/api.md).

import type { FieldError } from './client'

export type CampaignStatus = 'draft' | 'approved' | 'scheduled' | 'sending' | 'completed' | 'completed_with_failures'
export type ChannelName = 'sms' | 'email'

export interface Condition {
  field: string
  op: string
  values?: string[]
  value?: number
  window_days?: number
}

export interface Rule {
  schema_version: string
  status: 'ok' | 'uninterpretable'
  reason: string
  conditions: Condition[]
  unmapped: string[]
  channel_hint: 'sms' | 'email' | 'both' | 'none'
}

export interface Excluded {
  no_consent: number
  invalid_contact: number
  duplicate_address: number
}

export interface ChannelCounts {
  reachable: number
  excluded: Excluded
}

export interface Counts {
  as_of: string
  total_users: number
  matched: number
  sms: ChannelCounts
  email: ChannelCounts
}

export interface Warning {
  id: string
  code: string
  params?: Record<string, unknown>
}

/** How an LLM-made version was produced (attempts include repairs). */
export interface LLMInfo {
  attempts: number
  provider: 'mock' | 'claude'
  model: string
  served_model: string
  fallback_used: boolean
}

export interface SegmentVersion {
  id: string
  seq: number
  source: 'llm' | 'human'
  rule: Rule
  counts: Counts
  warnings: Warning[]
  llm?: LLMInfo
  created_at: string
}

/** The body of PUT /segment: values corrected by a person (Y7). */
export interface SegmentInput {
  conditions: Condition[]
  unmapped: string[]
  channel_hint: Rule['channel_hint']
}

/** The three texts; they are templates with {{first_name}}, {{last_name}}, {{city}}. */
export interface ContentTexts {
  sms_text: string
  email_subject: string
  email_body: string
}

export type ContentField = keyof ContentTexts

export interface ContentWarning {
  id: string
  code: string
  params?: Record<string, unknown>
}

/** A text set key (D30): "tr", "en"; later "tr_b", "en_b" (A/B). */
export type SetKey = string

export interface ContentVersion {
  id: string
  seq: number
  source: 'llm' | 'human'
  content: ContentTexts
  /** The other text sets (D30): "en" for English speakers. */
  variants?: Record<SetKey, ContentTexts>
  variant_lengths?: Record<SetKey, { sms: number; subject: number; body: number }>
  warnings: ContentWarning[]
  /** Worst-case lengths (Y4). */
  lengths: { sms: number; subject: number; body: number }
  digest: string
  llm?: LLMInfo
  created_at: string
}

/** How the server measures (Y4): footer and the audience's longest values. */
export interface ContentEnv {
  sms_footer: string
  variables: { name: string; fallback: string }[]
  /** The variables with each language's fallbacks (D30). */
  variables_by_language?: Record<string, { name: string; fallback: string }[]>
  bounds: { sms: Record<string, number>; email: Record<string, number> }
}

/** A soft finding approval must accept by its id (R13g). */
export interface ReadyWarning {
  id: string
  source: 'segment' | 'content'
  code: string
  params?: Record<string, unknown>
}

/** Whether a draft can be approved now, measured in the audience of now. */
export interface Readiness {
  ready: boolean
  blockers: { code: string; params?: Record<string, unknown>; errors?: FieldError[] }[]
  warnings: ReadyWarning[]
}

/** The approval record (R13e). */
export interface Approval {
  approved_at: string
  approved_by: string
  channels: ChannelName[]
  sms_footer: string
  accepted_warnings: ReadyWarning[]
  note: string | null
}

export interface CampaignDetail {
  id: string
  brief: string
  channels: ChannelName[]
  cta_url: string | null
  status: CampaignStatus
  version: number
  created_at: string
  updated_at: string
  send_started_at: string | null
  completed_at: string | null
  generation: { in_progress: boolean }
  /** The languages the campaign writes for (D30): ["tr"] or ["tr", "en"]. */
  content_languages?: string[]
  /** A second text set per language, each language split in two (D30, R53). */
  ab_test?: boolean
  segment: SegmentVersion | null
  content: ContentVersion | null
  content_env: ContentEnv | null
  readiness: Readiness | null
  approval: Approval | null
  /** The plan of a scheduled send (D28): set while scheduled, kept after the start and when it could not start. */
  schedule?: SendPlan | null
}

/** A planned send (D28). */
export interface SendPlan {
  send_at: string
  /** Reachable people per approved channel when the plan was made. */
  estimate: Partial<Record<ChannelName, number>>
  /** Why a due plan did not start. */
  failure: 'audience_empty' | null
}

/** The answer of POST /send. */
export interface SendResult {
  id: string
  status: CampaignStatus
  version: number
  send_started_at: string
  queued: Partial<Record<ChannelName, number>>
}

export interface Counters {
  total: number
  pending: number
  in_flight: number
  retry: number
  sent: number
  failed: number
  skipped: number
}

/** One channel of the live status (R20a). */
export interface ChannelSnapshot extends Counters {
  sent_per_s: number
  requests_per_s: number
  attempts: number
  throttled: number
}

/** The live status of a send (D7, R21a). */
export interface Snapshot {
  seq: number
  campaign_id: string
  status: CampaignStatus
  version: number
  /** Sending, but the worker has not created the messages yet (R14a). */
  expanding?: boolean
  totals: Counters
  channels: Partial<Record<ChannelName, ChannelSnapshot>>
  failure_reasons: Record<string, number>
  skip_reasons: Record<string, number>
  /** Counters per text set when there is more than one (D30). */
  variants?: Record<string, Counters>
  progress: number
  as_of: string
  /** The database could not be read: the last numbers, not the numbers of now. */
  stale?: boolean
}

export interface Rendered {
  user_id?: number
  sms: string
  sms_length: number
  email_subject: string
  email_body: string
  subject_length: number
  body_length: number
  /** The text set this recipient gets (D30). */
  variant?: string
}

export interface Preview {
  worst_case: Rendered
  /** The other sets' worst cases (D30). */
  worst_cases?: Record<string, Rendered>
  recipient: Rendered | null
  recipients: { id: number; first_name: string; last_name: string }[]
}

export interface CampaignSummary {
  id: string
  brief_excerpt: string
  status: CampaignStatus
  channels: ChannelName[]
  version: number
  created_at: string
  updated_at: string
  /** The planned moment of a scheduled campaign (D28). */
  send_at?: string | null
}

export interface City {
  code: string
  display: string
}

export interface Meta {
  llm: { provider: 'mock' | 'claude'; reason: string; model: string }
  limits: { brief_min: number; brief_max: number; sms: number; email_subject: number; email_body: number }
  cities: City[]
  languages: string[]
  segment_fields: { name: string; kind: 'set' | 'count'; ops: string[] }[]
  send_rate_per_second?: number
}

// One recorded model call of a campaign (R32d): what the model produced and
// what the validators said. raw_output is data, shown as text only (R30b).
export interface LLMCall {
  id: string
  step: 'segment' | 'content'
  run_id: string
  attempt: number
  kind: 'initial' | 'retry' | 'repair'
  outcome: string
  provider: string
  prompt_version: string
  model: string
  served_model: string | null
  fallback_used: boolean
  effort: string
  stream: boolean
  latency_ms: number
  first_event_ms: number | null
  http_status: number | null
  input_tokens: number | null
  output_tokens: number | null
  stop_reason: string | null
  refusal_category: string | null
  error_code: string | null
  validation_errors: { path: string; code: string; params?: Record<string, unknown> }[]
  raw_output: string | null
  created_at: string
}
