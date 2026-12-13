/// <reference types="node" />

import { readFileSync } from 'node:fs'
import { createRequire } from 'node:module'
import { URL as FileURL } from 'node:url'

import Ajv from 'ajv'
import { afterEach, expect, it, vi } from 'vitest'

import { decodeChatCommand, decodeChatEvent } from '@/entities/chat/model/protocol'
import type { ChatCommand } from '@/entities/chat/model/protocol'

import { createMockChat, detachMockMatchChat } from '../data/chats'
import { mockProfiles } from '../data/profiles'

const require = createRequire(import.meta.url)
const document: unknown = require('js-yaml').load(
  readFileSync(
    new FileURL('../../../../../backend/api/chat.asyncapi.yaml', import.meta.url),
    'utf8',
  ),
)
function record(value: unknown): value is Record<string, unknown> {
  return typeof value === 'object' && value !== null && !Array.isArray(value)
}

function validate(name: string, value: unknown) {
  if (!record(document) || !record(document.components) || !record(document.components.messages)) {
    throw new Error('Invalid AsyncAPI fixture')
  }
  const message = document.components.messages[name]
  if (!record(message) || !record(message.payload))
    throw new Error(`Missing AsyncAPI message ${name}`)
  const ajv = new Ajv()
  const checkFrame = ajv.compile({ ...message.payload, components: document.components })
  expect(checkFrame(value), ajv.errorsText(checkFrame.errors)).toBe(true)
}

type SessionRole = 'student' | 'teacher' | 'admin'
const sockets = new Set<WebSocket>()
afterEach(() => {
  for (const socket of sockets) socket.close()
  sockets.clear()
})

async function connect(role: SessionRole) {
  const socket = new WebSocket(`ws://localhost/api/v1/ws/chat?mockRole=${role}`)
  sockets.add(socket)
  const received: string[] = []
  socket.addEventListener('message', ({ data }) => {
    if (typeof data === 'string') received.push(data)
  })
  await new Promise<void>((resolve, reject) => {
    socket.addEventListener('open', () => resolve(), { once: true })
    socket.addEventListener('error', () => reject(new Error('Mock socket unavailable')), {
      once: true,
    })
  })
  return {
    send(command: ChatCommand, name: string) {
      validate(name, command)
      socket.send(JSON.stringify(command))
    },
    raw(value: string) {
      socket.send(value)
    },
    received,
    async next(name: string) {
      await vi.waitFor(() => expect(received.length).toBeGreaterThan(0))
      const raw = received.shift()
      if (!raw) throw new Error('No frame')
      const json: unknown = JSON.parse(raw)
      validate(name, json)
      const event = decodeChatEvent(raw)
      if (!event) throw new Error('Client could not decode a valid message')
      return event
    },
  }
}

