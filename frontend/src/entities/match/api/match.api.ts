import { useDemoSessionStore } from '@/entities/session'
import { apiClient } from '@/shared/api'
import type { operations } from '@/shared/api'

const headers = () => ({ 'X-Demo-Role': useDemoSessionStore.getState().role ?? undefined })
const path = (id: string) => `/matches/${encodeURIComponent(id)}`

export const matchApi = {
  async swipe(
    targetUserId: string,
    body: operations['applySwipe']['requestBody']['content']['application/json'],
  ) {
    return (
      await apiClient.put<
        operations['applySwipe']['responses'][200]['content']['application/json']
      >(`/me/swipes/${encodeURIComponent(targetUserId)}`, body, { headers: headers() })
    ).data
  },
  async getById(matchId: string, signal?: AbortSignal) {
    return (
      await apiClient.get<operations['getMatch']['responses'][200]['content']['application/json']>(
        path(matchId),
        { signal, headers: headers() },
      )
    ).data
  },
  async getIncoming(signal?: AbortSignal, cursor?: string) {
    return (
      await apiClient.get<
        operations['listIncomingLikes']['responses'][200]['content']['application/json']
      >('/me/incoming-likes', { signal, params: { cursor }, headers: headers() })
    ).data
  },
  async getList(signal?: AbortSignal, cursor?: string) {
    return (
      await apiClient.get<
        operations['listConfirmedMatches']['responses'][200]['content']['application/json']
      >('/matches', { signal, params: { cursor }, headers: headers() })
    ).data
  },
  async cancel(matchId: string) {
    const body: operations['cancelMatch']['requestBody']['content']['application/json'] = {
      status: 'CANCELED',
    }
    return (
      await apiClient.patch<
        operations['cancelMatch']['responses'][200]['content']['application/json']
      >(path(matchId), body, { headers: headers() })
    ).data
  },
}
