import { delay, http, HttpResponse } from 'msw'

import { getTodayKey } from '@/entities/event'
import type {
  EventDetail,
  EventPage,
} from '@/entities/event'

import { env } from '@/shared/config/env'

import { mockEvents } from '../data/events'

const baseUrl = env.apiUrl

const mockConfig = {
  failList: false,
  failDetail: false,
  failMembership: false,
  delay: 500,
}

function findActiveEvent(eventId: string) {
  return mockEvents.items.find(
    (event) =>
      event.eventId === eventId &&
      event.date >= getTodayKey(),
  )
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

async function changeMembership(
  eventId: string,
  joined: boolean,
) {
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

    event.memberCount = Math.max(
      0,
      event.memberCount + (joined ? 1 : -1),
    )
  }

  return new HttpResponse(null, {
    status: 204,
  })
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
      .sort((a, b) => a.date.localeCompare(b.date) || a.eventId.localeCompare(b.eventId))

    return HttpResponse.json({
      items,
      nextCursor: null,
    } satisfies EventPage)
  }),

  http.get(
    `${baseUrl}/events/:eventId`,
    async ({ params }) => {
      await delay(mockConfig.delay)

      if (mockConfig.failDetail) {
        return unavailable()
      }

      const event = findActiveEvent(
        String(params.eventId),
      )

      if (!event) {
        return notFound()
      }

      return HttpResponse.json({
        ...event,

        description:
          event.summary ||
          'Университетское мероприятие для студентов. Подробности участия можно уточнить у организатора.',
      } satisfies EventDetail)
    },
  ),

  http.put(
    `${baseUrl}/events/:eventId/members/me`,
    ({ params }) =>
      changeMembership(
        String(params.eventId),
        true,
      ),
  ),

  http.delete(
    `${baseUrl}/events/:eventId/members/me`,
    ({ params }) =>
      changeMembership(
        String(params.eventId),
        false,
      ),
  ),
]
