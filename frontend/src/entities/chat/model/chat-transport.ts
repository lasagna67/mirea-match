import type { InfiniteData, QueryClient } from '@tanstack/react-query'

import { chatApi } from '../api/chat.api'
import { chatKeys, mergeMessages } from '../api/chat.queries'
import { chatSocketPath, decodeChatEvent, fromChatWire } from './protocol'
import type { ChatCommand } from './protocol'
import type { Chat, ChatMessage, ChatPage, MessagePage, SendMessageRequest } from './types'

export type ChatIdentity = { userId: string; role: string; mockRole?: string }

type Pending = {
  command: Extract<ChatCommand, { type: 'message.send' }>
  resolve: (message: ChatMessage) => void
  reject: (error: Error) => void
  timer?: ReturnType<typeof setTimeout>
  deadline?: ReturnType<typeof setTimeout>
  tries: number
}

type Snapshot = {
  connected: boolean
  typing: ReadonlySet<string>
  deleted: ReadonlySet<string>
}

const emptySnapshot: Snapshot = { connected: false, typing: new Set(), deleted: new Set() }
const ackTimeout = 1500
const retryLimit = 3

export class ChatTransport {
  private socket?: WebSocket
  private boundary?: AbortController
  private identity?: ChatIdentity
  private attempts = 0
  private reconnect?: ReturnType<typeof setTimeout>
  private pending = new Map<string, Pending>()
  private subscribers = new Set<() => void>()
  private typingTimers = new Map<string, ReturnType<typeof setTimeout>>()
  private receipts = new Map<string, { id: string; updatedAt: number }>()
  private reads = new Map<string, string>()
  private snapshot = emptySnapshot

  private readonly cache: QueryClient

  constructor(cache: QueryClient) {
    this.cache = cache
  }

  subscribe = (listener: () => void) => {
    this.subscribers.add(listener)
    return () => this.subscribers.delete(listener)
  }

  getSnapshot = () => this.snapshot

  private update(patch: Partial<Snapshot>) {
    this.snapshot = { ...this.snapshot, ...patch }
    for (const listener of this.subscribers) listener()
  }

  start(identity: ChatIdentity) {
    this.stop()
    this.identity = identity
    this.boundary = new AbortController()
    this.connect()
  }

  stop() {
    if (this.identity) this.cache.removeQueries({ queryKey: chatKeys.all })
    this.boundary?.abort()
    this.boundary = undefined
    this.identity = undefined
    clearTimeout(this.reconnect)
    this.reconnect = undefined
    const socket = this.socket
    this.socket = undefined
    socket?.close()
    this.attempts = 0
    for (const pending of this.pending.values()) {
      this.clearSend(pending)
      pending.reject(new Error('Сессия завершена'))
    }
    this.pending.clear()
    this.reads.clear()
    this.receipts.clear()
    this.clearTyping()
    this.update(emptySnapshot)
  }

  private clearTyping() {
    for (const timer of this.typingTimers.values()) clearTimeout(timer)
    this.typingTimers.clear()
  }

  private connect() {
    const signal = this.boundary?.signal
    const identity = this.identity
    if (!signal || signal.aborted || !identity || this.socket) return
    const url = new URL(chatSocketPath, window.location.origin)
    url.protocol = url.protocol === 'https:' ? 'wss:' : 'ws:'
    if (identity.mockRole) url.searchParams.set('mockRole', identity.mockRole)
    let socket: WebSocket
    try {
      socket = new WebSocket(url)
    } catch {
      this.scheduleReconnect(signal)
      return
    }
    this.socket = socket
    const current = () => !signal.aborted && this.socket === socket
    socket.addEventListener('open', () => {
      if (!current()) return
      const recovering = this.attempts > 0
      this.attempts = 0
      this.update({ connected: true })
      if (recovering) {
        this.reads.clear()
        void this.recover(identity, signal)
      }
      for (const [id, pending] of this.pending) this.transmit(id, pending)
    })
    socket.addEventListener('message', (event) => {
      if (current()) this.receive(event.data, identity)
    })
    socket.addEventListener('close', (event) => {
      if (!current()) return
      this.socket = undefined
      this.clearTyping()
      this.update({ connected: false, typing: new Set() })
      for (const pending of this.pending.values()) clearTimeout(pending.timer)
      if (!identity.mockRole || event.code !== 1008) this.scheduleReconnect(signal)
    })
    // Browser errors are followed by close. The close listener owns reconnect scheduling.
  }

