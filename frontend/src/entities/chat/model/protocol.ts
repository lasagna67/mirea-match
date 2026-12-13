import type { ChatMessage } from './types'

export const chatSocketPath = '/api/v1/ws/chat'

type ChatRef = { chatId: string }
type ReadRef = ChatRef & { lastReadMessageId: string }
type Typing = ChatRef & { userId: string }
type Read = ReadRef & { userId: string; updatedAt: string }
type Send = ChatRef & { client_message_id: string; text: string; replyToId?: string }
export type WireMessage = Omit<ChatMessage, 'clientMessageId'> & { client_message_id: string }

type Command<T extends string, P> = { type: T; request_id: string; payload: P }
type Frame<T extends string, P> = { type: T; payload: P }

export type ChatCommand =
  | Command<'message.send', Send>
  | Command<'message.read', ReadRef>
  | Command<'typing.start' | 'typing.stop', ChatRef>

export type ChatEvent =
  | Frame<'message.new', WireMessage>
  | Command<'message.ack', WireMessage>
  | Frame<'message.read', Read>
  | Frame<'typing.start' | 'typing.stop', Typing>
  | Frame<'chat.created' | 'chat.deleted', ChatRef>
  | (Frame<'error', { error: { code: string; message: string; requestId: string } }> & {
      request_id?: string
    })

function record(value: unknown): value is Record<string, unknown> {
  return typeof value === 'object' && value !== null && !Array.isArray(value)
}

function fields(value: Record<string, unknown>, ...allowed: string[]) {
  return Object.keys(value).every((key) => allowed.includes(key))
}

function uuid(value: unknown): value is string {
  return typeof value === 'string' && /^[\da-f]{8}(?:-[\da-f]{4}){3}-[\da-f]{12}$/i.test(value)
}

function timestamp(value: unknown): value is string {
  return (
    typeof value === 'string' &&
    /^\d{4}-\d\d-\d\dT\d\d:\d\d:\d\d(?:\.\d+)?(?:Z|[+-]\d\d:\d\d)$/.test(value) &&
    Number.isFinite(Date.parse(value))
  )
}

function text(value: unknown): value is string {
  return typeof value === 'string' && [...value].length > 0 && [...value].length <= 1000
}

function requestId(value: unknown): value is string {
  return typeof value === 'string' && value.length > 0
}

function parse(raw: unknown): unknown {
  if (typeof raw !== 'string') return
  try {
    return JSON.parse(raw)
  } catch {
    return
  }
}

export function decodeChatCommand(raw: unknown): ChatCommand | undefined {
  const frame = parse(raw)
  if (
    !record(frame) ||
    !fields(frame, 'type', 'request_id', 'payload') ||
    !requestId(frame.request_id)
  )
    return
  const { type, payload, request_id } = frame
  if (!record(payload) || !uuid(payload.chatId)) return
  const { chatId } = payload
  if (
    type === 'message.send' &&
    fields(payload, 'chatId', 'client_message_id', 'text', 'replyToId') &&
    uuid(payload.client_message_id) &&
    text(payload.text) &&
    /\S/.test(payload.text) &&
    (!('replyToId' in payload) || uuid(payload.replyToId))
  ) {
    return {
      type,
      request_id,
      payload: {
        chatId,
        client_message_id: payload.client_message_id,
        text: payload.text,
        ...(uuid(payload.replyToId) ? { replyToId: payload.replyToId } : {}),
      },
    }
  }
  if (
    type === 'message.read' &&
    fields(payload, 'chatId', 'lastReadMessageId') &&
    uuid(payload.lastReadMessageId)
  ) {
    return { type, request_id, payload: { chatId, lastReadMessageId: payload.lastReadMessageId } }
  }
  if ((type === 'typing.start' || type === 'typing.stop') && fields(payload, 'chatId')) {
    return { type, request_id, payload: { chatId } }
  }
}

function wireMessage(payload: Record<string, unknown>): WireMessage | undefined {
  const {
    chatId,
    messageId,
    senderUserId,
    client_message_id,
    text: messageText,
    sentAt,
    replyToId,
  } = payload
  if (
    !fields(
      payload,
      'chatId',
      'messageId',
      'senderUserId',
      'client_message_id',
      'text',
      'sentAt',
      'replyToId',
    ) ||
    !uuid(chatId) ||
    !uuid(messageId) ||
    !uuid(senderUserId) ||
    !uuid(client_message_id) ||
    !text(messageText) ||
    !timestamp(sentAt) ||
    (replyToId !== undefined && replyToId !== null && !uuid(replyToId))
  )
    return
  return {
    chatId,
    messageId,
    senderUserId,
    client_message_id,
    text: messageText,
    sentAt,
    replyToId,
  }
}

export function decodeChatEvent(raw: unknown): ChatEvent | undefined {
  const frame = parse(raw)
  if (!record(frame) || !fields(frame, 'type', 'payload', 'request_id') || !record(frame.payload))
    return
  const { type, payload, request_id } = frame
  if (type !== 'message.ack' && type !== 'error' && 'request_id' in frame) return
  if (type === 'error') {
    const { error } = payload
    if (
      !fields(payload, 'error') ||
      !record(error) ||
      !fields(error, 'code', 'message', 'requestId', 'fields') ||
      typeof error.code !== 'string' ||
      typeof error.message !== 'string' ||
      typeof error.requestId !== 'string' ||
      ('request_id' in frame && !requestId(request_id))
    )
      return
    if (
      'fields' in error &&
      (!Array.isArray(error.fields) ||
        !error.fields.every(
          (field: unknown) =>
            record(field) &&
            fields(field, 'field', 'code', 'message') &&
            typeof field.field === 'string' &&
            typeof field.code === 'string' &&
            (field.message === undefined || typeof field.message === 'string'),
        ))
    )
      return
    return {
      type,
      request_id: requestId(request_id) ? request_id : undefined,
      payload: { error: { code: error.code, message: error.message, requestId: error.requestId } },
    }
  }
  if (!uuid(payload.chatId)) return
  const { chatId } = payload
  if (type === 'message.new' || type === 'message.ack') {
    const message = wireMessage(payload)
    if (!message) return
    return type === 'message.new'
      ? { type, payload: message }
      : requestId(request_id)
        ? { type, request_id, payload: message }
        : undefined
  }
  if (
    (type === 'typing.start' || type === 'typing.stop') &&
    fields(payload, 'chatId', 'userId') &&
    uuid(payload.userId)
  ) {
    return { type, payload: { chatId, userId: payload.userId } }
  }
  if (
    type === 'message.read' &&
    fields(payload, 'chatId', 'userId', 'lastReadMessageId', 'updatedAt') &&
    uuid(payload.userId) &&
    uuid(payload.lastReadMessageId) &&
    timestamp(payload.updatedAt)
  ) {
    return {
      type,
      payload: {
        chatId,
        userId: payload.userId,
        lastReadMessageId: payload.lastReadMessageId,
        updatedAt: payload.updatedAt,
      },
    }
  }
  if ((type === 'chat.created' || type === 'chat.deleted') && fields(payload, 'chatId'))
    return { type, payload: { chatId } }
}

export function fromChatWire({ client_message_id, ...message }: WireMessage): ChatMessage {
  return { ...message, clientMessageId: client_message_id }
}
