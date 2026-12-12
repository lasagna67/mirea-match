import { apiClient, requireDemoApi } from '@/shared/api'

import type { operations } from '@/shared/api'

import { writeSearchParams } from '../model/search-params'

import type { Candidate, DiscoveryPage, SearchFilters } from '../model/types'

// Demo search filters by labels and gender and renders a demo candidate projection.
export const discoveryApi = {
  async getList(filters: SearchFilters, signal?: AbortSignal): Promise<DiscoveryPage> {
    requireDemoApi('GET', '/discovery')

    const { data } = await apiClient.get<DiscoveryPage>('/discovery', {
      params: writeSearchParams(filters),
      signal,
    })

    return data
  },

  async getById(
    userId: operations['getPublicProfile']['parameters']['path']['userId'],
    signal?: AbortSignal,
  ): Promise<Candidate> {
    const path = `/profiles/${encodeURIComponent(userId)}`
    requireDemoApi('GET', path)

    const { data } = await apiClient.get<Candidate>(path, {
      signal,
    })

    return data
  },
}
