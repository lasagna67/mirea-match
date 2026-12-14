import { screen, waitFor, within } from '@testing-library/react'
import { http, HttpResponse } from 'msw'
import { beforeEach, expect, it, vi } from 'vitest'

import { mockProfiles } from '@/app/mocks/data/profiles'
import { mockNotifications } from '@/app/mocks/data/notifications'
import { notificationKeys } from '@/entities/notification'
import { mockCatalog } from '@/app/mocks/data/catalog'
import { eventApi } from '@/entities/event'
import { mockEvents } from '@/app/mocks/data/events'
import { routes } from '@/app/router/routes'
import { renderWithProviders } from '@/app/testing/render-with-providers'
import { server } from '@/app/testing/server'
import { useDemoSessionStore } from '@/entities/session'

beforeEach(() => {
  useDemoSessionStore.getState().login('student')
  vi.setSystemTime(new Date('2027-01-10T12:00:00Z'))
})

it('applies friends filters, sends interest via the keyboard and opens a mutual match', async () => {
  const swipe = vi.fn()
  const discovery = vi.fn()
  server.use(
    http.get('/api/v1/discovery', ({ request }) => {
      const params = new URL(request.url).searchParams
      discovery(params.get('mode'), params.getAll('tagId'))
    }),
    http.put('/api/v1/me/swipes/:targetUserId', async ({ request, params }) => {
      swipe(params.targetUserId, await request.clone().json())
    }),
  )
  const { user } = renderWithProviders(null, { routes, path: '/search' })

  await user.click(await screen.findByRole('link', { name: 'Фильтры: 0' }))
  await user.click(await screen.findByRole('button', { name: 'Дизайн' }))
  await user.click(screen.getByRole('button', { name: 'Применить' }))

  const candidate = await screen.findByRole('button', { name: /^Анкета Анна Петрова/ })
  expect(await screen.findByText('Найдено анкет: 1')).toBeVisible()
  expect(discovery).toHaveBeenCalledWith('FRIENDS', [
    mockCatalog.tags.find(({ title }) => title === 'Дизайн')?.id,
  ])

  candidate.focus()
  await user.keyboard('{ArrowRight}')
  expect(await screen.findByRole('heading', { name: 'У вас мэтч!' })).toBeVisible()
  expect(swipe).toHaveBeenCalledExactlyOnceWith('c3c60240-64a8-56df-bedd-f255e8d95141', {
    decision: 'LIKE',
  })

  const createChat = vi.fn()
  server.use(
    http.post('/api/v1/chats', async ({ request }) => {
      createChat(await request.clone().json())
    }),
  )
  await user.click(await screen.findByRole('button', { name: 'Начать общение' }))
  expect(await screen.findByRole('textbox', { name: 'Сообщение' })).toBeVisible()
  expect(createChat).not.toHaveBeenCalled()
})

it('selects an event to search for company', async () => {
  mockProfiles.student.goals = ['Найти компанию на мероприятие']
  const discovery = vi.fn()
  server.use(
    http.get('/api/v1/discovery', ({ request }) => {
      const params = new URL(request.url).searchParams
      discovery(params.get('mode'), params.get('eventId'))
    }),
  )
  await eventApi.join(mockEvents.items[0].eventId)
  const { user } = renderWithProviders(null, { routes, path: '/search' })

  await user.click(await screen.findByRole('button', { name: 'События' }))
  expect(screen.getByRole('heading', { name: 'Выберите мероприятие' })).toBeVisible()
  await screen.findByRole('option', { name: mockEvents.items[0].title })
  await user.selectOptions(screen.getByLabelText('Мероприятие'), mockEvents.items[0].eventId)

  expect(await screen.findByRole('button', { name: /^Анкета Мария Соколова/ })).toBeVisible()
  expect(discovery).toHaveBeenCalledWith('EVENTS', mockEvents.items[0].eventId)
})

it('shows loading and a 503, then retries an empty team search', async () => {
  let releaseRequest!: () => void
  const pendingRequest = new Promise<void>((resolve) => {
    releaseRequest = resolve
  })
  server.use(
    http.get(
      '/api/v1/discovery',
      async () => {
        await pendingRequest
        return HttpResponse.json(
          { error: { code: 'SERVICE_UNAVAILABLE', message: 'Поиск недоступен' } },
          { status: 503 },
        )
      },
      { once: true },
    ),
  )

  const { user } = renderWithProviders(null, {
    routes,
    path: '/search?mode=TEAM&tagId=cbd8e3dc-22a3-4f48-a0b5-000000000103',
  })

  try {
    expect(await screen.findByRole('status', { name: 'Загрузка кандидатов' })).toBeVisible()
  } finally {
    releaseRequest()
  }
  expect(await screen.findByText('Поиск недоступен')).toBeVisible()
  await user.click(screen.getByRole('button', { name: 'Повторить' }))
  expect(await screen.findByRole('heading', { name: 'Анкет больше нет' })).toBeVisible()
})

it('keeps the candidate and shows the rate limit message after a rejected swipe', async () => {
  server.use(
    http.put('/api/v1/me/swipes/e4425621-b0dd-52c5-a6af-cebe3d814be3', () =>
      HttpResponse.json(
        { error: { code: 'RATE_LIMITED', message: 'Слишком много запросов' } },
        { status: 429, headers: { 'Retry-After': '60' } },
      ),
    ),
  )
  const { user } = renderWithProviders(null, {
    routes,
    path: '/search?mode=TEAM&tagId=cbd8e3dc-22a3-4f48-a0b5-000000000102',
  })
  const card = await screen.findByRole('button', { name: /^Анкета Дмитрий Волков/ })

  card.focus()
  await user.keyboard('{ArrowLeft}')

  expect(await screen.findByRole('alert')).toHaveTextContent('Слишком много запросов')
  expect(card).toBeVisible()
})

it.each([0, 1, 120])('shows the server unread total %s on Bell', async (count) => {
  server.use(
    http.get('/api/v1/notifications', ({ request }) => {
      expect(new URL(request.url).searchParams.get('limit')).toBe('1')
      return HttpResponse.json({
        items: [{ ...mockNotifications[0], readAt: count ? null : mockNotifications[0].createdAt }],
        nextCursor: null,
        unreadCount: count,
      })
    }),
  )
  const { queryClient } = renderWithProviders(null, { routes, path: '/search' })
  const bell = await screen.findByRole('link', { name: 'Уведомления' })
  await waitFor(() =>
    expect(queryClient.getQueryData(notificationKeys.unreadCount(undefined, 'student'))).toBe(
      count,
    ),
  )
  if (count) {
    expect(await within(bell).findByText(count > 99 ? '99+' : String(count))).toBeVisible()
  } else {
    await waitFor(() => expect(bell.querySelector('span')).toBeNull())
  }
  expect(bell).toHaveAttribute('href', '/notifications')
})

it('returns from a public profile to the same filtered search and candidate', async () => {
  const { user, router } = renderWithProviders(null, { routes, path: '/search?mode=TEAM' })
  const candidate = await screen.findByRole('button', { name: /^Анкета / })
  const name = candidate.getAttribute('aria-label')!
  await user.click(candidate)
  await screen.findByRole('heading', { name: 'Анкета пользователя' })
  await user.click(screen.getByRole('button', { name: 'Назад' }))
  expect(router.state.location.pathname).toBe('/search')
  expect(router.state.location.search).toBe('?mode=TEAM')
  expect(await screen.findByRole('button', { name })).toBeVisible()
})
