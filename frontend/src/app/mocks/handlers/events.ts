import { delay, http, HttpResponse } from 'msw'

import { getTodayKey } from '@/entities/event'
import type { EventPage } from '@/entities/event'

import { env } from '@/shared/config/env'

import { mockEvents } from '../data/events'

const baseUrl = env.apiUrl

const mockConfig = {
  failList: false,
  delay: 500,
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
]
