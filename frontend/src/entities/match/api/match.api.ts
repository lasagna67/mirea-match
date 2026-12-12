import { apiClient, requireDemoApi } from '@/shared/api'

import type { operations } from '@/shared/api'

export const matchApi = {
  async swipe(
    targetUserId: operations['applySwipe']['parameters']['path']['targetUserId'],
    body: operations['applySwipe']['requestBody']['content']['application/json'],
  ) {
    const path = `/me/swipes/${encodeURIComponent(targetUserId)}`
    requireDemoApi('PUT', path)

    const { data } = await apiClient.put<
      operations['applySwipe']['responses'][200]['content']['application/json']
    >(path, body)

    return data
  },

  async getById(
    matchId: operations['getMatch']['parameters']['path']['matchId'],
    signal?: AbortSignal,
  ) {
    const path = `/matches/${encodeURIComponent(matchId)}`
    requireDemoApi('GET', path)

    const { data } = await apiClient.get<
      operations['getMatch']['responses'][200]['content']['application/json']
    >(path, {
      signal,
    })

    return data
  },

  async getIncoming(signal?: AbortSignal) {
    const path = '/me/incoming-likes'
    requireDemoApi('GET', path)

    const { data } = await apiClient.get<
      operations['listIncomingLikes']['responses'][200]['content']['application/json']
    >(path, { signal })

    return data
  },

  async getList(signal?: AbortSignal) {
    const path = '/matches'
    requireDemoApi('GET', path)

    const { data } = await apiClient.get<
      operations['listConfirmedMatches']['responses'][200]['content']['application/json']
    >(path, { signal })

    return data
  },
}
