import { queryOptions } from '@tanstack/react-query'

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
    queryOptions({
      queryKey: discoveryKeys.list(filters),

      queryFn: ({ signal }) => discoveryApi.getList(filters, signal),

      enabled: filters.mode !== 'EVENTS' || Boolean(filters.eventId),
    }),

  detail: (userId: string) =>
    queryOptions({
      queryKey: discoveryKeys.detail(userId),

      queryFn: ({ signal }) => discoveryApi.getById(userId, signal),

      enabled: Boolean(userId),
    }),
}
