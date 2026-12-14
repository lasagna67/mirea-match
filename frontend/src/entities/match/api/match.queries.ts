import { infiniteQueryOptions, queryOptions } from '@tanstack/react-query'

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

  listPages: () =>
    infiniteQueryOptions({
      queryKey: [...matchKeys.lists(), 'pages'],
      queryFn: ({ signal, pageParam }) => matchApi.getList(signal, pageParam),
      initialPageParam: undefined as string | undefined,
      getNextPageParam: (page) => page.nextCursor ?? undefined,
      refetchInterval: ({ state }) =>
        state.data?.pages.some((page) => page.items.some((match) => match.chatStatus === 'PENDING'))
          ? 1000
          : false,
    }),
  incomingPages: () =>
    infiniteQueryOptions({
      queryKey: [...matchKeys.incoming(), 'pages'],
      queryFn: ({ signal, pageParam }) => matchApi.getIncoming(signal, pageParam),
      initialPageParam: undefined as string | undefined,
      getNextPageParam: (page) => page.nextCursor ?? undefined,
    }),
  detail: (matchId: string) =>
    queryOptions({
      queryKey: matchKeys.detail(matchId),

      queryFn: ({ signal }) => matchApi.getById(matchId, signal),
      refetchInterval: ({ state }) => (state.data?.chatStatus === 'PENDING' ? 1000 : false),

      enabled: Boolean(matchId),
    }),
}
