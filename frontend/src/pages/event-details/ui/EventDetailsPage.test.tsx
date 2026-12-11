import { screen } from '@testing-library/react'
import { expect, it, vi } from 'vitest'

import { mockEvents } from '@/app/mocks/data/events'
import { routes } from '@/app/router/routes'
import { renderWithProviders } from '@/app/testing/render-with-providers'
import { useDemoSessionStore } from '@/entities/session'

it('opens an upcoming event from the events list', async () => {
  vi.setSystemTime(new Date('2027-01-10T12:00:00Z'))
  useDemoSessionStore.getState().login('teacher')
  const event = mockEvents.items[0]
  const { user, router } = renderWithProviders(null, { routes, path: '/events' })

  await user.click(await screen.findByRole('link', { name: new RegExp(event.title) }))
  expect(await screen.findByRole('heading', { name: event.title, level: 1 })).toBeVisible()
  expect(await screen.findByText(event.description)).toBeVisible()
  expect(router.state.location.pathname).toBe(`/events/${event.eventId}`)
})

it('shows the event not found response', async () => {
  useDemoSessionStore.getState().login('teacher')
  renderWithProviders(null, { routes, path: '/events/nonexistent' })

  expect(await screen.findByRole('heading', { name: 'Мероприятие недоступно' })).toBeVisible()
  expect(screen.getByText('Мероприятие не найдено')).toBeVisible()
})
