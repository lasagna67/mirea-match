import { ws } from 'msw'

import { chatSocketPath, decodeChatCommand } from '@/entities/chat/model/protocol'
import type { ChatCommand, ChatEvent, WireMessage } from '@/entities/chat/model/protocol'

import { listenMockChat, publishMockChat } from '../data/chat-events'
import { mockChatAccess } from '../data/chats'
import { mockProfiles } from '../data/profiles'
import { getReadCursor, readMessages, saveMessage, saveReadCursor } from './chats'

const socket = ws.link(chatSocketPath)

function serialize<T>(chatId: string, action: () => T): Promise<T> | T {
  return typeof navigator.locks?.request === 'function'
    ? navigator.locks.request(`mirea-mock-chat:${chatId}`, action)
    : action()
}

export const chatSocketHandler = socket.addEventListener('connection', ({ client }) => {
  const requestedRole = new URL(client.url).searchParams.get('mockRole')
  if (requestedRole !== 'student' && requestedRole !== 'teacher' && requestedRole !== 'admin') {
    // MSW registers its close cleanup asynchronously; let it finish before rejecting.
    setTimeout(() => client.close(1008, 'Demo session required'), 0)
    return
  }
  const role = requestedRole
  let closed = false
  function send(event: ChatEvent) {
    if (!closed) client.send(JSON.stringify(event))
  }
  function error(code: string, message: string, requestId?: string) {
    send({
      type: 'error',
      request_id: requestId,
      payload: { error: { code, message, requestId: crypto.randomUUID() } },
    })
  }

  const typing = new Set<string>()
  const dispose = listenMockChat(({ event, users, exclude }) => {
    if (event.type === 'error' || exclude === client.id || !users.length) return
    const access = mockChatAccess(event.payload.chatId, role)
    // The relationship has already been removed when a deletion is broadcast.
    if (event.type === 'chat.deleted') {
      if (users.includes(mockProfiles[role].userId)) send(event)
    } else if (access && users.includes(access.userId)) send(event)
  })

  function process(command: ChatCommand) {
    if (closed) return
    const { chatId } = command.payload
    const access = mockChatAccess(chatId, role)
    if (!access) return error('NOT_FOUND', 'Диалог недоступен', command.request_id)
    const { userId, peer, chat } = access
    const { type, payload, request_id } = command
    if (type === 'typing.start' || type === 'typing.stop') {
      if (chat.readOnly) return
      if (type === 'typing.start') typing.add(chatId)
      else typing.delete(chatId)
      publishMockChat({ event: { type, payload: { chatId, userId } }, users: [peer] })
      return
    }
    const messages = readMessages(chatId)
    if (type === 'message.read') {
      const index = messages.findIndex((message) => message.messageId === payload.lastReadMessageId)
      if (index < 0) return error('NOT_FOUND', 'Сообщение не найдено', request_id)
      const previous = getReadCursor(chatId, userId)
      const oldIndex = messages.findIndex(
        (message) => message.messageId === previous?.lastReadMessageId,
      )
      if (index > oldIndex) {
        const updatedAt = new Date().toISOString()
        saveReadCursor(chatId, userId, { lastReadMessageId: payload.lastReadMessageId, updatedAt })
        publishMockChat({
          event: {
            type,
            payload: { chatId, userId, lastReadMessageId: payload.lastReadMessageId, updatedAt },
          },
          users: [userId, peer],
          exclude: client.id,
        })
      }
      return
    }
    if (type !== 'message.send') return
    if (chat.readOnly) return error('FORBIDDEN', 'Отправка недоступна', request_id)
    const existing = messages.find(
      (message) =>
        message.clientMessageId === payload.client_message_id && message.senderUserId === userId,
    )
    if (
      existing &&
      (existing.text !== payload.text || (existing.replyToId ?? undefined) !== payload.replyToId)
    ) {
      return error(
        'CONFLICT',
        'Этот идентификатор уже использован для другого сообщения',
        request_id,
      )
    }
    if (
      !existing &&
      payload.replyToId &&
      !messages.some((message) => message.messageId === payload.replyToId)
    ) {
      return error('NOT_FOUND', 'Сообщение для ответа не найдено', request_id)
    }
    const wire: WireMessage = {
      chatId,
      client_message_id: payload.client_message_id,
      senderUserId: userId,
      text: payload.text,
      messageId: existing?.messageId ?? crypto.randomUUID(),
      sentAt: existing?.sentAt ?? new Date().toISOString(),
      replyToId: payload.replyToId ?? null,
    }
    if (!existing) {
      const event = { type: 'message.new', payload: wire } satisfies ChatEvent
      saveMessage({ ...wire, clientMessageId: wire.client_message_id }, JSON.stringify(event))
      publishMockChat({ event, users: [userId, peer], exclude: client.id })
    }
    send({ type: 'message.ack', request_id, payload: wire })
  }

  client.addEventListener('message', ({ data }) => {
    const command = decodeChatCommand(data)
    if (!command) return error('BAD_REQUEST', 'Некорректная команда')
    void Promise.resolve(serialize(command.payload.chatId, () => process(command))).catch(() =>
      error('UNAVAILABLE', 'Операцию не удалось сохранить', command.request_id),
    )
  })
  client.addEventListener('close', () => {
    closed = true
    dispose()
    for (const chatId of typing) {
      const access = mockChatAccess(chatId, role)
      if (access)
        publishMockChat({
          event: { type: 'typing.stop', payload: { chatId, userId: access.userId } },
          users: [access.peer],
        })
    }
  })
})
