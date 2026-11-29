import { defineStore } from 'pinia'
import { ref } from 'vue'

import { request, toApiError, type ApiError } from '../api/client'
import type { Meta } from '../api/types'

// Server facts the UI needs: the active LLM provider (R28g), limits, cities
// and the segment field registry.
export const useMetaStore = defineStore('meta', () => {
  const meta = ref<Meta | null>(null)
  const error = ref<ApiError | null>(null)
  let pending: Promise<void> | null = null

  function load(): Promise<void> {
    if (meta.value) return Promise.resolve()
    pending ??= request<Meta>('/api/meta')
      .then((r) => {
        meta.value = r.data
        error.value = null
      })
      .catch((e: unknown) => {
        error.value = toApiError(e)
      })
      .finally(() => {
        pending = null
      })
    return pending
  }

  return { meta, error, load }
})
