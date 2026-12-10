import type { Chat, ChatMessage, ReadCursor } from '@/entities/chat'

import type { Match } from '@/entities/match'

import { mockMatches, mockSwipes } from './swipes'

const createdAt = new Date(Date.now() - 60 * 60 * 1000).toISOString()

const sentAt = new Date(Date.now() - 15 * 60 * 1000).toISOString()

const participant = {
  userId: 'demo-alexander',
  displayName: 'Александр Иванов',
  avatarUrl: null,
}

const initialMatch: Match = {
  matchId: 'demo-match-alexander',

  participant,

  status: 'CONFIRMED',

  chatStatus: 'READY',

  chatId: 'demo-chat-alexander',

  matchedAt: createdAt,
}

const initialMessage: ChatMessage = {
  messageId: 'demo-message-1',

  chatId: 'demo-chat-alexander',

  senderUserId: participant.userId,

  text: 'Привет! Собираешься на хакатон?',

  sentAt,
}

const initialChat: Chat = {
  chatId: 'demo-chat-alexander',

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
}

export const mockChats = new Map<string, Chat>([[initialChat.chatId, initialChat]])

export const mockMessages = new Map<string, ChatMessage[]>([[initialChat.chatId, [initialMessage]]])

export const mockReadCursors = new Map<string, ReadCursor>()

mockMatches.set(initialMatch.matchId, initialMatch)

mockSwipes.set(participant.userId, 'LIKE')
