import { delay, http, HttpResponse } from 'msw'

import { env } from '@/shared/config/env'

import type { ChatPage, ChatMessage, MessagePage, ReadCursor } from '@/entities/chat'

import { mockChats, mockMessages, mockReadCursors } from '../data/chats'

import { mockProfiles } from '../data/profiles'

import type { Chat } from '@/entities/chat'

import { mockMatches } from '../data/swipes'

const baseUrl = env.apiUrl

const mockConfig = {
  failList: false,
  failDetail: false,
  failMessages: false,
  failSend: false,
  failRead: false,
  failCreate: false,
  delay: 500,
}

function chatError(status: number, code: string, message: string) {
  return HttpResponse.json(
    {
      error: {
        code,
        message,
      },
    },
    { status },
  )
}

function unavailable() {
  return chatError(503, 'SERVICE_UNAVAILABLE', 'Сервис чатов временно недоступен')
}

function notFound() {
  return chatError(404, 'NOT_FOUND', 'Диалог не найден')
}

function findAccessibleChat(request: Request, chatId: string) {
  const role = request.headers.get('X-Demo-Role')

  // Пока тестовые диалоги принадлежат
  // только демостуденту.
  if (role !== 'student') {
    return undefined
  }

  return mockChats.get(chatId)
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

  http.get(`${baseUrl}/chats/:chatId`, async ({ request, params }) => {
    await delay(mockConfig.delay)

    if (mockConfig.failDetail) {
      return unavailable()
    }

    const chat = findAccessibleChat(request, String(params.chatId))

    if (!chat) {
      return notFound()
    }

    return HttpResponse.json(chat)
  }),

  http.get(`${baseUrl}/chats/:chatId/messages`, async ({ request, params }) => {
    await delay(mockConfig.delay)

    if (mockConfig.failMessages) {
      return unavailable()
    }

    const chatId = String(params.chatId)

    const chat = findAccessibleChat(request, chatId)

    if (!chat) {
      return notFound()
    }

    const items = mockMessages.get(chatId) ?? []

    return HttpResponse.json({
      items,

      nextCursor: null,

      syncCursor: items.at(-1)?.messageId ?? 'initial',
    } satisfies MessagePage)
  }),

  http.post(`${baseUrl}/chats/:chatId/messages`, async ({ request, params }) => {
    await delay(mockConfig.delay)

    if (mockConfig.failSend) {
      return unavailable()
    }

    const chatId = String(params.chatId)

    const chat = findAccessibleChat(request, chatId)

    if (!chat) {
      return notFound()
    }

    if (chat.readOnly) {
      return chatError(403, 'FORBIDDEN', 'Отправка сообщений недоступна')
    }

    const raw: unknown = await request.json().catch(() => null)

    if (!raw || typeof raw !== 'object') {
      return chatError(400, 'BAD_REQUEST', 'Некорректное тело запроса')
    }

    const body = raw as Record<string, unknown>

    if (
      typeof body.text !== 'string' ||
      !body.text.trim() ||
      body.text.length > 1000 ||
      typeof body.clientMessageId !== 'string' ||
      !body.clientMessageId
    ) {
      return chatError(422, 'VALIDATION_ERROR', 'Некорректное сообщение')
    }

    if (body.replyToId !== undefined && typeof body.replyToId !== 'string') {
      return chatError(422, 'VALIDATION_ERROR', 'Некорректный идентификатор ответа')
    }

    const senderUserId = mockProfiles.student.userId

    const messages = mockMessages.get(chatId) ?? []

    const text = body.text.trim()

    const replyToId = typeof body.replyToId === 'string' ? body.replyToId : null

    // Защита от повторной отправки.
    const existing = messages.find(
      (message) =>
        message.senderUserId === senderUserId && message.clientMessageId === body.clientMessageId,
    )

    if (existing) {
      if (existing.text !== text || (existing.replyToId ?? null) !== replyToId) {
        return chatError(409, 'CONFLICT', 'Идентификатор сообщения уже используется')
      }

      return HttpResponse.json(existing)
    }

    // Ответ возможен только на сообщение
    // из текущего диалога.
    if (replyToId !== null && !messages.some((message) => message.messageId === replyToId)) {
      return chatError(422, 'VALIDATION_ERROR', 'Сообщение для ответа не найдено')
    }

    const message: ChatMessage = {
      messageId: crypto.randomUUID(),

      clientMessageId: body.clientMessageId,

      chatId,

      senderUserId,

      text,

      replyToId,

      sentAt: new Date().toISOString(),
    }

    mockMessages.set(chatId, [...messages, message])

    chat.lastMessage = {
      messageId: message.messageId,

      senderUserId,

      text: message.text.slice(0, 250),

      sentAt: message.sentAt,
    }

    return HttpResponse.json(message, {
      status: 201,
    })
  }),

  http.put(`${baseUrl}/chats/:chatId/read-cursor`, async ({ request, params }) => {
    await delay(mockConfig.delay)

    if (mockConfig.failRead) {
      return unavailable()
    }

    const chatId = String(params.chatId)

    const chat = findAccessibleChat(request, chatId)

    if (!chat) {
      return notFound()
    }

    const body = (await request.json().catch(() => null)) as {
      lastReadMessageId?: string
    } | null

    const messages = mockMessages.get(chatId) ?? []

    const index = messages.findIndex((message) => message.messageId === body?.lastReadMessageId)

    if (index === -1) {
      return chatError(422, 'VALIDATION_ERROR', 'Сообщение не найдено')
    }

    const previous = mockReadCursors.get(chatId)

    const previousIndex = messages.findIndex(
      (message) => message.messageId === previous?.lastReadMessageId,
    )

    // Позиция прочтения не откатывается назад.
    if (previous && previousIndex >= index) {
      return HttpResponse.json(previous)
    }

    const cursor: ReadCursor = {
      lastReadMessageId: messages[index].messageId,

      updatedAt: new Date().toISOString(),
    }

    mockReadCursors.set(chatId, cursor)

    chat.unreadCount = messages
      .slice(index + 1)
      .filter((message) => message.senderUserId !== mockProfiles.student.userId).length

    return HttpResponse.json(cursor)
  }),

  http.post(`${baseUrl}/chats`, async ({ request }) => {
    await delay(mockConfig.delay)

    if (mockConfig.failCreate) {
      return unavailable()
    }

    const role = request.headers.get('X-Demo-Role')

    if (role !== 'student') {
      return chatError(403, 'FORBIDDEN', 'Нет доступа к созданию чатов')
    }

    const body = (await request.json().catch(() => null)) as {
      matchId?: string
    } | null

    if (typeof body?.matchId !== 'string' || !body.matchId) {
      return chatError(400, 'BAD_REQUEST', 'Не указан идентификатор мэтча')
    }

    const match = mockMatches.get(body.matchId)

    if (!match) {
      return chatError(404, 'NOT_FOUND', 'Мэтч не найден')
    }

    if (match.status !== 'CONFIRMED') {
      return chatError(409, 'CONFLICT', 'Мэтч не подтверждён')
    }

    // Проверяем существующий диалог.
    const existing = Array.from(mockChats.values()).find((chat) => chat.matchId === match.matchId)

    if (existing) {
      match.chatId = existing.chatId
      match.chatStatus = 'READY'

      return HttpResponse.json(existing)
    }

    const chat: Chat = {
      chatId: crypto.randomUUID(),

      matchId: match.matchId,

      participant: match.participant,

      createdAt: new Date().toISOString(),

      lastMessage: null,

      unreadCount: 0,

      readOnly: false,
    }

    mockChats.set(chat.chatId, chat)

    mockMessages.set(chat.chatId, [])

    match.chatId = chat.chatId
    match.chatStatus = 'READY'

    return HttpResponse.json(chat, {
      status: 201,
    })
  }),
]
