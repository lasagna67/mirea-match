import { useMutation } from '@tanstack/react-query'

import { useChatSession } from '@/entities/chat'
import type { SendMessageRequest } from '@/entities/chat'

export function useSendMessage(chatId: string) {
  const { transport } = useChatSession()
  return useMutation({
    mutationFn: (input: SendMessageRequest) => transport.send(chatId, input),
    retry: false,
  })
}
