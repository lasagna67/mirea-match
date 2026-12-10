import { useMutation, useQueryClient } from '@tanstack/react-query'

import { chatApi, chatKeys } from '@/entities/chat'

import { matchKeys } from '@/entities/match'

import type { Match, MatchPage } from '@/entities/match'

export function useStartChat(role: string, match: Match) {
  const queryClient = useQueryClient()

  return useMutation({
    mutationFn: () =>
      chatApi.create(role, {
        matchId: match.matchId,
      }),

    retry: false,

    onSuccess: async (chat) => {
      await Promise.all([
        queryClient.cancelQueries({
          queryKey: matchKeys.detail(match.matchId),
        }),

        queryClient.cancelQueries({
          queryKey: matchKeys.lists(),
        }),

        queryClient.cancelQueries({
          queryKey: chatKeys.detail(chat.chatId),
        }),
      ])

      // Сохраняем информацию о новом чате.
      queryClient.setQueryData(chatKeys.detail(chat.chatId), chat)

      // Обновляем кеш конкретного мэтча.
      queryClient.setQueryData<Match>(matchKeys.detail(match.matchId), (previous) => ({
        ...(previous ?? match),

        chatId: chat.chatId,

        chatStatus: 'READY',
      }))

      // Обновляем список мэтчей.
      queryClient.setQueryData<MatchPage>(matchKeys.lists(), (previous) => {
        if (!previous) return previous

        return {
          ...previous,

          items: previous.items.map((item) =>
            item.matchId === match.matchId
              ? {
                  ...item,

                  chatId: chat.chatId,

                  chatStatus: 'READY',
                }
              : item,
          ),
        }
      })

      void queryClient.invalidateQueries({
        queryKey: chatKeys.lists(),
      })

      void queryClient.invalidateQueries({
        queryKey: matchKeys.lists(),
      })

      void queryClient.invalidateQueries({
        queryKey: matchKeys.detail(match.matchId),
      })
    },
  })
}
