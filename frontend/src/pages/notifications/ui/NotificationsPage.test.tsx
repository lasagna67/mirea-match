import { act, screen, within } from '@testing-library/react'
import { http, HttpResponse } from 'msw'
import { expect, it, vi } from 'vitest'

import { mockNotifications } from '@/app/mocks/data/notifications'
import { SearchPage } from '@/pages/search'
import { routes } from '@/app/router/routes'
import { renderWithProviders } from '@/app/testing/render-with-providers'
import { server } from '@/app/testing/server'
import { notificationApi } from '@/entities/notification'
import type { NotificationPage } from '@/entities/notification'
import { useDemoSessionStore, useSessionStore } from '@/entities/session'

import { NotificationsPage } from './NotificationsPage'

const endpoint = '/api/v1/notifications'
const error = () =>
  HttpResponse.json(
    {
      error: { code: 'UNAVAILABLE', message: 'Лента недоступна', requestId: 'test-notifications' },
    },
    { status: 503 },
  )

function renderPage() {
  useDemoSessionStore.getState().login('student')
  return renderWithProviders(<NotificationsPage />)
}

it('opens notifications from the search header and shows category, content, dates and read states', async () => {
  useDemoSessionStore.getState().login('student')
  const { user, router } = renderWithProviders(null, { routes, path: '/search' })
  const notifications = await screen.findByRole('link', { name: 'Уведомления' })
  const filters = screen.getByRole('link', { name: 'Фильтры: 0' })
  expect(notifications).toHaveAttribute('href', '/notifications')
  expect(notifications.className.split(' ').sort()).toEqual(filters.className.split(' ').sort())
  expect(notifications.nextElementSibling).toBe(filters)
  expect(
    within(screen.getByRole('navigation', { name: 'Основная навигация' })).queryByRole('link', {
      name: 'Уведомления',
    }),
  ).not.toBeInTheDocument()
  await user.click(notifications)
  expect(await screen.findByRole('heading', { name: mockNotifications[0].title })).toBeVisible()
  expect(router.state.location.pathname).toBe('/notifications')
  expect(screen.getByText('Новое мероприятие')).toBeVisible()
  expect(screen.getByText(mockNotifications[0].content!)).toBeVisible()
  expect(screen.getByText('Не прочитано', { exact: true })).toBeVisible()
  expect(screen.getByText('Прочитано', { exact: true })).toBeVisible()
  const item = screen.getByRole('heading', { name: mockNotifications[0].title }).closest('li')!
  expect(item.querySelector('time')).toHaveAttribute('datetime', mockNotifications[0].createdAt)
  expect(item.querySelector('time')).not.toBeEmptyDOMElement()
})

it('shows loading and empty states', async () => {
  let release!: () => void
  const pending = new Promise<void>((resolve) => {
    release = resolve
  })
  server.use(
    http.get(endpoint, async () => {
      await pending
      return HttpResponse.json<NotificationPage>({ items: [], nextCursor: null, unreadCount: 0 })
    }),
  )
  renderPage()
  expect(screen.getByRole('status', { name: 'Загрузка уведомлений' })).toBeVisible()
  await act(async () => release())
  expect(await screen.findByRole('heading', { name: 'Уведомлений пока нет' })).toBeVisible()
  expect(screen.queryByRole('button', { name: 'Ещё уведомления' })).not.toBeInTheDocument()
})

it('retries an initial failure', async () => {
  const requests = vi.fn()
  server.use(
    http.get(endpoint, () => {
      requests()
      return error()
    }),
  )
  const { user } = renderPage()
  expect(await screen.findByRole('alert')).toHaveTextContent('Лента недоступна')
  server.use(
    http.get(endpoint, () => {
      requests()
      return HttpResponse.json<NotificationPage>({
        items: mockNotifications,
        nextCursor: null,
        unreadCount: 1,
      })
    }),
  )
  await user.click(screen.getByRole('button', { name: 'Повторить загрузку' }))
  expect(await screen.findByRole('heading', { name: mockNotifications[0].title })).toBeVisible()
  expect(requests).toHaveBeenCalledTimes(2)
})

