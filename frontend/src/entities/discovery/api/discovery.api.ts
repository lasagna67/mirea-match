import { apiClient } from '@/shared/api'
import { env } from '@/shared/config/env'

import { writeSearchParams } from '../model/search-params'

import type { Candidate, DiscoveryPage, SearchFilters } from '../model/types'

function assertMockMode() {
  if (!env.enableMocks) {
    throw new Error('Discovery API ещё не подключён')
  }
}

export const discoveryApi = {
  async getList(filters: SearchFilters, signal?: AbortSignal): Promise<DiscoveryPage> {
    assertMockMode()

    const { data } = await apiClient.get<DiscoveryPage>('/discovery', {
      params: writeSearchParams(filters),
      signal,
    })

    return data
  },

  async getById(userId: string, signal?: AbortSignal): Promise<Candidate> {
    assertMockMode()

    const { data } = await apiClient.get<Candidate>(`/profiles/${encodeURIComponent(userId)}`, {
      signal,
    })

    return data
  },
}
