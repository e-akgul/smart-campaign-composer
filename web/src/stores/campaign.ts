import { defineStore } from 'pinia'
import { ref } from 'vue'

import { request, toApiError, type ApiError } from '../api/client'
import type { CampaignDetail, ChannelName } from '../api/types'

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

  return { detail, loading, error, load, patch }
})
