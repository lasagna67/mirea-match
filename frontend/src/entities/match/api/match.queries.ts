import { queryOptions } from '@tanstack/react-query'

import { matchApi } from './match.api'

export const matchKeys = {
  all: ['matches'] as const,

  lists: () => [...matchKeys.all, 'list'] as const,

  incoming: () => [...matchKeys.all, 'incoming'] as const,

  detail: (matchId: string) => [...matchKeys.all, 'detail', matchId] as const,
}

export const matchQueries = {
  list: () =>
    queryOptions({
      queryKey: matchKeys.lists(),

      queryFn: ({ signal }) => matchApi.getList(signal),
    }),

  incoming: () =>
    queryOptions({
      queryKey: matchKeys.incoming(),

      queryFn: ({ signal }) => matchApi.getIncoming(signal),
    }),

  detail: (matchId: string) =>
    queryOptions({
      queryKey: matchKeys.detail(matchId),

      queryFn: ({ signal }) => matchApi.getById(matchId, signal),

      enabled: Boolean(matchId),
    }),
}
