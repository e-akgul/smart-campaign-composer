// Shapes of the API responses (docs/api.md).

export type CampaignStatus = 'draft' | 'approved' | 'sending' | 'completed' | 'completed_with_failures'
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

export interface ContentVersion {
  id: string
  seq: number
  source: 'llm' | 'human'
  content: ContentTexts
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
  bounds: { sms: Record<string, number>; email: Record<string, number> }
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
  generation: { in_progress: boolean }
  segment: SegmentVersion | null
  content: ContentVersion | null
  content_env: ContentEnv | null
}

export interface Rendered {
  user_id?: number
  sms: string
  sms_length: number
  email_subject: string
  email_body: string
  subject_length: number
  body_length: number
}

export interface Preview {
  worst_case: Rendered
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
}
