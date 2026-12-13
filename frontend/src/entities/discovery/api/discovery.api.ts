import { useDemoSessionStore } from '@/entities/session'
import { apiClient } from '@/shared/api'
import type { operations } from '@/shared/api'

import { writeSearchParams } from '../model/search-params'
import type { DiscoveryPage, SearchFilters } from '../model/types'

export const discoveryApi = {
  async getList(
    filters: SearchFilters,
    signal?: AbortSignal,
    cursor?: string,
  ): Promise<DiscoveryPage> {
    const params = writeSearchParams(filters)
    if (cursor) params.set('cursor', cursor)
    const { data } = await apiClient.get<
      operations['listDiscoveryCandidates']['responses'][200]['content']['application/json']
    >('/discovery', {
      params,
      signal,
      headers: { 'X-Demo-Role': useDemoSessionStore.getState().role ?? undefined },
    })
    return {
      nextCursor: data.nextCursor,
      items: data.items.map((profile) => ({
        userId: profile.userId,
        firstName: profile.firstName ?? profile.displayName,
        lastName: profile.lastName ?? '',
        institute: profile.institute ?? '',
        course: profile.course ?? null,
        bio: profile.bio ?? '',
        photos: profile.avatarUrl ? [profile.avatarUrl] : [],
        interests: profile.tags
          .filter((tag) => 'type' in tag && tag.type === 'INTEREST')
          .map(({ title }) => title),
        skills: profile.tags
          .filter((tag) => 'type' in tag && tag.type === 'SKILL')
          .map(({ title }) => title),
        tags: profile.tags.filter((tag) => !('type' in tag)).map(({ title }) => title),
        goals: profile.goals.map(({ title }) => title),
      })),
    }
  },
}