it('emits contract frames for both participants and rejects an unrelated or malformed command', async () => {
  const [teacher, student, admin] = await Promise.all([
    connect('teacher'),
    connect('student'),
    connect('admin'),
  ])
  const { chat } = createMockChat(
    'teacher',
    { userId: mockProfiles.student.userId, displayName: 'Алексей Смирнов' },
    { matchId: crypto.randomUUID() },
  )
  const { chatId } = chat
  expect(await teacher.next('chatCreated')).toMatchObject({
    type: 'chat.created',
    payload: { chatId },
  })
  expect(await student.next('chatCreated')).toMatchObject({
    type: 'chat.created',
    payload: { chatId },
  })
  teacher.send(
    { type: 'typing.start', request_id: 'typing-start', payload: { chatId } },
    'typingStartCommand',
  )
  expect(await student.next('typingStartNotification')).toMatchObject({
    type: 'typing.start',
    payload: { userId: mockProfiles.teacher.userId },
  })
  teacher.send(
    { type: 'typing.stop', request_id: 'typing-stop', payload: { chatId } },
    'typingStopCommand',
  )
  expect(await student.next('typingStopNotification')).toMatchObject({ type: 'typing.stop' })

  const payload = { chatId, client_message_id: crypto.randomUUID(), text: 'Тестовое сообщение' }
  teacher.send({ type: 'message.send', request_id: 'first', payload }, 'messageSend')
  const ack = await teacher.next('messageAck')
  if (ack.type !== 'message.ack') throw new Error('ACK expected')
  expect(ack.request_id).toBe('first')
  expect(await student.next('messageNew')).toMatchObject({
    type: 'message.new',
    payload: ack.payload,
  })
  teacher.send({ type: 'message.send', request_id: 'retry', payload }, 'messageSend')
  expect(await teacher.next('messageAck')).toMatchObject({
    request_id: 'retry',
    payload: ack.payload,
  })
  expect(student.received).toEqual([])

  student.send(
    {
      type: 'message.read',
      request_id: 'read',
      payload: { chatId, lastReadMessageId: ack.payload.messageId },
    },
    'readCommand',
  )
  expect(await teacher.next('readNotification')).toMatchObject({
    type: 'message.read',
    payload: { lastReadMessageId: ack.payload.messageId, userId: mockProfiles.student.userId },
  })

  student.send(
    {
      type: 'message.send',
      request_id: 'reply',
      payload: {
        chatId,
        client_message_id: crypto.randomUUID(),
        text: 'Ответ',
        replyToId: ack.payload.messageId,
      },
    },
    'messageSend',
  )
  expect(await student.next('messageAck')).toMatchObject({
    payload: { replyToId: ack.payload.messageId },
  })
  expect(await teacher.next('messageNew')).toMatchObject({
    payload: { replyToId: ack.payload.messageId },
  })
  expect(admin.received).toEqual([])
  admin.send({ type: 'message.send', request_id: 'unauthorized', payload }, 'messageSend')
  expect(await admin.next('error')).toMatchObject({
    request_id: 'unauthorized',
    payload: { error: { code: 'NOT_FOUND' } },
  })
  const malformed = JSON.stringify({
    type: 'message.send',
    payload: { ...payload, clientMessageId: crypto.randomUUID() },
  })
  expect(decodeChatCommand(malformed)).toBeUndefined()
  teacher.raw(malformed)
  expect(await teacher.next('error')).toMatchObject({ payload: { error: { code: 'BAD_REQUEST' } } })
  detachMockMatchChat(chatId)
  expect(await teacher.next('chatDeleted')).toMatchObject({
    type: 'chat.deleted',
    payload: { chatId },
  })
  expect(await student.next('chatDeleted')).toMatchObject({
    type: 'chat.deleted',
    payload: { chatId },
  })
  expect(admin.received).toEqual([])
})

it('uses opaque REST cursors in both directions and isolates history by participant', async () => {
  const { chatApi } = await import('@/entities/chat')
  const { apiClient } = await import('@/shared/api')
  const { mockMessages } = await import('../data/chats')
  const { chat } = createMockChat(
    'teacher',
    { userId: mockProfiles.student.userId, displayName: 'Алексей Смирнов' },
    { eventId: crypto.randomUUID() },
  )
  const { chatId } = chat
  const stamp = Date.parse('2027-01-01T10:00:00Z')
  const seed = Array.from({ length: 5 }, (_, index) => ({
    messageId: crypto.randomUUID(),
    senderUserId: mockProfiles.teacher.userId,
    chatId,
    text: `Сообщение ${index + 1}`,
    sentAt: new Date(stamp + index * 1000).toISOString(),
  }))
  mockMessages.set(chatId, seed.slice(0, 3))
  const initial = await chatApi.getMessages('student', chatId, undefined, { limit: 2 })
  expect(initial.items).toEqual(seed.slice(1, 3))
  expect(initial.nextCursor).toBeTruthy()
  if (!initial.nextCursor) throw new Error('Older page expected')
  const older = await chatApi.getMessages('student', chatId, undefined, {
    before: initial.nextCursor,
    limit: 2,
  })
  expect(older.items).toEqual(seed.slice(0, 1))
  expect(older.nextCursor).toBeNull()

  mockMessages.set(chatId, seed)
  const after = await chatApi.getMessages('student', chatId, undefined, {
    after: initial.syncCursor,
    limit: 1,
  })
  expect(after.items).toEqual(seed.slice(3, 4))
  expect(after.nextCursor).toBeTruthy()
  const tail = await chatApi.getMessages('student', chatId, undefined, { after: after.syncCursor })
  expect(tail.items).toEqual(seed.slice(4))
  expect(tail.nextCursor).toBeNull()
  await expect(chatApi.getMessages('admin', chatId)).rejects.toMatchObject({ status: 404 })
  await expect(
    apiClient.get(`/chats/${chatId}/messages`, {
      headers: { 'X-Demo-Role': 'student' },
      params: { before: initial.nextCursor, after: initial.syncCursor },
    }),
  ).rejects.toMatchObject({ status: 400 })
})
