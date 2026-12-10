import { useMutation, useQueryClient } from '@tanstack/react-query'

import { discoveryKeys } from '@/entities/discovery'

import type { DiscoveryPage } from '@/entities/discovery'

import { matchApi, matchKeys } from '@/entities/match'

import type { SwipeDecision } from '@/entities/match'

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
      // Не позволяем старому GET-запросу
      // вернуть уже просмотренную карточку.
      await queryClient.cancelQueries({
        queryKey: discoveryKeys.lists(),
      })

      // Удаляем кандидата из всех
      // закешированных вариантов выдачи.
      queryClient.setQueriesData<DiscoveryPage>(
        {
          queryKey: discoveryKeys.lists(),
        },
        (previous) => {
          if (!previous) return previous

          return {
            ...previous,

            items: previous.items.filter((candidate) => candidate.userId !== result.targetUserId),
          }
        },
      )

      // Помечаем выдачу устаревшей,
      // но не делаем GET после каждого свайпа.
      void queryClient.invalidateQueries({
        queryKey: discoveryKeys.lists(),
        refetchType: 'none',
      })

      if (result.match) {
        queryClient.setQueryData(matchKeys.detail(result.match.matchId), result.match)

        void queryClient.invalidateQueries({
          queryKey: matchKeys.lists(),
        })
      }
    },
  })
}