  private scheduleReconnect(signal: AbortSignal) {
    clearTimeout(this.reconnect)
    const delay = Math.min(8000, 400 * 2 ** this.attempts++)
    this.reconnect = setTimeout(() => {
      const identity = this.identity
      if (signal.aborted || !identity) return
      if (identity.mockRole) this.connect()
      else {
        // A protected REST read can renew expired access cookies before the next Upgrade.
        void chatApi
          .getList(identity.role, '', signal)
          .catch(() => undefined)
          .finally(() => {
            if (!signal.aborted) this.connect()
          })
      }
    }, delay)
  }

  private write(command: ChatCommand) {
    if (this.socket?.readyState !== WebSocket.OPEN) return false
    this.socket.send(JSON.stringify(command))
    return true
  }

  send(chatId: string, input: SendMessageRequest) {
    if (!this.identity || !this.snapshot.connected || this.snapshot.deleted.has(chatId)) {
      return Promise.reject(new Error('Соединение с чатом недоступно. Повторите отправку.'))
    }
    const { clientMessageId, ...payload } = input
    const id = crypto.randomUUID()
    return new Promise<ChatMessage>((resolve, reject) => {
      const pending: Pending = {
        command: {
          type: 'message.send',
          request_id: id,
          payload: { chatId, ...payload, client_message_id: clientMessageId },
        },
        resolve,
        reject,
        tries: 0,
      }
      pending.deadline = setTimeout(
        () => this.failSend(id, 'Истекло время подтверждения. Повторите отправку.'),
        30_000,
      )
      this.pending.set(id, pending)
      this.transmit(id, pending)
    })
  }

  private transmit(id: string, pending: Pending) {
    clearTimeout(pending.timer)
    if (pending.tries >= retryLimit) {
      this.failSend(id, 'Сервер не подтвердил доставку. Повторите отправку.')
      return
    }
    if (!this.write(pending.command)) return
    pending.tries++
    pending.timer = setTimeout(() => this.transmit(id, pending), ackTimeout)
  }

  private clearSend(pending: Pending) {
    clearTimeout(pending.timer)
    clearTimeout(pending.deadline)
  }

  private failSend(id: string, message: string) {
    const pending = this.pending.get(id)
    if (!pending) return
    this.pending.delete(id)
    this.clearSend(pending)
    pending.reject(new Error(message))
  }

  private updateChatLists(update: (page: ChatPage) => ChatPage | undefined, reorder = false) {
    for (const [key, data] of this.cache.getQueriesData<ChatPage | InfiniteData<ChatPage>>({
      queryKey: chatKeys.lists(),
    })) {
      if (!data) continue
      const pages = 'pages' in data ? data.pages : [data]
      const updated = pages.map(update)
      if (updated.every((page, index) => page === pages[index])) continue
      if (
        !updated.every((page): page is ChatPage => page !== undefined) ||
        (reorder && (pages.length > 1 || this.cache.getQueryState(key)?.fetchStatus === 'fetching'))
      ) {
        void this.cache.invalidateQueries({ queryKey: key, exact: true })
      } else {
        this.cache.setQueryData(key, 'pages' in data ? { ...data, pages: updated } : updated[0])
      }
    }
  }

  private clearUnread(chatId: string) {
    const clear = (chat: Chat) =>
      chat.chatId === chatId && chat.unreadCount ? { ...chat, unreadCount: 0 } : chat
    const key = chatKeys.detail(chatId)
    const chat = this.cache.getQueryData<Chat>(key)
    if (chat?.unreadCount) this.cache.setQueryData(key, clear(chat))
    this.updateChatLists((page) => {
      const items = page.items.map(clear)
      return items.every((chat, index) => chat === page.items[index]) ? page : { ...page, items }
    })
  }

