import { infiniteQueryOptions, queryOptions } from '@tanstack/react-query'

import { chatApi } from './chat.api'
import type { ChatMessage, MessagePage } from '../model/types'

export const chatKeys = {
  all: ['chats'] as const,
  lists: () => [...chatKeys.all, 'list'] as const,
  list: (role: string | null, q = '') => [...chatKeys.lists(), role, q.trim()] as const,
  detail: (chatId: string) => [...chatKeys.all, 'detail', chatId] as const,
  histories: () => [...chatKeys.all, 'messages'] as const,
  messages: (chatId: string) => [...chatKeys.histories(), chatId] as const,
}

export function mergeMessages(...pages: readonly ChatMessage[][]) {
  const byId = new Map<string, ChatMessage>()
  const byClient = new Map<string, string>()
  for (const message of pages.flat()) {
    if (message.clientMessageId) {
      const key = `${message.senderUserId}/${message.clientMessageId}`
      const previous = byClient.get(key)
      if (previous && previous !== message.messageId) byId.delete(previous)
      byClient.set(key, message.messageId)
    }
    const previous = byId.get(message.messageId)
    if (
      !previous ||
      previous.clientMessageId !== message.clientMessageId ||
      previous.senderUserId !== message.senderUserId ||
      previous.sentAt !== message.sentAt ||
      previous.text !== message.text ||
      (previous.replyToId ?? null) !== (message.replyToId ?? null)
    ) {
      byId.set(message.messageId, message)
    }
  }
  return [...byId.values()].sort(
    (a, b) => Date.parse(a.sentAt) - Date.parse(b.sentAt) || a.messageId.localeCompare(b.messageId),
  )
}

export const chatQueries = {
  list: (role: string | null, q = '') =>
    queryOptions({
      queryKey: chatKeys.list(role, q),
      queryFn: ({ signal }) => chatApi.getList(role ?? '', q.trim(), signal),
      enabled: Boolean(role),
    }),
  pages: (role: string, q: string) =>
    infiniteQueryOptions({
      queryKey: [...chatKeys.list(role, q), 'pages'],
      queryFn: ({ signal, pageParam }) => chatApi.getList(role, q.trim(), signal, pageParam),
      initialPageParam: undefined as string | undefined,
      getNextPageParam: (page) => page.nextCursor ?? undefined,
    }),
  detail: (role: string, chatId: string) =>
    queryOptions({
      queryKey: chatKeys.detail(chatId),
      queryFn: ({ signal }) => chatApi.getById(role, chatId, signal),
      enabled: Boolean(chatId),
    }),
  messages: (role: string, chatId: string) =>
    queryOptions({
      queryKey: chatKeys.messages(chatId),
      queryFn: async ({ client, signal }) => {
        const page = await chatApi.getMessages(role, chatId, signal)
        const previous = client.getQueryData<MessagePage>(chatKeys.messages(chatId))
        return previous
          ? {
              ...page,
              nextCursor: previous.nextCursor,
              items: mergeMessages(previous.items, page.items),
            }
          : page
      },
      enabled: Boolean(chatId),
      staleTime: Infinity,
      // Merge by message ID so prepending a page preserves references across index changes.
      structuralSharing: false,
    }),
}
