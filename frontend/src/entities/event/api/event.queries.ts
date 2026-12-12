import { infiniteQueryOptions, queryOptions } from '@tanstack/react-query'

import { normalizeApiError } from '@/shared/api'

import type { EventListParams } from '../model/types'
import { eventApi } from './event.api'

export const eventKeys = {
  all: ['events'] as const,
  account: (accountId?: string) => [...eventKeys.all, accountId ?? null] as const,
  lists: (accountId?: string) => [...eventKeys.account(accountId), 'list'] as const,
  list: (params: EventListParams, accountId?: string) =>
    [...eventKeys.lists(accountId), params] as const,
  detail: (eventId: string, accountId?: string) =>
    [...eventKeys.account(accountId), 'detail', eventId] as const,
  members: (eventId: string, accountId?: string) =>
    [...eventKeys.account(accountId), 'members', eventId] as const,
}

export const eventQueries = {
  list: (params: EventListParams = {}) =>
    queryOptions({
      queryKey: [...eventKeys.list(params), 'single'] as const,
      queryFn: ({ signal }) => eventApi.getList(params, signal),
    }),

  pages: (params: Omit<EventListParams, 'cursor'>, accountId?: string) =>
    infiniteQueryOptions({
      queryKey: eventKeys.list(params, accountId),
      queryFn: ({ signal, pageParam }) =>
        eventApi.getList({ ...params, cursor: pageParam }, signal),
      initialPageParam: undefined as string | undefined,
      getNextPageParam: (page) => page.nextCursor ?? undefined,
    }),

  detail: (eventId: string, accountId?: string) =>
    queryOptions({
      queryKey: eventKeys.detail(eventId, accountId),
      queryFn: ({ signal }) => eventApi.getById(eventId, signal),
      enabled: Boolean(eventId),
      retry: (count, error) => {
        const { status } = normalizeApiError(error)
        return count < 1 && (status === undefined || status >= 500)
      },
    }),

  members: (eventId: string, accountId?: string) =>
    infiniteQueryOptions({
      queryKey: eventKeys.members(eventId, accountId),
      queryFn: ({ signal, pageParam }) =>
        eventApi.getMembers(eventId, { cursor: pageParam }, signal),
      initialPageParam: undefined as string | undefined,
      getNextPageParam: (page) => page.nextCursor ?? undefined,
    }),
}