  private updateMessageSummary(message: ChatMessage, incoming: boolean, known: boolean) {
    const { chatId, messageId, senderUserId, sentAt, text } = message
    const sent = Date.parse(sentAt)
    const lastMessage = { messageId, senderUserId, sentAt, text: [...text].slice(0, 250).join('') }
    const activity = (chat: Chat) => Date.parse(chat.lastMessage?.sentAt ?? chat.createdAt)

    function update(chat: Chat): Chat | undefined {
      if (chat.lastMessage?.messageId === messageId) return chat
      if (chat.lastMessage && sent <= activity(chat)) {
        // REST resolves ordering and unread counts when the frame alone is ambiguous.
        return known || (!incoming && sent < activity(chat)) ? chat : undefined
      }
      return { ...chat, lastMessage, unreadCount: (chat.unreadCount ?? 0) + Number(incoming) }
    }

    const key = chatKeys.detail(chatId)
    const chat = this.cache.getQueryData<Chat>(key)
    if (chat) {
      const next = update(chat)
      if (!next || this.cache.getQueryState(key)?.fetchStatus === 'fetching') {
        void this.cache.invalidateQueries({ queryKey: key, exact: true })
      } else if (next !== chat) {
        this.cache.setQueryData(key, next)
      }
    }

    this.updateChatLists((page) => {
      const previous = page.items.find((item) => item.chatId === chatId)
      // A frame cannot establish membership in a filtered list or update an opaque cursor.
      if (!previous) return known ? page : undefined
      const next = update(previous)
      if (next === previous) return page
      if (
        !next ||
        (page.nextCursor && page.items.at(-1) === previous) ||
        page.items.some((item) => item !== previous && activity(item) === sent)
      ) {
        return undefined
      }
      const items = page.items.map((item) => (item === previous ? next : item))
      items.sort((a, b) => activity(b) - activity(a))
      return { ...page, items }
    }, true)
  }

  read(chatId: string, lastReadMessageId: string) {
    if (this.reads.get(chatId) === lastReadMessageId) return
    if (
      this.write({
        type: 'message.read',
        request_id: crypto.randomUUID(),
        payload: { chatId, lastReadMessageId },
      })
    ) {
      this.reads.set(chatId, lastReadMessageId)
      this.clearUnread(chatId)
    }
  }

  typing(chatId: string, active: boolean) {
    this.write({
      type: active ? 'typing.start' : 'typing.stop',
      request_id: crypto.randomUUID(),
      payload: { chatId },
    })
  }

  private changeTyping(chatId: string, active: boolean) {
    clearTimeout(this.typingTimers.get(chatId))
    this.typingTimers.delete(chatId)
    const typing = new Set(this.snapshot.typing)
    if (active) {
      typing.add(chatId)
      this.typingTimers.set(
        chatId,
        setTimeout(() => this.changeTyping(chatId, false), 6000),
      )
    } else typing.delete(chatId)
    this.update({ typing })
  }

  private settle(message: ChatMessage, identity: ChatIdentity, requestId?: string) {
    if (message.senderUserId !== identity.userId || !message.clientMessageId) return
    for (const [id, pending] of this.pending) {
      if (
        (requestId && requestId !== id) ||
        pending.command.payload.chatId !== message.chatId ||
        pending.command.payload.client_message_id !== message.clientMessageId
      )
        continue
      this.clearSend(pending)
      this.pending.delete(id)
      pending.resolve(message)
    }
  }

