import { delay, http, HttpResponse } from 'msw'

import { readSearchParams } from '@/entities/discovery'

import { env } from '@/shared/config/env'

import { mockCandidates } from '../data/candidates'
import { mockProfiles } from '../data/profiles'
import { mockSwipes } from '../data/swipes'

const baseUrl = env.apiUrl.replace(/\/$/, '')

const mockConfig = {
  failList: false,
  failDetail: false,
  delay: 500,
}

function normalize(value: string) {
  return value.trim().toLowerCase()
}

function hasAny(values: string[], selected: string[]) {
  if (!selected.length) return true

  return selected.some((item) => values.some((value) => normalize(value) === normalize(item)))
}

function countCommonInterests(interests: string[]) {
  const ownInterests = new Set(mockProfiles.student.interests.map(normalize))

  return new Set(interests.map(normalize).filter((interest) => ownInterests.has(interest))).size
}

function unavailable() {
  return HttpResponse.json(
    {
      error: {
        code: 'SERVICE_UNAVAILABLE',
        message: 'Сервис поиска временно недоступен',
      },
    },
    { status: 503 },
  )
}

export const discoveryHandlers = [
  http.get(`${baseUrl}/discovery`, async ({ request }) => {
    await delay(mockConfig.delay)

    if (mockConfig.failList) {
      return unavailable()
    }

    const url = new URL(request.url)

    const filters = readSearchParams(url.searchParams)

    let candidates = mockCandidates.filter(
      ({ profile }) =>
        profile.userId !== mockProfiles.student.userId && !mockSwipes.has(profile.userId),
    )

    if (filters.mode === 'FRIENDS') {
      candidates = candidates.filter(({ profile, gender }) => {
        const matchesInterests = hasAny(profile.interests, filters.interests)

        const matchesGender = !filters.gender || gender === filters.gender

        return matchesInterests && matchesGender
      })

      candidates.sort(
        (a, b) =>
          countCommonInterests(b.profile.interests) - countCommonInterests(a.profile.interests),
      )
    }

    if (filters.mode === 'TEAM') {
      candidates = candidates.filter(({ profile }) => hasAny(profile.skills, filters.skills))
    }

    if (filters.mode === 'EVENTS') {
      candidates = candidates.filter(
        (candidate) => Boolean(filters.eventId) && candidate.eventIds.includes(filters.eventId),
      )

      const eventGoal = 'Найти компанию на мероприятие'

      candidates.sort(
        (a, b) =>
          Number(b.profile.goals.includes(eventGoal)) - Number(a.profile.goals.includes(eventGoal)),
      )
    }

    return HttpResponse.json({
      items: candidates.map((candidate) => candidate.profile),

      nextCursor: null,
    })
  }),

  http.get(`${baseUrl}/profiles/:userId`, async ({ params }) => {
    await delay(mockConfig.delay)

    if (mockConfig.failDetail) {
      return unavailable()
    }

    const candidate = mockCandidates.find(({ profile }) => profile.userId === params.userId)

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

    return HttpResponse.json(candidate.profile)
  }),
]
