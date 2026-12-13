import { QueryClient } from '@tanstack/react-query'
import { afterEach, expect, it, vi } from 'vitest'

import { chatApi } from '../api/chat.api'
import { chatKeys } from '../api/chat.queries'
import type { Chat, MessagePage } from './types'
import { ChatTransport } from './chat-transport'
import { decodeChatCommand } from './protocol'
import type { ChatEvent, WireMessage } from './protocol'

const chatId = '110d9d59-b262-4aaa-8256-012f477cf109'
const userId = 'd48b72dd-f191-4d2a-abb8-13213955e996'
const peerId = '267c3894-75c8-5bb3-bda8-3b6f4d519f1b'
const clientMessageId = '4c723c06-b91e-4d08-9fec-d8ed5369bc01'
const message: WireMessage = {
  chatId,
  senderUserId: userId,
  client_message_id: clientMessageId,
  messageId: '168fd4b1-b2a7-56fb-9603-2a924e4831d0',
  sentAt: '2027-01-01T10:00:00Z',
  text: 'Проверка',
}

class FakeSocket extends EventTarget {
  static OPEN = 1
  static instances: FakeSocket[] = []
  readyState = 0
  send = vi.fn<(raw: string) => void>()

  constructor() {
    super()
    FakeSocket.instances.push(this)
  }

  open() {
    this.readyState = 1
    this.dispatchEvent(new Event('open'))
  }

  close() {
    this.readyState = 3
    this.dispatchEvent(new Event('close'))
  }

  receive(event: ChatEvent) {
    this.dispatchEvent(new MessageEvent('message', { data: JSON.stringify(event) }))
  }
}

const cache = new QueryClient()
const transport = new ChatTransport(cache)
function start() {
  FakeSocket.instances = []
  vi.stubGlobal('WebSocket', FakeSocket)
  vi.useFakeTimers()
  transport.start({ userId, role: 'student', mockRole: 'student' })
  const socket = FakeSocket.instances[0]
  socket.open()
  return socket
}

afterEach(() => {
  transport.stop()
  cache.clear()
  vi.unstubAllGlobals()
  vi.useRealTimers()
})

it('retries the same command after ACK loss and merges duplicate/out-of-order frames', async () => {
  const socket = start()
  cache.setQueryData<MessagePage>(chatKeys.messages(chatId), {
    items: [],
    nextCursor: null,
    syncCursor: 'initial',
  })
  const delivered = transport.send(chatId, { clientMessageId, text: message.text })
  const raw = socket.send.mock.calls[0][0]
  const command = decodeChatCommand(raw)
  if (command?.type !== 'message.send') throw new Error('Invalid outgoing frame')
  await vi.advanceTimersByTimeAsync(1500)
  expect(socket.send.mock.calls).toEqual([[raw], [raw]])
  const later = {
    ...message,
    senderUserId: peerId,
    sentAt: '2027-01-01T10:02:00Z',
    messageId: peerId,
  }
  socket.receive({ type: 'message.new', payload: later })
  socket.receive({ type: 'message.ack', request_id: command.request_id, payload: message })
  socket.receive({ type: 'message.new', payload: later })
  await expect(delivered).resolves.toMatchObject({ clientMessageId })
  expect(
    cache
      .getQueryData<MessagePage>(chatKeys.messages(chatId))
      ?.items.map(({ messageId }) => messageId),
  ).toEqual([message.messageId, later.messageId])
})

it('recovers all forward pages from syncCursor and resends an unacknowledged message after reconnect', async () => {
  const socket = start()
  cache.setQueryData<MessagePage>(chatKeys.messages(chatId), {
    items: [],
    nextCursor: 'older',
    syncCursor: 'known',
  })
  const detail: Chat = {
    chatId,
    matchId: null,
    participant: { userId: peerId, displayName: 'Собеседник' },
    createdAt: message.sentAt,
    lastMessage: null,
    unreadCount: 0,
    peerLastReadMessageId: null,
  }
  vi.spyOn(chatApi, 'getById').mockResolvedValue(detail)
  const history = vi
    .spyOn(chatApi, 'getMessages')
    .mockResolvedValueOnce({ items: [], nextCursor: 'forward', syncCursor: 'forward' })
    .mockResolvedValueOnce({ items: [], nextCursor: null, syncCursor: 'done' })
  const delivered = transport.send(chatId, { clientMessageId, text: message.text })
  const raw = socket.send.mock.calls[0][0]
  const command = decodeChatCommand(raw)
  if (!command) throw new Error('Invalid command')
  socket.close()
  await vi.advanceTimersByTimeAsync(400)
  const reconnected = FakeSocket.instances[1]
  reconnected.open()
  expect(reconnected.send).toHaveBeenCalledWith(raw)
  await vi.advanceTimersByTimeAsync(0)
  expect(history.mock.calls.map((call) => call[3])).toEqual([
    { after: 'known' },
    { after: 'forward' },
  ])
  expect(cache.getQueryData<MessagePage>(chatKeys.messages(chatId))).toMatchObject({
    nextCursor: 'older',
    syncCursor: 'done',
  })
  reconnected.receive({ type: 'message.ack', request_id: command.request_id, payload: message })
  await expect(delivered).resolves.toMatchObject({ clientMessageId })
})

it('closes on account changes, rejects old sends, and ignores queued frames from the old socket', async () => {
  const socket = start()
  const delivered = expect(
    transport.send(chatId, { clientMessageId, text: message.text }),
  ).rejects.toThrow('Сессия завершена')
  transport.start({ userId: peerId, role: 'teacher', mockRole: 'teacher' })
  await delivered
  expect(socket.readyState).toBe(3)
  cache.setQueryData<MessagePage>(chatKeys.messages(chatId), {
    items: [],
    nextCursor: null,
    syncCursor: 'initial',
  })
  socket.receive({ type: 'message.new', payload: message })
  socket.receive({ type: 'chat.deleted', payload: { chatId } })
  expect(cache.getQueryData<MessagePage>(chatKeys.messages(chatId))?.items).toEqual([])
  expect(transport.getSnapshot().deleted.has(chatId)).toBe(false)
})
