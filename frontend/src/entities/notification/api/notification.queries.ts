import { queryOptions } from '@tanstack/react-query'

import { notificationApi } from './notification.api'

export const notificationKeys = {
  all: ['notifications'] as const,

  settings: (role: string | null) => [...notificationKeys.all, 'settings', role] as const,
}

export const notificationQueries = {
  settings: (role: string | null) =>
    queryOptions({
      queryKey: notificationKeys.settings(role),

      queryFn: ({ signal }) => notificationApi.getSettings(role ?? '', signal),

      enabled: Boolean(role),
    }),
}
