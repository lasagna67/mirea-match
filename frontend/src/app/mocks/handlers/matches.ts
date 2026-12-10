import { delay, http, HttpResponse } from 'msw'

import type { Match, SwipeResult } from '@/entities/match'

import { env } from '@/shared/config/env'

import { mockCandidates } from '../data/candidates'

import {
  mockSwipes,
  mockMatches,
  mockIncomingLikes,
  findMatchByUserId,
  mockIncomingCreatedAt,
} from '../data/swipes'

import type { IncomingLikePage, MatchPage } from '@/entities/match'

const baseUrl = env.apiUrl.replace(/\/$/, '')

const mockConfig = {
  failSwipe: false,
  failMatch: false,
  failIncoming: false,
  failList: false,
  delay: 500,
}

function unavailable() {
  return HttpResponse.json(
    {
      error: {
        code: 'SERVICE_UNAVAILABLE',
        message: 'Сервис мэтчей временно недоступен',
      },
    },
    { status: 503 },
  )
}

export const matchHandlers = [
  http.get(`${baseUrl}/me/incoming-likes`, async () => {
    await delay(mockConfig.delay)

    if (mockConfig.failIncoming) {
      return unavailable()
    }

    const items = mockCandidates
      .filter(({ profile }) => {
        const userId = profile.userId

        return (
          mockIncomingLikes.has(userId) && !mockSwipes.has(userId) && !findMatchByUserId(userId)
        )
      })
      .map(({ profile }) => ({
        sender: {
          userId: profile.userId,

          displayName: `${profile.firstName} ${profile.lastName}`,

          avatarUrl: profile.photos[0] ?? null,
        },

        createdAt: mockIncomingCreatedAt.get(profile.userId) ?? new Date().toISOString(),
      }))

    return HttpResponse.json({
      items,
      nextCursor: null,
    } satisfies IncomingLikePage)
  }),

  http.get(`${baseUrl}/matches`, async () => {
    await delay(mockConfig.delay)

    if (mockConfig.failList) {
      return unavailable()
    }

    const items = Array.from(mockMatches.values())
      .filter((match) => match.status === 'CONFIRMED')
      .sort((a, b) => Date.parse(b.matchedAt) - Date.parse(a.matchedAt))

    return HttpResponse.json({
      items,
      nextCursor: null,
    } satisfies MatchPage)
  }),

  http.put(`${baseUrl}/me/swipes/:targetUserId`, async ({ params, request }) => {
    await delay(mockConfig.delay)

    if (mockConfig.failSwipe) {
      return unavailable()
    }

    const targetUserId = String(params.targetUserId)

    const candidate = mockCandidates.find(({ profile }) => profile.userId === targetUserId)

    if (!candidate) {
      return HttpResponse.json(
        {
          error: {
            code: 'NOT_FOUND',
            message: 'Анкета не найдена',
          },
        },
        { status: 404 },
      )
    }

    const body = (await request.json()) as {
      decision?: unknown
    }

    const { decision } = body

    if (decision !== 'LIKE' && decision !== 'DISLIKE') {
      return HttpResponse.json(
        {
          error: {
            code: 'VALIDATION_FAILED',
            message: 'Некорректное решение',
          },
        },
        { status: 422 },
      )
    }

    const previousDecision = mockSwipes.get(targetUserId)

    // Повтор одинакового запроса
    // возвращает существующий результат.
    if (previousDecision === decision) {
      return HttpResponse.json({
        targetUserId,
        decision,
        match: findMatchByUserId(targetUserId),
      } satisfies SwipeResult)
    }

    if (previousDecision) {
      return HttpResponse.json(
        {
          error: {
            code: 'CONFLICT',
            message: 'Анкета уже просмотрена',
          },
        },
        { status: 409 },
      )
    }

    mockSwipes.set(targetUserId, decision)

    let match: Match | null = null

    if (decision === 'LIKE' && mockIncomingLikes.has(targetUserId)) {
      const profile = candidate.profile

      match = {
        matchId: crypto.randomUUID(),

        participant: {
          userId: profile.userId,
          displayName: `${profile.firstName} ${profile.lastName}`,
          avatarUrl: profile.photos[0] ?? null,
        },

        status: 'CONFIRMED',
        chatStatus: 'PENDING',
        chatId: null,

        matchedAt: new Date().toISOString(),
      }

      mockMatches.set(match.matchId, match)
    }

    return HttpResponse.json({
      targetUserId,
      decision,
      match,
    } satisfies SwipeResult)
  }),

  http.get(`${baseUrl}/matches/:matchId`, async ({ params }) => {
    await delay(mockConfig.delay)

    if (mockConfig.failMatch) {
      return unavailable()
    }

    const match = mockMatches.get(String(params.matchId))

    if (!match) {
      return HttpResponse.json(
        {
          error: {
            code: 'NOT_FOUND',
            message: 'Мэтч не найден',
          },
        },
        { status: 404 },
      )
    }

    return HttpResponse.json(match)
  }),
]
