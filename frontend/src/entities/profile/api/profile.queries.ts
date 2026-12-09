import { queryOptions } from '@tanstack/react-query'

import type { Role } from '@/entities/session'

import { profileApi } from './profile.api'

export const profileKeys = {
  all: ['profile'] as const,

  own: (role: Role | null) => [...profileKeys.all, 'own', role] as const,
}

export const profileQueries = {
  own: (role: Role | null) =>
    queryOptions({
      queryKey: profileKeys.own(role),

      queryFn: ({ signal }) => {
        if (!role) {
          throw new Error('Нет активной сессии')
        }

        return profileApi.getOwn(role, signal)
      },

      enabled: Boolean(role),
      staleTime: 60_000,
    }),
}
