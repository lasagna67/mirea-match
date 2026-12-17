import { screen, waitFor } from '@testing-library/react'
import { http, HttpResponse } from 'msw'
import { expect, it } from 'vitest'
import { renderWithProviders } from '@/app/testing/render-with-providers'
import { server } from '@/app/testing/server'
import { useSessionStore } from '@/entities/session'
import { setCsrfToken } from '@/shared/api'
import { NotificationSettings } from './NotificationSettings'

it('hides message settings and persists changes without demo headers', async () => {
  useSessionStore.setState({
    status: 'authenticated',
    account: {
      userId: 'owner',
      email: 'owner@example.test',
      role: 'STUDENT',
      profileState: 'COMPLETE',
    },
    loggingOut: false,
  })
  setCsrfToken('csrf')
  const items = ['new_match', 'new_message', 'new_event', 'new_like', 'future_category'].map(
    (categoryCode) => ({ categoryCode, title: categoryCode, enabled: true, defaultEnabled: true }),
  )
  let body: unknown
  server.use(
    http.get('/api/v1/me/notification-settings', ({ request }) => {
      expect(request.headers.has('X-Demo-Role')).toBe(false)
      return HttpResponse.json({ items })
    }),
    http.put('/api/v1/me/notification-settings/new_event', async ({ request }) => {
      expect(request.headers.has('X-Demo-Role')).toBe(false)
      body = await request.json()
      items[2].enabled = false
      return HttpResponse.json(items[2])
    }),
  )
  const { user } = renderWithProviders(<NotificationSettings />)
  const toggle = await screen.findByRole('switch', { name: 'new_event' })
  expect(screen.getAllByRole('switch')).toHaveLength(3)
  expect(screen.queryByText('new_message')).not.toBeInTheDocument()
  expect(screen.queryByText('future_category')).not.toBeInTheDocument()
  await user.click(toggle)
  await waitFor(() => expect(toggle).toHaveAttribute('aria-checked', 'false'))
  expect(body).toEqual({ enabled: false })
})

it('shows a real notification settings error and allows retry', async () => {
  useSessionStore.setState({
    status: 'authenticated',
    account: {
      userId: 'owner',
      email: 'owner@example.test',
      role: 'STUDENT',
      profileState: 'COMPLETE',
    },
    loggingOut: false,
  })
  server.use(
    http.get('/api/v1/me/notification-settings', () =>
      HttpResponse.json(
        {
          error: {
            code: 'UNAVAILABLE',
            message: 'Настройки уведомлений недоступны',
            requestId: 'notification-settings',
          },
        },
        { status: 503 },
      ),
    ),
  )
  const { user } = renderWithProviders(<NotificationSettings />)
  expect(await screen.findByRole('alert')).toHaveTextContent('Настройки уведомлений недоступны')
  server.use(
    http.get('/api/v1/me/notification-settings', () =>
      HttpResponse.json({
        items: [
          {
            categoryCode: 'new_event',
            title: 'Новые мероприятия',
            enabled: true,
            defaultEnabled: true,
          },
        ],
      }),
    ),
  )
  await user.click(screen.getByRole('button', { name: 'Повторить' }))
  expect(await screen.findByRole('switch', { name: 'Новые мероприятия' })).toHaveAttribute(
    'aria-checked',
    'true',
  )
  expect(screen.queryByRole('alert')).not.toBeInTheDocument()
})
