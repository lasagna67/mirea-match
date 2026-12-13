import type { Chat, ChatMessage, ReadCursor } from '@/entities/chat'

import type { Role } from '@/entities/session'

import type { Match } from '@/entities/match'

import { publishMockChat } from './chat-events'
import { mockProfiles } from './profiles'
import { mockMatches, mockSwipes } from './swipes'

const createdAt = new Date(Date.now() - 60 * 60 * 1000).toISOString()

const sentAt = new Date(Date.now() - 15 * 60 * 1000).toISOString()

const participant = {
  userId: '267c3894-75c8-5bb3-bda8-3b6f4d519f1b',
  displayName: 'Александр Иванов',
  avatarUrl: null,
}

const initialMatch: Match = {
  matchId: '3fbb0a72-0a4d-5d1a-8c8e-4bdad34cb4ef',

  participant,

  status: 'CONFIRMED',

  chatStatus: 'READY',

  chatId: '88266dd2-db4f-5e07-9d29-1ecfaf5500fa',

  matchedAt: createdAt,
}

const initialMessage: ChatMessage = {
  messageId: '168fd4b1-b2a7-56fb-9603-2a924e4831d0',

  chatId: '88266dd2-db4f-5e07-9d29-1ecfaf5500fa',

  senderUserId: participant.userId,

  clientMessageId: '4c723c06-b91e-4d08-9fec-d8ed5369bc01',

  text: 'Привет! Собираешься на хакатон?',

  sentAt,
}

const initialChat: Chat = {
  chatId: '88266dd2-db4f-5e07-9d29-1ecfaf5500fa',

  matchId: initialMatch.matchId,

  participant,

  createdAt,

  lastMessage: {
    messageId: initialMessage.messageId,

    senderUserId: initialMessage.senderUserId,

    text: initialMessage.text,

    sentAt: initialMessage.sentAt,
  },

  unreadCount: 1,
  peerLastReadMessageId: null,
}

export const mockChats = new Map<string, Chat>([[initialChat.chatId, initialChat]])

export const mockMessages = new Map<string, ChatMessage[]>([[initialChat.chatId, [initialMessage]]])

export const mockReadCursors = new Map<string, ReadCursor>()

mockMatches.set(initialMatch.matchId, initialMatch)

mockSwipes.set(participant.userId, { decision: 'LIKE', at: Date.parse(createdAt) })

export const mockChatOwners = new Map<string, Role>([[initialChat.chatId, 'student']])

export function createMockChat(
  owner: Role,
  participant: Chat['participant'],
  basis: { matchId: string } | { eventId: string },
) {
  const previous = listMockChats().find(
    (chat) =>
      mockChatOwners.get(chat.chatId) === owner && chat.participant.userId === participant.userId,
  )
  if (previous) {
    Object.assign(previous, basis)
    saveMockChat(previous, owner)
    return { chat: previous, created: false }
  }
  const chat: Chat = {
    chatId: crypto.randomUUID(),
    matchId: null,
    participant,
    createdAt: new Date().toISOString(),
    lastMessage: null,
    unreadCount: 0,
    peerLastReadMessageId: null,
    ...basis,
  }
  saveMockChat(chat, owner)
  mockMessages.set(chat.chatId, [])
  publishMockChat({
    event: { type: 'chat.created', payload: { chatId: chat.chatId } },
    users: [mockProfiles[owner].userId, participant.userId],
  })
  return { chat, created: true }
}

export function detachMockMatchChat(chatId: string) {
  const chat = findMockChat(chatId)
  const owner = mockChatOwners.get(chatId)
  if (chat?.eventId && owner) {
    chat.matchId = null
    saveMockChat(chat, owner)
    return
  }
  mockChats.delete(chatId)
  mockChatOwners.delete(chatId)
  mockMessages.delete(chatId)
  for (const key of mockReadCursors.keys())
    if (key.startsWith(`${chatId}/`)) mockReadCursors.delete(key)
  if (browserStorage()) {
    localStorage.setItem(chatKey(chatId), 'deleted')
    localStorage.removeItem(`mirea-mock-chat:messages:${chatId}`)
    if (chat && owner) {
      localStorage.removeItem(`mirea-mock-chat:read:${chatId}/${mockProfiles[owner].userId}`)
      localStorage.removeItem(`mirea-mock-chat:read:${chatId}/${chat.participant.userId}`)
    }
  }
  if (chat && owner)
    publishMockChat({
      event: { type: 'chat.deleted', payload: { chatId } },
      users: [mockProfiles[owner].userId, chat.participant.userId],
    })
}

