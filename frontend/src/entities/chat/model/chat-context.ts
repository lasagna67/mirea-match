import { createContext, useContext, useSyncExternalStore } from 'react'

import type { Role } from '@/entities/session'
import type { ChatTransport } from './chat-transport'

export const ChatContext = createContext<{
  transport: ChatTransport
  role?: Role
  userId?: string
} | null>(null)

export function useChatSession() {
  const session = useContext(ChatContext)
  if (!session) throw new Error('ChatProvider is required')
  return session
}

export function useChatConnection<T>(
  select: (state: ReturnType<ChatTransport['getSnapshot']>) => T,
) {
  const { transport } = useChatSession()
  return useSyncExternalStore(transport.subscribe, () => select(transport.getSnapshot()))
}
