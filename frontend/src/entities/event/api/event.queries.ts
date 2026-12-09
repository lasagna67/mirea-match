import { queryOptions } from '@tanstack/react-query'

import type { EventListParams } from '../model/types'
import { eventApi } from './event.api'

export const eventKeys = {
  all: ['events'] as const,

  lists: () => [...eventKeys.all, 'list'] as const,

  list: (params: EventListParams) => [...eventKeys.lists(), params] as const,

  details: () => [...eventKeys.all, 'detail'] as const,

  detail: (eventId: string) => [...eventKeys.details(), eventId] as const,
}

export const eventQueries = {
  list: (params: EventListParams = {}) =>
    queryOptions({
      queryKey: eventKeys.list(params),
      queryFn: ({ signal }) => eventApi.getList(params, signal),
    }),

  detail: (eventId: string) =>
    queryOptions({
      queryKey: eventKeys.detail(eventId),
      queryFn: ({ signal }) => eventApi.getById(eventId, signal),
      enabled: Boolean(eventId),
    }),
}
