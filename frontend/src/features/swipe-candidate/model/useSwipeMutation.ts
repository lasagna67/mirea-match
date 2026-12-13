import { useMutation, useQueryClient } from '@tanstack/react-query'

import { discoveryKeys } from '@/entities/discovery'

import type { InfiniteData } from '@tanstack/react-query'

import type { DiscoveryPage } from '@/entities/discovery'

import { matchApi, matchKeys } from '@/entities/match'

import type { IncomingLikePage, MatchPage, SwipeDecision } from '@/entities/match'

type SwipeInput = {
  targetUserId: string
  decision: SwipeDecision
}

export function useSwipeMutation() {
  const queryClient = useQueryClient()

  return useMutation({
    mutationFn: ({ targetUserId, decision }: SwipeInput) =>
      matchApi.swipe(targetUserId, { decision }),

    retry: false,

    onSuccess: async (result) => {
      await Promise.all([
        queryClient.cancelQueries({
          queryKey: discoveryKeys.lists(),
        }),

        queryClient.cancelQueries({
          queryKey: matchKeys.incoming(),
        }),

        queryClient.cancelQueries({
          queryKey: matchKeys.lists(),
        }),
      ])

      // Удаляем кандидата из поиска.
      queryClient.setQueriesData<InfiniteData<DiscoveryPage>>(
        {
          queryKey: discoveryKeys.lists(),
        },
        (previous) => {
          if (!previous) return previous

          return {
            ...previous,

            pages: previous.pages.map((page) => ({
              ...page,
              items: page.items.filter((candidate) => candidate.userId !== result.targetUserId),
            })),
          }
        },
      )

      // Удаляем обработанную входящую заявку.
      queryClient.setQueryData<IncomingLikePage>(matchKeys.incoming(), (previous) => {
        if (!previous) return previous

        return {
          ...previous,

          items: previous.items.filter((like) => like.sender.userId !== result.targetUserId),
        }
      })

      const match = result.match

      if (match) {
        // Кеш конкретного мэтча.
        queryClient.setQueryData(matchKeys.detail(match.matchId), match)

        // Сразу добавляем мэтч в список.
        queryClient.setQueryData<MatchPage>(matchKeys.lists(), (previous) => {
          if (!previous) return previous

          return {
            ...previous,

            items: [match, ...previous.items.filter((item) => item.matchId !== match.matchId)],
          }
        })
      }

      // Поиск не перезапрашиваем после каждого свайпа.
      void queryClient.invalidateQueries({
        queryKey: discoveryKeys.lists(),
        refetchType: 'none',
      })

      // Сверяем списки с сервером.
      void queryClient.invalidateQueries({
        queryKey: matchKeys.incoming(),
      })

      void queryClient.invalidateQueries({
        queryKey: matchKeys.lists(),
      })
    },
  })
}
