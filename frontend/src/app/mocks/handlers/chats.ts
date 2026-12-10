import { delay, http, HttpResponse } from 'msw'

import type { ChatPage } from '@/entities/chat'

import { env } from '@/shared/config/env'

import { mockChats } from '../data/chats'

const baseUrl = env.apiUrl

const mockConfig = {
  failList: false,
  delay: 500,
}

export const chatHandlers = [
  http.get(`${baseUrl}/chats`, async ({ request }) => {
    await delay(mockConfig.delay)

    if (mockConfig.failList) {
      return HttpResponse.json(
        {
          error: {
            code: 'SERVICE_UNAVAILABLE',
            message: 'Сервис чатов временно недоступен',
          },
        },
        { status: 503 },
      )
    }

    const role = request.headers.get('X-Demo-Role')

    if (role !== 'student' && role !== 'teacher') {
      return HttpResponse.json(
        {
          error: {
            code: 'FORBIDDEN',
            message: 'Нет доступа к чатам',
          },
        },
        { status: 403 },
      )
    }

    const params = new URL(request.url).searchParams

    const q = (params.get('q') ?? '').trim().toLowerCase()

    const chats = role === 'student' ? Array.from(mockChats.values()) : []

    const items = chats
      .filter((chat) => chat.participant.displayName.toLowerCase().includes(q))
      .sort((a, b) => {
        const aTime = a.lastMessage?.sentAt ?? a.createdAt

        const bTime = b.lastMessage?.sentAt ?? b.createdAt

        return Date.parse(bTime) - Date.parse(aTime)
      })

    return HttpResponse.json({
      items,
      nextCursor: null,
    } satisfies ChatPage)
  }),
]
