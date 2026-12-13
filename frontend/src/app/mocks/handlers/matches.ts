import { http, HttpResponse } from 'msw'

import type { Match, SwipeResult } from '@/entities/match'

import { notifyMockUser } from '../data/notifications'
import { mockCandidates } from '../data/candidates'
import { createMockChat, detachMockMatchChat } from '../data/chats'
import { mockPage } from '../data/page'
import {
  activeSwipe,
  findMatchByUserId,
  mockIncomingCreatedAt,
  mockIncomingLikes,
  mockMatches,
  mockSwipes,
} from '../data/swipes'
import { mockDemoRole, mockProfileError } from './catalog'
import { demoProfile } from './profile'

const denied = () => mockProfileError(403, 'FORBIDDEN', 'Анкета или операция недоступна')
const missing = () => mockProfileError(404, 'NOT_FOUND', 'Анкета или мэтч не найдены')
const conflict = () => mockProfileError(409, 'CONFLICT', 'Анкета уже просмотрена')

function eligible(request: Request) {
  const profile = demoProfile('student')
  return (
    mockDemoRole(request) === 'student' &&
    profile.state === 'COMPLETE' &&
    profile.privacy.discoveryEnabled
  )
}

function preview(candidate: (typeof mockCandidates)[number]) {
  const { profile } = candidate
  return {
    userId: profile.userId,
    displayName: `${profile.firstName} ${profile.lastName}`,
    avatarUrl: profile.photos[0] ?? null,
  }
}

function ready(match: Match) {
  // Mock delivers the automatic chat on the next read after the swipe.
  if (match.status === 'CONFIRMED' && match.chatStatus === 'PENDING') {
    const { chat } = createMockChat('student', match.participant, { matchId: match.matchId })
    match.chatId = chat.chatId
    match.chatStatus = 'READY'
  }
  return match
}

export const matchHandlers = [
  http.get('/api/v1/me/incoming-likes', ({ request }) => {
    if (mockDemoRole(request) !== 'student') return denied()
    const items = mockCandidates
      .filter(
        ({ profile, complete, discoveryEnabled }) =>
          complete !== false &&
          discoveryEnabled !== false &&
          mockIncomingLikes.has(profile.userId) &&
          !activeSwipe(profile.userId) &&
          !findMatchByUserId(profile.userId),
      )
      .map((candidate) => ({
        sender: preview(candidate),
        createdAt: mockIncomingCreatedAt.get(candidate.profile.userId) ?? new Date().toISOString(),
      }))
      .sort(
        (a, b) =>
          b.createdAt.localeCompare(a.createdAt) || a.sender.userId.localeCompare(b.sender.userId),
      )
    return mockPage(items, new URL(request.url), 'incoming', ({ sender }) => sender.userId)
  }),
  http.get('/api/v1/matches', ({ request }) => {
    if (mockDemoRole(request) !== 'student') return denied()
    const items = [...mockMatches.values()]
      .filter((match) => match.status === 'CONFIRMED')
      .sort((a, b) => b.matchedAt.localeCompare(a.matchedAt) || a.matchId.localeCompare(b.matchId))
      .map(ready)
    return mockPage(items, new URL(request.url), 'matches', ({ matchId }) => matchId)
  }),
  http.put('/api/v1/me/swipes/:targetUserId', async ({ params, request }) => {
    if (!eligible(request)) return denied()
    const targetUserId = String(params.targetUserId)
    if (targetUserId === demoProfile('student').userId) return denied()
    const candidate = mockCandidates.find(({ profile }) => profile.userId === targetUserId)
    if (!candidate || candidate.complete === false || candidate.discoveryEnabled === false)
      return missing()
    const body: unknown = await request.json().catch(() => null)
    if (
      !body ||
      typeof body !== 'object' ||
      Object.keys(body).length !== 1 ||
      !('decision' in body) ||
      (body.decision !== 'LIKE' && body.decision !== 'DISLIKE')
    ) {
      return mockProfileError(422, 'VALIDATION_FAILED', 'Некорректное решение')
    }
    const { decision } = body
    const previous = activeSwipe(targetUserId)
    const existing = findMatchByUserId(targetUserId)
    if (existing?.status === 'CANCELED') return conflict()
    if (previous === decision)
      return HttpResponse.json({ targetUserId, decision, match: existing } satisfies SwipeResult)
    if (previous || existing) return conflict()
    mockSwipes.set(targetUserId, { decision, at: Date.now() })
    const sender = demoProfile('student')
    if (decision === 'LIKE')
      notifyMockUser(targetUserId, `like:${sender.userId}:${targetUserId}`, {
        categoryCode: 'new_like',
        title: 'Вам поставили лайк',
        content: `${sender.firstName} ${sender.lastName} хочет познакомиться`,
        payload: { userId: sender.userId },
      })
    let match: Match | null = null
    if (decision === 'LIKE' && mockIncomingLikes.has(targetUserId)) {
      match = {
        matchId: crypto.randomUUID(),
        participant: preview(candidate),
        status: 'CONFIRMED',
        chatStatus: 'PENDING',
        chatId: null,
        matchedAt: new Date().toISOString(),
      }
      mockMatches.set(match.matchId, match)
      for (const [recipient, peer] of [
        [sender.userId, targetUserId],
        [targetUserId, sender.userId],
      ]) {
        notifyMockUser(recipient, `match:${match.matchId}`, {
          categoryCode: 'new_match',
          title: 'У вас новый мэтч',
          payload: { matchId: match.matchId, userId: peer },
        })
      }
    }
    return HttpResponse.json({ targetUserId, decision, match } satisfies SwipeResult)
  }),
  http.get('/api/v1/matches/:matchId', ({ request, params }) => {
    if (mockDemoRole(request) !== 'student') return denied()
    const match = mockMatches.get(String(params.matchId))
    return match ? HttpResponse.json(ready(match)) : missing()
  }),
  http.patch('/api/v1/matches/:matchId', async ({ request, params }) => {
    if (mockDemoRole(request) !== 'student') return denied()
    const match = mockMatches.get(String(params.matchId))
    if (!match) return missing()
    const body: unknown = await request.json().catch(() => null)
    if (
      !body ||
      typeof body !== 'object' ||
      Object.keys(body).length !== 1 ||
      !('status' in body) ||
      body.status !== 'CANCELED'
    ) {
      return mockProfileError(422, 'VALIDATION_FAILED', 'Некорректный статус мэтча')
    }
    notifyMockUser(match.participant.userId, `cancel:${match.matchId}`, {
      categoryCode: 'match_cancelled',
      title: 'Мэтч отменён',
      payload: { matchId: match.matchId, userId: demoProfile('student').userId },
    })
    if (match.chatId) detachMockMatchChat(match.chatId)
    Object.assign(match, { status: 'CANCELED', chatStatus: null, chatId: null })
    return HttpResponse.json(match)
  }),
]
