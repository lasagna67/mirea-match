import { apiClient } from '@/shared/api'
import { env } from '@/shared/config/env'

import type {
  Chat,
  ChatPage,
  ChatMessage,
  MessagePage,
  SendMessageRequest,
  ReadCursor,
  CreateChatRequest,
  CreateChatResponse,
} from '../model/types'

function getDemoHeaders(role: string) {
  return env.enableMocks ? { 'X-Demo-Role': role } : undefined
}

export const chatApi = {
  async getList(role: string, q = '', signal?: AbortSignal): Promise<ChatPage> {
    const { data } = await apiClient.get<ChatPage>('/chats', {
      params: q ? { q } : {},

      signal,

      headers: getDemoHeaders(role),
    })

    return data
  },

  async getById(role: string, chatId: string, signal?: AbortSignal): Promise<Chat> {
    const { data } = await apiClient.get<Chat>(`/chats/${encodeURIComponent(chatId)}`, {
      signal,
      headers: getDemoHeaders(role),
    })

    return data
  },

  async getMessages(role: string, chatId: string, signal?: AbortSignal): Promise<MessagePage> {
    const { data } = await apiClient.get<MessagePage>(
      `/chats/${encodeURIComponent(chatId)}/messages`,
      {
        signal,
        headers: getDemoHeaders(role),
      },
    )

    return data
  },

  async sendMessage(role: string, chatId: string, input: SendMessageRequest): Promise<ChatMessage> {
    const { data } = await apiClient.post<ChatMessage>(
      `/chats/${encodeURIComponent(chatId)}/messages`,
      input,
      {
        headers: getDemoHeaders(role),
      },
    )

    return data
  },

  async markRead(role: string, chatId: string, lastReadMessageId: string): Promise<ReadCursor> {
    const { data } = await apiClient.put<ReadCursor>(
      `/chats/${encodeURIComponent(chatId)}/read-cursor`,
      { lastReadMessageId },
      {
        headers: getDemoHeaders(role),
      },
    )

    return data
  },

  async create(role: string, input: CreateChatRequest): Promise<CreateChatResponse> {
    const { data } = await apiClient.post<CreateChatResponse>('/chats', input, {
      headers: getDemoHeaders(role),
    })

    return data
  },
}
