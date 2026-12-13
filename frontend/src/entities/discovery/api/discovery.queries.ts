import { infiniteQueryOptions } from '@tanstack/react-query'

import { discoveryApi } from './discovery.api'
import { writeSearchParams } from '../model/search-params'

import type { SearchFilters } from '../model/types'

export const discoveryKeys = {
  all: ['discovery'] as const,

  lists: () => [...discoveryKeys.all, 'list'] as const,

  list: (filters: SearchFilters) =>
    [...discoveryKeys.lists(), writeSearchParams(filters).toString()] as const,

  detail: (userId: string) => [...discoveryKeys.all, 'detail', userId] as const,
}

export const discoveryQueries = {
  list: (filters: SearchFilters) =>
    infiniteQueryOptions({
      queryKey: discoveryKeys.list(filters),

      queryFn: ({ signal, pageParam }) => discoveryApi.getList(filters, signal, pageParam),
      initialPageParam: undefined as string | undefined,
      getNextPageParam: (page) => page.nextCursor ?? undefined,
      enabled: filters.mode !== 'EVENTS' || Boolean(filters.eventId),
    }),
}
