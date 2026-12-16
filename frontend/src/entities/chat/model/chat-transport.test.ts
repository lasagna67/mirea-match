import { QueryClient } from '@tanstack/react-query'
import type { InfiniteData } from '@tanstack/react-query'
import { afterEach, expect, it, vi } from 'vitest'

import { chatApi } from '../api/chat.api'
import { chatKeys } from '../api/chat.queries'
import type { Chat, ChatPage, MessagePage } from './types'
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
  expect(cache.getQueryData<MessagePage>(chatKeys.messages(chatId))?.items).toEqual([])
  expect(transport.getSnapshot().deleted.has(chatId)).toBe(false)
})

it('updates cached previews and unread counts on ACK and new messages without refetching complete lists', async () => {
  const socket = start()
  const chat: Chat = {
    chatId,
    matchId: null,
    participant: { userId: peerId, displayName: 'Собеседник' },
    createdAt: message.sentAt,
    lastMessage: null,
    unreadCount: 0,
    peerLastReadMessageId: null,
  }
  const other = { ...chat, chatId: peerId, createdAt: '2027-01-01T10:01:00Z' }
  const list = chatKeys.list('student')
  const pages = [...list, 'pages']
  const history = chatKeys.messages(chatId)
  const detail = chatKeys.detail(chatId)
  const initialPage = { items: [other, chat], nextCursor: null }
  cache.setQueryData(detail, chat)
  cache.setQueryData(list, initialPage)
  cache.setQueryData(pages, { pages: [initialPage], pageParams: [undefined] })
  cache.setQueryData<MessagePage>(history, { items: [], nextCursor: 'older', syncCursor: 'sync' })
  const invalidate = vi.spyOn(cache, 'invalidateQueries')
  const delivered = transport.send(chatId, { clientMessageId, text: message.text })
  const command = decodeChatCommand(socket.send.mock.calls[0][0])
  if (command?.type !== 'message.send') throw new Error('Invalid outgoing frame')
  socket.receive({ type: 'message.ack', request_id: command.request_id, payload: message })
  const sent = await delivered
  expect(cache.getQueryData<Chat>(detail)).toMatchObject({
    lastMessage: { messageId: sent.messageId },
    unreadCount: 0,
  })

  const received = {
    ...message,
    messageId: peerId,
    senderUserId: peerId,
    sentAt: '2027-01-01T10:02:00Z',
  }
  socket.receive({ type: 'message.new', payload: received })
  const updatedHistory = cache.getQueryData<MessagePage>(history)
  socket.receive({ type: 'message.new', payload: received })
  expect(cache.getQueryData(history)).toBe(updatedHistory)
  expect(updatedHistory?.items[0]).toBe(sent)
  expect(updatedHistory?.nextCursor).toBe('older')
  expect(cache.getQueryData<Chat>(detail)?.unreadCount).toBe(1)
  expect(cache.getQueryData<ChatPage>(list)?.items).toEqual([
    expect.objectContaining({
      chatId,
      unreadCount: 1,
      lastMessage: expect.objectContaining({ messageId: peerId }),
    }),
    other,
  ])
  expect(cache.getQueryData<InfiniteData<ChatPage>>(pages)?.pages[0].items).toEqual(
    cache.getQueryData<ChatPage>(list)?.items,
  )
  expect(invalidate).not.toHaveBeenCalled()
  transport.read(chatId, received.messageId)
  expect(cache.getQueryData<Chat>(detail)?.unreadCount).toBe(0)
  expect(cache.getQueryData<ChatPage>(list)?.items[0].unreadCount).toBe(0)
  expect(invalidate).not.toHaveBeenCalled()

  const partial = chatKeys.list('student', 'Собеседник')
  cache.setQueryData(partial, { items: [chat], nextCursor: 'opaque' })
  socket.receive({
    type: 'message.new',
    payload: {
      ...received,
      messageId: crypto.randomUUID(),
      client_message_id: crypto.randomUUID(),
      sentAt: '2027-01-01T10:03:00Z',
    },
  })
  expect(invalidate).toHaveBeenCalledExactlyOnceWith({ queryKey: partial, exact: true })
  expect(cache.getQueryData<ChatPage>(partial)?.nextCursor).toBe('opaque')
})
