import { apiClient } from '@/shared/api'

import type { operations } from '@/shared/api'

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

  async sendMessage(
    role: string,
    chatId: operations['sendChatMessage']['parameters']['path']['chatId'],
    input: operations['sendChatMessage']['requestBody']['content']['application/json'],
  ) {
    const { data } = await apiClient.post<
      operations['sendChatMessage']['responses'][201]['content']['application/json']
    >(`/chats/${encodeURIComponent(chatId)}/messages`, input, {
      headers: { 'X-Demo-Role': role },
    })

    return data
  },

  async markRead(
    role: string,
    chatId: operations['updateChatReadCursor']['parameters']['path']['chatId'],
    lastReadMessageId: operations['updateChatReadCursor']['requestBody']['content']['application/json']['lastReadMessageId'],
  ) {
    const { data } = await apiClient.put<
      operations['updateChatReadCursor']['responses'][200]['content']['application/json']
    >(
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
