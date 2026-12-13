import type { components } from '@/shared/api'

export type Chat = components['schemas']['Chat']

export type ChatPage = components['schemas']['ChatPage']

export type ChatMessage = components['schemas']['ChatMessage']

export type LastMessagePreview = components['schemas']['LastMessagePreview']

export type MessagePage = components['schemas']['MessagePage']

export type SendMessageRequest = {
  clientMessageId: components['schemas']['Id']
  text: string
  replyToId?: components['schemas']['Id']
}

export type ReadCursor = {
  lastReadMessageId: components['schemas']['Id']
  updatedAt: components['schemas']['Timestamp']
}
