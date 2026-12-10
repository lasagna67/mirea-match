import { useMutation, useQueryClient } from '@tanstack/react-query'

import { chatApi, chatKeys } from '@/entities/chat'

import type { MessagePage, SendMessageRequest } from '@/entities/chat'

export function useSendMessage(role: string, chatId: string) {
  const queryClient = useQueryClient()

  return useMutation({
    mutationFn: (input: SendMessageRequest) => chatApi.sendMessage(role, chatId, input),

    retry: false,

    onSuccess: async (message) => {
      await queryClient.cancelQueries({
        queryKey: chatKeys.messages(chatId),
      })

      queryClient.setQueryData<MessagePage>(chatKeys.messages(chatId), (previous) => {
        if (!previous) return previous

        if (previous.items.some((item) => item.messageId === message.messageId)) {
          return previous
        }

        return {
          ...previous,

          items: [...previous.items, message],
        }
      })

      void queryClient.invalidateQueries({
        queryKey: chatKeys.messages(chatId),
      })

      void queryClient.invalidateQueries({
        queryKey: chatKeys.detail(chatId),
      })

      void queryClient.invalidateQueries({
        queryKey: chatKeys.lists(),
      })
    },
  })
}