it('keeps the first page when loading the next fails and retries the same cursor', async () => {
  const cursors: (string | null)[] = []
  let failNext = true
  server.use(
    http.get(endpoint, ({ request }) => {
      const cursor = new URL(request.url).searchParams.get('cursor')
      cursors.push(cursor)
      expect(request.headers.get('X-Demo-Role')).toBe('student')
      if (cursor && failNext) return error()
      return HttpResponse.json<NotificationPage>({
        items: [mockNotifications[cursor ? 1 : 0]],
        nextCursor: cursor ? null : 'opaque-next',
        unreadCount: 1,
      })
    }),
  )
  const { user } = renderPage()
  await user.click(await screen.findByRole('button', { name: 'Ещё уведомления' }))
  expect(await screen.findByRole('alert')).toHaveTextContent('Лента недоступна')
  expect(screen.getByRole('heading', { name: mockNotifications[0].title })).toBeVisible()
  failNext = false
  await user.click(screen.getByRole('button', { name: 'Повторить загрузку' }))
  expect(await screen.findByRole('heading', { name: mockNotifications[1].title })).toBeVisible()
  expect(within(screen.getByRole('list')).getAllByRole('listitem')).toHaveLength(2)
  expect(cursors).toEqual([null, 'opaque-next', 'opaque-next'])
  expect(screen.queryByRole('button', { name: 'Ещё уведомления' })).not.toBeInTheDocument()
})

it('uses a separate cache for each demo account', async () => {
  server.use(
    http.get(endpoint, ({ request }) =>
      HttpResponse.json<NotificationPage>({
        items: [{ ...mockNotifications[0], title: request.headers.get('X-Demo-Role')! }],
        nextCursor: null,
        unreadCount: 1,
      }),
    ),
  )
  renderPage()
  expect(await screen.findByRole('heading', { name: 'student' })).toBeVisible()
  act(() => useDemoSessionStore.getState().login('teacher'))
  expect(await screen.findByRole('heading', { name: 'teacher' })).toBeVisible()
  expect(screen.queryByRole('heading', { name: 'student' })).not.toBeInTheDocument()
})

it('opens notifications from the real search header without a demo header', async () => {
  useSessionStore.setState({
    status: 'authenticated',
    account: {
      userId: 'cbd8e3dc-22a3-4f48-a0b5-d35b8b8dfc01',
      email: 'student@example.test',
      role: 'STUDENT',
      profileState: 'COMPLETE',
    },
  })
  server.use(
    http.get(endpoint, ({ request }) => {
      expect(request.headers.has('X-Demo-Role')).toBe(false)
      return HttpResponse.json<NotificationPage>({
        items: mockNotifications,
        nextCursor: null,
        unreadCount: 1,
      })
    }),
  )
  const { user, unmount, router } = renderWithProviders(null, {
    path: '/search',
    routes: [
      { path: '/search', element: <SearchPage real /> },
      { path: '/notifications', Component: NotificationsPage },
    ],
  })
  try {
    const notifications = screen.getByRole('link', { name: 'Уведомления' })
    const filters = screen.getByRole('link', { name: 'Фильтры: 0' })
    expect(notifications.className.split(' ').sort()).toEqual(filters.className.split(' ').sort())
    expect(notifications.nextElementSibling).toBe(filters)
    await user.click(notifications)
    expect(router.state.location.pathname).toBe('/notifications')
    expect(await screen.findByRole('heading', { name: mockNotifications[0].title })).toBeVisible()
  } finally {
    unmount()
    useSessionStore.setState(useSessionStore.getInitialState(), true)
  }
})

it('serves cursor pages and unread filtering through the mock API', async () => {
  const first = await notificationApi.getList({ limit: 1 }, undefined, 'student')
  expect(first.items).toEqual([mockNotifications[0]])
  expect(first.nextCursor).toEqual(expect.any(String))
  expect(first.unreadCount).toBe(1)
  const second = await notificationApi.getList(
    { limit: 1, cursor: first.nextCursor! },
    undefined,
    'student',
  )
  expect(second.items).toEqual([mockNotifications[1]])
  expect(second.nextCursor).toBeNull()
  const unread = await notificationApi.getList({ unread: true }, undefined, 'student')
  expect(unread.items).toEqual([mockNotifications[0]])
  await expect(
    notificationApi.getList({ cursor: 'invalid' }, undefined, 'student'),
  ).rejects.toMatchObject({ status: 400 })
  await expect(notificationApi.getList()).rejects.toMatchObject({ status: 401 })
  expect(unread.unreadCount).toBe(1)
})