const prefix = 'mirea-mock-chat:dialog:'
const chatKey = (id: string) => prefix + id

export function browserStorage() {
  return import.meta.env.MODE !== 'test' && typeof localStorage !== 'undefined'
}

export function readMockStorage(key: string): unknown {
  if (!browserStorage()) return
  const raw = localStorage.getItem(key)
  if (raw === null) return
  try {
    return JSON.parse(raw)
  } catch {
    return
  }
}

function saveMockChat(chat: Chat, owner: Role) {
  mockChatOwners.set(chat.chatId, owner)
  mockChats.set(chat.chatId, chat)
  if (browserStorage())
    localStorage.setItem(
      chatKey(chat.chatId),
      JSON.stringify({
        owner,
        participant: chat.participant,
        createdAt: chat.createdAt,
        matchId: chat.matchId,
        eventId: chat.eventId,
      }),
    )
}

export function findMockChat(chatId: string): Chat | undefined {
  if (browserStorage() && localStorage.getItem(chatKey(chatId)) === 'deleted') return
  const stored = readMockStorage(chatKey(chatId))
  if (
    !stored ||
    typeof stored !== 'object' ||
    !('owner' in stored) ||
    !('participant' in stored) ||
    !('createdAt' in stored) ||
    !('matchId' in stored)
  )
    return mockChats.get(chatId)
  const { owner, participant, createdAt, matchId } = stored
  if (
    (owner !== 'admin' && owner !== 'student' && owner !== 'teacher') ||
    typeof createdAt !== 'string' ||
    (matchId !== null && typeof matchId !== 'string') ||
    !participant ||
    typeof participant !== 'object' ||
    !('userId' in participant) ||
    !('displayName' in participant) ||
    typeof participant.userId !== 'string' ||
    typeof participant.displayName !== 'string'
  )
    return
  mockChatOwners.set(chatId, owner)
  const avatarUrl =
    'avatarUrl' in participant && typeof participant.avatarUrl === 'string'
      ? participant.avatarUrl
      : null
  return {
    chatId,
    createdAt,
    matchId,
    participant: { userId: participant.userId, displayName: participant.displayName, avatarUrl },
    eventId: 'eventId' in stored && typeof stored.eventId === 'string' ? stored.eventId : undefined,
    lastMessage: null,
    unreadCount: 0,
    peerLastReadMessageId: null,
  }
}

export function listMockChats() {
  const ids = new Set(mockChats.keys())
  if (browserStorage())
    for (let index = 0; index < localStorage.length; index++) {
      const key = localStorage.key(index)
      if (key?.startsWith(prefix)) ids.add(key.slice(prefix.length))
    }
  return [...ids].flatMap((id) => {
    const chat = findMockChat(id)
    return chat ? [chat] : []
  })
}

export function mockChatAccess(chatId: string, role: Role) {
  const chat = findMockChat(chatId)
  const owner = mockChatOwners.get(chatId)
  if (!chat || !owner) return
  const userId = mockProfiles[role].userId
  const organizer = mockProfiles[owner]
  if (userId === organizer.userId) return { chat, peer: chat.participant.userId, userId }
  if (userId !== chat.participant.userId) return
  return {
    chat: {
      ...chat,
      participant: {
        userId: organizer.userId,
        displayName: `${organizer.firstName} ${organizer.lastName}`,
        avatarUrl: organizer.photos[0] ?? null,
      },
    },
    userId,
    peer: organizer.userId,
  }
}
