import { queryOptions } from '@tanstack/react-query'

import { chatApi } from './chat.api'

export const chatKeys = {
  all: ['chats'] as const,

  lists: () => [...chatKeys.all, 'list'] as const,

  list: (role: string | null, q = '') => [...chatKeys.lists(), role, q.trim()] as const,

  detail: (chatId: string) => [...chatKeys.all, 'detail', chatId] as const,

  messages: (chatId: string) => [...chatKeys.all, 'messages', chatId] as const,
}

export const chatQueries = {
  list: (role: string | null, q = '') =>
    queryOptions({
      queryKey: chatKeys.list(role, q),

      queryFn: ({ signal }) => chatApi.getList(role ?? '', q.trim(), signal),

      enabled: role === 'student' || role === 'teacher',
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

      queryFn: ({ signal }) => chatApi.getMessages(role, chatId, signal),

      enabled: Boolean(chatId),
    }),
}
