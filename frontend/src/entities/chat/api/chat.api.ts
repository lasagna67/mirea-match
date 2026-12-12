import { apiClient } from '@/shared/api'

import type { operations } from '@/shared/api'

import type { Chat, ChatMessage, ReadCursor, SendMessageRequest } from '../model/types'

export const chatApi = {
  async getList(
    role: string,
    q: NonNullable<operations['listChats']['parameters']['query']>['q'] = '',
    signal?: AbortSignal,
  ) {
    const { data } = await apiClient.get<
      operations['listChats']['responses'][200]['content']['application/json']
    >('/chats', {
      params: q ? { q } : {},

      signal,

      headers: { 'X-Demo-Role': role },
    })

    return data
  },

  async getById(
    role: string,
    chatId: operations['getChat']['parameters']['path']['chatId'],
    signal?: AbortSignal,
  ) {
    const { data } = await apiClient.get<
      operations['getChat']['responses'][200]['content']['application/json']
    >(`/chats/${encodeURIComponent(chatId)}`, {
      signal,
      headers: { 'X-Demo-Role': role },
    })

    return data
  },

  async getMessages(
    role: string,
    chatId: operations['listChatMessages']['parameters']['path']['chatId'],
    signal?: AbortSignal,
  ) {
    const { data } = await apiClient.get<
      operations['listChatMessages']['responses'][200]['content']['application/json']
    >(`/chats/${encodeURIComponent(chatId)}/messages`, {
      signal,
      headers: { 'X-Demo-Role': role },
    })

    return data
  },

  async sendMessage(role: string, chatId: Chat['chatId'], input: SendMessageRequest) {
    const { data } = await apiClient.post<ChatMessage>(
      `/chats/${encodeURIComponent(chatId)}/messages`,
      input,
      {
        headers: { 'X-Demo-Role': role },
      },
    )

    return data
  },

  async markRead(
    role: string,
    chatId: Chat['chatId'],
    lastReadMessageId: ReadCursor['lastReadMessageId'],
  ) {
    const { data } = await apiClient.put<ReadCursor>(
      `/chats/${encodeURIComponent(chatId)}/read-cursor`,
      { lastReadMessageId },
      {
        headers: { 'X-Demo-Role': role },
      },
    )

    return data
  },

  async create(
    role: string,
    input: operations['createChat']['requestBody']['content']['application/json'],
  ) {
    const { data } = await apiClient.post<
      operations['createChat']['responses'][201]['content']['application/json']
    >('/chats', input, {
      headers: { 'X-Demo-Role': role },
    })

    return data
  },
}
