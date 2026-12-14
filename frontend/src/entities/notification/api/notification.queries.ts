import { infiniteQueryOptions, queryOptions } from '@tanstack/react-query'

import { useSessionStore } from '@/entities/session'

import { notificationApi } from './notification.api'

export const notificationKeys = {
  all: ['notifications'] as const,

  list: (accountId?: string, demoRole?: string) =>
    [...notificationKeys.all, 'list', accountId ?? null, demoRole ?? null] as const,

  unreadCount: (accountId?: string, demoRole?: string) =>
    [...notificationKeys.all, 'unread-count', accountId ?? null, demoRole ?? null] as const,

  settings: (role: string | null, accountId?: string) =>
    [...notificationKeys.all, 'settings', accountId ?? null, role] as const,
}

export const notificationQueries = {
  unreadCount: (accountId?: string, demoRole?: string) =>
    queryOptions({
      queryKey: notificationKeys.unreadCount(accountId, demoRole),
      queryFn: async ({ signal }) =>
        (await notificationApi.getList({ limit: 1 }, signal, demoRole)).unreadCount,
      enabled: () => notificationQueriesEnabled(accountId, demoRole),
      refetchInterval: () => notificationPollingInterval(accountId, demoRole),
      refetchIntervalInBackground: false,
    }),

  pages: (accountId?: string, demoRole?: string) =>
    infiniteQueryOptions({
      queryKey: notificationKeys.list(accountId, demoRole),
      queryFn: ({ signal, pageParam }) =>
        notificationApi.getList({ cursor: pageParam }, signal, demoRole),
      initialPageParam: undefined as string | undefined,
      getNextPageParam: (page) => page.nextCursor ?? undefined,
      enabled: () => notificationQueriesEnabled(accountId, demoRole),
      refetchInterval: () => notificationPollingInterval(accountId, demoRole),
      refetchIntervalInBackground: false,
    }),

  settings: (role: string | null, accountId?: string) =>
    queryOptions({
      queryKey: notificationKeys.settings(role, accountId),

      queryFn: ({ signal }) => notificationApi.getSettings(role ?? '', signal),

      enabled: () => notificationQueriesEnabled(accountId, role ?? undefined),
    }),
}

export function notificationPollingInterval(accountId?: string, demoRole?: string) {
  const session = useSessionStore.getState()
  return document.visibilityState === 'visible' &&
    (demoRole ||
      (session.status === 'authenticated' &&
        !session.loggingOut &&
        session.account?.userId === accountId))
    ? 15_000
    : false
}

function notificationQueriesEnabled(accountId?: string, demoRole?: string) {
  const session = useSessionStore.getState()
  return (
    Boolean(demoRole) ||
    Boolean(
      accountId &&
      session.status === 'authenticated' &&
      !session.loggingOut &&
      session.account?.userId === accountId,
    )
  )
}
