import { delay, http, HttpResponse } from 'msw'

import { getTodayKey } from '@/entities/event'

import type { EventCreate, EventDetail, EventPage } from '@/entities/event'

import { mockProfiles } from '../data/profiles'

import { env } from '@/shared/config/env'

import { mockEvents } from '../data/events'

const baseUrl = env.apiUrl

const mockConfig = {
  failList: false,
  failDetail: false,
  failMembership: false,
  failSave: false,
  delay: 500,
}

function findActiveEvent(eventId: string) {
  return mockEvents.items.find((event) => event.eventId === eventId && event.date >= getTodayKey())
}

function notFound() {
  return HttpResponse.json(
    {
      error: {
        code: 'NOT_FOUND',
        message: 'Мероприятие не найдено',
      },
    },
    { status: 404 },
  )
}

function unavailable() {
  return HttpResponse.json(
    {
      error: {
        code: 'SERVICE_UNAVAILABLE',
        message: 'Сервис мероприятий временно недоступен',
      },
    },
    { status: 503 },
  )
}

async function changeMembership(eventId: string, joined: boolean) {
  await delay(mockConfig.delay)

  if (mockConfig.failMembership) {
    return unavailable()
  }

  const event = findActiveEvent(eventId)

  if (!event) {
    return notFound()
  }

  if (event.joined !== joined) {
    event.joined = joined

    event.memberCount = Math.max(0, event.memberCount + (joined ? 1 : -1))
  }

  return new HttpResponse(null, {
    status: 204,
  })
}

function isAdmin(request: Request) {
  return request.headers.get('X-Demo-Role') === 'admin'
}

function forbidden() {
  return HttpResponse.json(
    {
      error: {
        code: 'FORBIDDEN',
        message: 'Недостаточно прав для выполнения действия',
      },
    },
    { status: 403 },
  )
}

function validateEventInput(input: unknown, current?: EventDetail): EventCreate | null {
  if (!input || typeof input !== 'object' || Object.keys(input).length === 0) {
    return null
  }

  const data = { ...current, ...input }

  if (
    typeof data.title !== 'string' ||
    typeof data.description !== 'string' ||
    typeof data.date !== 'string'
  ) {
    return null
  }

  const title = data.title.trim()
  const description = data.description.trim()
  const date = data.date

  if (!title || title.length > 120 || !description || description.length > 1500) {
    return null
  }

  if (!/^[1-9]\d{3}-\d{2}-\d{2}$/.test(date) || date < getTodayKey()) {
    return null
  }

  const parsedDate = new Date(`${date}T00:00:00Z`)

  if (Number.isNaN(parsedDate.getTime()) || parsedDate.toISOString().slice(0, 10) !== date) {
    return null
  }

  return {
    title,
    description,
    date,
  }
}

function validationError() {
  return HttpResponse.json(
    {
      error: {
        code: 'VALIDATION_ERROR',
        message: 'Проверь название, описание и дату мероприятия',
      },
    },
    { status: 422 },
  )
}

export const eventHandlers = [
  http.get(`${baseUrl}/events`, async ({ request }) => {
    await delay(mockConfig.delay)

    if (mockConfig.failList) {
      return HttpResponse.json(
        {
          error: {
            code: 'SERVICE_UNAVAILABLE',
            message: 'Сервис мероприятий временно недоступен',
          },
        },
        { status: 503 },
      )
    }

    const params = new URL(request.url).searchParams

    const dateFrom = params.get('dateFrom')
    const dateTo = params.get('dateTo')
    const relation = params.get('relation')

    if (dateFrom && dateTo && dateFrom >= dateTo) {
      return HttpResponse.json(
        {
          error: {
            code: 'VALIDATION_ERROR',
            message: 'Некорректный диапазон дат',
          },
        },
        { status: 400 },
      )
    }

    const today = getTodayKey()

    const items = mockEvents.items
      .filter((event) => {
        if (event.date < today) return false

        if (dateFrom && event.date < dateFrom) {
          return false
        }

        if (dateTo && event.date >= dateTo) {
          return false
        }

        if (relation === 'joined' && !event.joined) {
          return false
        }

        return true
      })
      .map((event) => ({
        eventId: event.eventId,
        title: event.title,
        summary: event.description.slice(0, 250),
        date: event.date,
        organizer: event.organizer,
        memberCount: event.memberCount,
        joined: event.joined,

        ...(event.tags ? { tags: event.tags } : {}),

        ...(event.memberPreviews ? { memberPreviews: event.memberPreviews } : {}),
      }))
      .sort((a, b) => a.date.localeCompare(b.date) || a.eventId.localeCompare(b.eventId))

    return HttpResponse.json({
      items,
      nextCursor: null,
    } satisfies EventPage)
  }),

  http.get(`${baseUrl}/events/:eventId`, async ({ params }) => {
    await delay(mockConfig.delay)

    if (mockConfig.failDetail) {
      return unavailable()
    }

    const event = findActiveEvent(String(params.eventId))

    if (!event) {
      return notFound()
    }

    return HttpResponse.json(event)
  }),

  http.put(`${baseUrl}/events/:eventId/members/me`, ({ params }) =>
    changeMembership(String(params.eventId), true),
  ),

  http.delete(`${baseUrl}/events/:eventId/members/me`, ({ params }) =>
    changeMembership(String(params.eventId), false),
  ),

  http.post(`${baseUrl}/events`, async ({ request }) => {
    await delay(mockConfig.delay)

    if (!isAdmin(request)) {
      return forbidden()
    }

    if (mockConfig.failSave) {
      return unavailable()
    }

    const input = validateEventInput(await request.json().catch(() => null))

    if (!input) {
      return validationError()
    }

    const admin = mockProfiles.admin

    const event: EventDetail = {
      eventId: crypto.randomUUID(),

      title: input.title,

      description: input.description,

      date: input.date,

      organizer: {
        userId: admin.userId,

        displayName: `${admin.firstName} ${admin.lastName}`,

        avatarUrl: admin.photos[0] ?? null,
      },

      memberCount: 0,

      memberPreviews: [],

      joined: false,
    }

    mockEvents.items.push(event)

    return HttpResponse.json(event, {
      status: 201,
    })
  }),
  http.patch(`${baseUrl}/events/:eventId`, async ({ request, params }) => {
    await delay(mockConfig.delay)

    if (!isAdmin(request)) {
      return forbidden()
    }

    if (mockConfig.failSave) {
      return unavailable()
    }

    const event = findActiveEvent(String(params.eventId))

    if (!event) {
      return notFound()
    }

    if (event.organizer.userId !== mockProfiles.admin.userId) {
      return forbidden()
    }

    const input = validateEventInput(await request.json().catch(() => null), event)

    if (!input) {
      return validationError()
    }

    event.title = input.title
    event.description = input.description
    event.date = input.date

    return HttpResponse.json(event)
  }),
]
