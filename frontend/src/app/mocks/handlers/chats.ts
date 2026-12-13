import { http, HttpResponse } from 'msw'

import { mergeMessages } from '@/entities/chat/api/chat.queries'
import { decodeChatEvent, fromChatWire } from '@/entities/chat/model/protocol'
import type { Chat, ChatMessage, MessagePage, ReadCursor } from '@/entities/chat'

import {
  browserStorage,
  listMockChats,
  mockChatAccess,
  mockMessages,
  mockChatOwners,
  mockReadCursors,
  readMockStorage,
} from '../data/chats'
import { mockProfiles } from '../data/profiles'
import { notifyMockUser } from '../data/notifications'
import { mockPage } from '../data/page'
import { mockDemoRole, mockProfileError } from './catalog'

const endpoint = '/api/v1/chats'
const messageKey = (chatId: string) => `mirea-mock-chat:messages:${chatId}`
const readKey = (chatId: string, userId: string) => `mirea-mock-chat:read:${chatId}/${userId}`
const denied = () => mockProfileError(401, 'UNAUTHENTICATED', 'Необходимо войти в аккаунт')
const missing = () => mockProfileError(404, 'NOT_FOUND', 'Диалог не найден')
const invalid = () => mockProfileError(400, 'BAD_REQUEST', 'Некорректный курсор истории')

export function readMessages(chatId: string) {
  const seed = mockMessages.get(chatId) ?? []
  const stored = readMockStorage(messageKey(chatId))
  return Array.isArray(stored)
    ? mergeMessages(
        seed,
        stored.flatMap((raw: unknown) => {
          const event = decodeChatEvent(raw)
          return event?.type === 'message.new' && event.payload.chatId === chatId
            ? [fromChatWire(event.payload)]
            : []
        }),
      )
    : seed
}

export function saveMessage(message: ChatMessage, wire: string) {
  const key = messageKey(message.chatId)
  if (browserStorage()) {
    const stored = readMockStorage(key)
    localStorage.setItem(key, JSON.stringify([...(Array.isArray(stored) ? stored : []), wire]))
  } else mockMessages.set(message.chatId, mergeMessages(readMessages(message.chatId), [message]))
  const chat = listMockChats().find((item) => item.chatId === message.chatId)
  const owner = mockChatOwners.get(message.chatId)
  if (chat && owner) {
    for (const userId of [mockProfiles[owner].userId, chat.participant.userId]) {
      if (userId !== message.senderUserId)
        notifyMockUser(userId, `message:${message.messageId}`, {
          categoryCode: 'new_message',
          title: 'Новое сообщение',
          content: message.text,
          payload: {
            chatId: message.chatId,
            messageId: message.messageId,
            userId: message.senderUserId,
          },
        })
    }
  }
}

export function getReadCursor(chatId: string, userId: string): ReadCursor | undefined {
  const stored = readMockStorage(readKey(chatId, userId))
  if (
    stored &&
    typeof stored === 'object' &&
    'lastReadMessageId' in stored &&
    'updatedAt' in stored &&
    typeof stored.lastReadMessageId === 'string' &&
    typeof stored.updatedAt === 'string'
  ) {
    return { lastReadMessageId: stored.lastReadMessageId, updatedAt: stored.updatedAt }
  }
  return mockReadCursors.get(`${chatId}/${userId}`)
}

export function saveReadCursor(chatId: string, userId: string, cursor: ReadCursor) {
  if (browserStorage()) localStorage.setItem(readKey(chatId, userId), JSON.stringify(cursor))
  else mockReadCursors.set(`${chatId}/${userId}`, cursor)
}

function summary(chat: Chat, userId: string, peer: string) {
  const messages = readMessages(chat.chatId)
  const last = messages.at(-1)
  const read = getReadCursor(chat.chatId, userId)
  const readIndex = messages.findIndex(({ messageId }) => messageId === read?.lastReadMessageId)
  return {
    ...chat,
    unreadCount: messages.slice(readIndex + 1).filter((message) => message.senderUserId !== userId)
      .length,
    peerLastReadMessageId: getReadCursor(chat.chatId, peer)?.lastReadMessageId ?? null,
    lastMessage: last
      ? {
          messageId: last.messageId,
          senderUserId: last.senderUserId,
          sentAt: last.sentAt,
          text: last.text,
        }
      : null,
  } satisfies Chat
}

export const chatHandlers = [
  http.get(endpoint, ({ request }) => {
    const role = mockDemoRole(request)
    if (!role) return denied()
    const url = new URL(request.url)
    const q = url.searchParams.get('q')?.toLowerCase() ?? ''
    const items = listMockChats()
      .flatMap(({ chatId }) => {
        const access = mockChatAccess(chatId, role)
        return access && access.chat.participant.displayName.toLowerCase().includes(q)
          ? [summary(access.chat, access.userId, access.peer)]
          : []
      })
      .sort(
        (a, b) =>
          Date.parse(b.lastMessage?.sentAt ?? b.createdAt) -
            Date.parse(a.lastMessage?.sentAt ?? a.createdAt) || a.chatId.localeCompare(b.chatId),
      )
    return mockPage(items, url, role, ({ chatId }) => chatId)
  }),
  http.get(`${endpoint}/:chatId`, ({ request, params }) => {
    const role = mockDemoRole(request)
    if (!role) return denied()
    const access = mockChatAccess(String(params.chatId), role)
    return access ? HttpResponse.json(summary(access.chat, access.userId, access.peer)) : missing()
  }),
  http.get(`${endpoint}/:chatId/messages`, ({ request, params }) => {
    const role = mockDemoRole(request)
    if (!role) return denied()
    const chatId = String(params.chatId)
    if (!mockChatAccess(chatId, role)) return missing()
    const query = new URL(request.url).searchParams
    const before = query.get('before')
    const after = query.get('after')
    const limit = Number(query.get('limit') ?? 20)
    if ((before !== null && after !== null) || !Number.isInteger(limit) || limit < 1 || limit > 100)
      return invalid()
    const cursor = (id: string) => btoa(`${chatId}/${id}`)
    const messages = readMessages(chatId)
    const boundary = before ?? after
    const index =
      boundary === null
        ? messages.length
        : messages.findIndex(({ messageId }) => cursor(messageId) === boundary)
    const initial = after === cursor('start')
    if (index < 0 && !initial) return invalid()
    const start = after !== null ? index + 1 : Math.max(0, index - limit)
    const end = after !== null ? Math.min(messages.length, start + limit) : index
    const items = messages.slice(start, end)
    const next = after !== null ? end < messages.length && items.at(-1) : start > 0 && items[0]
    const latest = after !== null ? (items.at(-1) ?? messages[index]) : messages.at(-1)
    return HttpResponse.json({
      items,
      nextCursor: next ? cursor(next.messageId) : null,
      syncCursor: cursor(latest?.messageId ?? 'start'),
    } satisfies MessagePage)
  }),
]
