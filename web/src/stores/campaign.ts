import { defineStore } from 'pinia'
import { ref } from 'vue'

import { request, toApiError, type ApiError } from '../api/client'
import type { CampaignDetail, ChannelName, SegmentInput } from '../api/types'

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

  return { detail, loading, error, load, refresh, patch, generating, generateSegment, putSegment }
})
