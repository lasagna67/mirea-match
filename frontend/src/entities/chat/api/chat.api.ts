import { apiClient } from '@/shared/api'
import type { operations } from '@/shared/api'

export type HistoryParams = { limit?: number } & (
  { before?: string; after?: never } | { after?: string; before?: never }
)

function config(role: string, signal?: AbortSignal) {
  return { signal, headers: { 'X-Demo-Role': role } }
}

export const chatApi = {
  async getList(role: string, q = '', signal?: AbortSignal, cursor?: string) {
    type Response = operations['listChats']['responses'][200]['content']['application/json']
    return (
      await apiClient.get<Response>('/chats', {
        ...config(role, signal),
        params: { q: q || undefined, cursor },
      })
    ).data
  },

  async getById(role: string, chatId: string, signal?: AbortSignal) {
    type Response = operations['getChat']['responses'][200]['content']['application/json']
    return (
      await apiClient.get<Response>(`/chats/${encodeURIComponent(chatId)}`, config(role, signal))
    ).data
  },

  async getMessages(
    role: string,
    chatId: string,
    signal?: AbortSignal,
    params: HistoryParams = {},
  ) {
    type Response = operations['listChatMessages']['responses'][200]['content']['application/json']
    return (
      await apiClient.get<Response>(`/chats/${encodeURIComponent(chatId)}/messages`, {
        ...config(role, signal),
        params,
      })
    ).data
  },
}