  private receive(raw: unknown, identity: ChatIdentity) {
    const event = decodeChatEvent(raw)
    if (!event) return
    if (event.type === 'error') {
      const id = event.request_id
      if (id) this.failSend(id, event.payload.error.message)
      return
    }
    const { chatId } = event.payload
    if (event.type === 'chat.created') {
      const deleted = new Set(this.snapshot.deleted)
      deleted.delete(chatId)
      this.update({ deleted })
      void this.cache.invalidateQueries({ queryKey: chatKeys.lists() })
      return
    }
    if (this.snapshot.deleted.has(chatId)) return
    switch (event.type) {
      case 'message.new':
      case 'message.ack': {
        const message = fromChatWire(event.payload)
        const key = chatKeys.messages(chatId)
        const page = this.cache.getQueryData<MessagePage>(key)
        const known = page?.items.some((item) => item.messageId === message.messageId) ?? false
        if (page) {
          const items = mergeMessages(page.items, [message])
          if (
            items.length !== page.items.length ||
            items.some((item, index) => item !== page.items[index])
          ) {
            this.cache.setQueryData(key, { ...page, items })
          }
        }
        this.updateMessageSummary(message, message.senderUserId !== identity.userId, known)
        this.settle(message, identity, event.type === 'message.ack' ? event.request_id : undefined)
        break
      }
      case 'message.read': {
        const { userId, lastReadMessageId, updatedAt } = event.payload
        if (userId === identity.userId) {
          if (this.reads.get(chatId) === lastReadMessageId) return
          this.clearUnread(chatId)
          void this.cache.invalidateQueries({ queryKey: chatKeys.lists() })
        } else {
          const time = Date.parse(updatedAt)
          const previous = this.receipts.get(chatId)
          if (previous && time < previous.updatedAt) return
          const history = this.cache.getQueryData<MessagePage>(chatKeys.messages(chatId))
          const chat = this.cache.getQueryData<Chat>(chatKeys.detail(chatId))
          const known = previous?.id ?? chat?.peerLastReadMessageId
          const oldIndex = history?.items.findIndex((item) => item.messageId === known) ?? -1
          const nextIndex =
            history?.items.findIndex((item) => item.messageId === lastReadMessageId) ?? -1
          if (nextIndex >= 0 && nextIndex < oldIndex) return
          this.receipts.set(chatId, { id: lastReadMessageId, updatedAt: time })
          this.cache.setQueryData<Chat>(
            chatKeys.detail(chatId),
            (chat) => chat && { ...chat, peerLastReadMessageId: lastReadMessageId },
          )
        }
        break
      }
      case 'typing.start':
      case 'typing.stop':
        if (event.payload.userId !== identity.userId)
          this.changeTyping(chatId, event.type === 'typing.start')
        break
    }
  }

  private deleted(chatId: string) {
    this.update({ deleted: new Set([...this.snapshot.deleted, chatId]) })
    this.changeTyping(chatId, false)
    this.reads.delete(chatId)
    this.receipts.delete(chatId)
    for (const [id, pending] of this.pending) {
      if (pending.command.payload.chatId === chatId) {
        this.failSend(id, 'Диалог удалён')
      }
    }
    this.cache.removeQueries({ queryKey: chatKeys.detail(chatId) })
    this.cache.removeQueries({ queryKey: chatKeys.messages(chatId) })
    void this.cache.invalidateQueries({ queryKey: chatKeys.lists() })
  }

  private async recover(identity: ChatIdentity, signal: AbortSignal) {
    void this.cache.invalidateQueries({ queryKey: chatKeys.lists() })
    const histories = this.cache.getQueriesData<MessagePage>({ queryKey: chatKeys.histories() })
    await Promise.all(
      histories.map(async ([key, history]) => {
        const chatId = key.at(-1)
        if (typeof chatId !== 'string' || !history || this.snapshot.deleted.has(chatId)) return
        try {
          await chatApi.getById(identity.role, chatId, signal)
          let cursor = history.syncCursor
          let more = true
          const seen = new Set<string>()
          while (more) {
            if (cursor && seen.has(cursor)) break
            if (cursor) seen.add(cursor)
            const response = await chatApi.getMessages(
              identity.role,
              chatId,
              signal,
              cursor ? { after: cursor } : {},
            )
            signal.throwIfAborted()
            if (this.snapshot.deleted.has(chatId)) return
            this.cache.setQueryData<MessagePage>(
              chatKeys.messages(chatId),
              (current) =>
                current && {
                  ...current,
                  syncCursor: response.syncCursor,
                  items: mergeMessages(current.items, response.items),
                },
            )
            for (const item of response.items) this.settle(item, identity)
            more = Boolean(cursor && response.nextCursor)
            cursor = response.syncCursor
          }
          void this.cache.invalidateQueries({ queryKey: chatKeys.detail(chatId) })
        } catch (error) {
          if (signal.aborted || this.snapshot.deleted.has(chatId)) return
          if (
            typeof error === 'object' &&
            error &&
            'status' in error &&
            (error.status === 404 || error.status === 403)
          ) {
            this.deleted(chatId)
          } else void this.cache.invalidateQueries({ queryKey: chatKeys.messages(chatId) })
        }
      }),
    )
  }
}
