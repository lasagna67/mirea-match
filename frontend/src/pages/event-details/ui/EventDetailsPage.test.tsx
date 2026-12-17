import { screen, within } from '@testing-library/react'
import { expect, it, vi } from 'vitest'

import { eventMembers, mockEvents, mockRejectedMembers } from '@/app/mocks/data/events'
import { mockProfiles } from '@/app/mocks/data/profiles'
import { routes } from '@/app/router/routes'
import { renderWithProviders } from '@/app/testing/render-with-providers'
import { eventApi } from '@/entities/event'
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

it('lets the teacher cancel, then confirm rejection for the selected student', async () => {
  vi.setSystemTime(new Date('2027-01-10T12:00:00Z'))
  useDemoSessionStore.getState().login('teacher')
  const event = mockEvents.items[0]
  event.organizer.userId = mockProfiles.teacher.userId
  const members = eventMembers(event.eventId)
  members.set(mockProfiles.student.userId, new Date().toISOString())
  const initialCount = members.size
  const reject = vi.spyOn(eventApi, 'rejectMember')
  const { user } = renderWithProviders(null, { routes, path: `/events/${event.eventId}` })
  const cross = await screen.findByRole('button', {
    name: 'Отклонить заявку студента Алексей Смирнов',
  })
  await user.click(cross)
  const dialog = screen.getByRole('dialog', {
    name: 'Вы уверены, что хотите отклонить заявку студента?',
  })
  expect(within(dialog).getByText('Алексей Смирнов')).toBeVisible()
  await user.click(within(dialog).getByRole('button', { name: 'Нет' }))
  expect(screen.queryByRole('dialog')).toBeNull()
  expect(reject).not.toHaveBeenCalled()

  await user.click(cross)
  reject.mockRejectedValueOnce(new Error('Не удалось отклонить заявку'))
  const confirm = screen.getByRole('button', { name: 'Да, отклонить' })
  await user.click(confirm)
  expect(await within(screen.getByRole('dialog')).findByRole('alert')).toHaveTextContent(
    'Не удалось отклонить заявку',
  )
  expect(members.size).toBe(initialCount)
  await user.click(confirm)
  expect(await screen.findByText(`Участников: ${initialCount - 1}`)).toBeVisible()
  expect(screen.queryByRole('dialog')).toBeNull()
  expect(screen.queryByText('Алексей Смирнов')).toBeNull()
  expect(members.has(mockProfiles.student.userId)).toBe(false)
  expect(reject).toHaveBeenCalledTimes(2)
})

it('refreshes a stale event after a rejected join and hides the join button', async () => {
  vi.setSystemTime(new Date('2027-01-10T12:00:00Z'))
  useDemoSessionStore.getState().login('student')
  const { eventId } = mockEvents.items[0]
  const { user } = renderWithProviders(null, { routes, path: `/events/${eventId}` })
  const join = await screen.findByRole('button', { name: 'Участвую' })
  mockRejectedMembers.set(eventId, new Set([mockProfiles.student.userId]))
  await user.click(join)
  expect(await screen.findByText('Организатор отклонил вашу заявку.')).toBeVisible()
  expect(screen.queryByRole('button', { name: 'Участвую' })).toBeNull()
})

it.each([
  ['teacher', 'admin'],
  ['admin', 'admin'],
  ['student', 'teacher'],
] as const)('hides rejection for %s viewing an event by %s', async (role, owner) => {
  vi.setSystemTime(new Date('2027-01-10T12:00:00Z'))
  useDemoSessionStore.getState().login(role)
  const event = mockEvents.items[0]
  event.organizer.userId = mockProfiles[owner].userId
  renderWithProviders(null, { routes, path: `/events/${event.eventId}` })
  expect(await screen.findByText('Александр Иванов')).toBeVisible()
  if (role === 'admin')
    expect((await screen.findAllByRole('button', { name: 'Написать' }))[0]).toBeVisible()
  expect(screen.queryAllByRole('button', { name: /Отклонить заявку/ })).toHaveLength(0)
})
