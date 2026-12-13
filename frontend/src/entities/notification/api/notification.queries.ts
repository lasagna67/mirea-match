import { infiniteQueryOptions, queryOptions } from '@tanstack/react-query'

import { notificationApi } from './notification.api'

export const notificationKeys = {
  all: ['notifications'] as const,

  list: (accountId?: string, demoRole?: string) =>
    [...notificationKeys.all, 'list', accountId ?? null, demoRole ?? null] as const,

  unreadCount: (accountId?: string, demoRole?: string) =>
    [...notificationKeys.all, 'unread-count', accountId ?? null, demoRole ?? null] as const,

  settings: (role: string | null) => [...notificationKeys.all, 'settings', role] as const,
}

export const notificationQueries = {
  unreadCount: (accountId?: string, demoRole?: string) =>
    queryOptions({
      queryKey: notificationKeys.unreadCount(accountId, demoRole),
      queryFn: async ({ signal }) =>
        (await notificationApi.getList({ limit: 1 }, signal, demoRole)).unreadCount,
      enabled: Boolean(accountId || demoRole),
    }),

  pages: (accountId?: string, demoRole?: string) =>
    infiniteQueryOptions({
      queryKey: notificationKeys.list(accountId, demoRole),
      queryFn: ({ signal, pageParam }) =>
        notificationApi.getList({ cursor: pageParam }, signal, demoRole),
      initialPageParam: undefined as string | undefined,
      getNextPageParam: (page) => page.nextCursor ?? undefined,
      enabled: Boolean(accountId || demoRole),
    }),

  settings: (role: string | null) =>
    queryOptions({
      queryKey: notificationKeys.settings(role),

      queryFn: ({ signal }) => notificationApi.getSettings(role ?? '', signal),

      enabled: Boolean(role),
    }),
}
