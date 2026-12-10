import { apiClient } from '@/shared/api'
import { env } from '@/shared/config/env'

import type { IncomingLikePage, Match, MatchPage, SwipeRequest, SwipeResult } from '../model/types'

function assertMockMode() {
  if (!env.enableMocks) {
    throw new Error('Match API ещё не подключён')
  }
}

export const matchApi = {
  async swipe(targetUserId: string, body: SwipeRequest): Promise<SwipeResult> {
    assertMockMode()

    const { data } = await apiClient.put<SwipeResult>(
      `/me/swipes/${encodeURIComponent(targetUserId)}`,
      body,
    )

    return data
  },

  async getById(matchId: string, signal?: AbortSignal): Promise<Match> {
    assertMockMode()

    const { data } = await apiClient.get<Match>(`/matches/${encodeURIComponent(matchId)}`, {
      signal,
    })

    return data
  },

  async getIncoming(signal?: AbortSignal): Promise<IncomingLikePage> {
    assertMockMode()

    const { data } = await apiClient.get<IncomingLikePage>('/me/incoming-likes', { signal })

    return data
  },

  async getList(signal?: AbortSignal): Promise<MatchPage> {
    assertMockMode()

    const { data } = await apiClient.get<MatchPage>('/matches', { signal })

    return data
  },
}
