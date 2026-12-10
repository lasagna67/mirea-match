import { apiClient } from '@/shared/api'
import { env } from '@/shared/config/env'

import type { ChatPage } from '../model/types'

export const chatApi = {
  async getList(role: string, q = '', signal?: AbortSignal): Promise<ChatPage> {
    const { data } = await apiClient.get<ChatPage>('/chats', {
      params: q ? { q } : {},

      signal,

      headers: env.enableMocks ? { 'X-Demo-Role': role } : undefined,
    })

    return data
  },
}
