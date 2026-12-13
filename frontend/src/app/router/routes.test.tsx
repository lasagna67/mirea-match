import { screen, within } from '@testing-library/react'
import { expect, it, vi } from 'vitest'

import { useDemoSessionStore } from '@/entities/session'

import { renderWithProviders } from '../testing/render-with-providers'
import { routes } from './routes'

it('redirects an anonymous visitor from search to login', async () => {
  renderWithProviders(null, { routes, path: '/search' })

  expect(await screen.findByRole('heading', { name: 'Вход через МИРЭА' })).toBeVisible()
})

it('signs in as a demo student and signs out from settings', async () => {
  vi.spyOn(window, 'confirm').mockReturnValue(true)
  const { user, router } = renderWithProviders(null, { routes, path: '/login' })

  await user.selectOptions(await screen.findByLabelText('Демоаккаунт'), 'student')
  await user.click(screen.getByRole('button', { name: 'Войти через МИРЭА' }))
  expect(await screen.findByRole('group', { name: 'Режим поиска' })).toBeVisible()
  expect(router.state.location.pathname).toBe('/search')

  const navigation = screen.getByRole('navigation', { name: 'Основная навигация' })
  expect(
    within(navigation)
      .getAllByRole('link')
      .map((link) => link.getAttribute('href')),
  ).toEqual(['/matches', '/chats', '/search?mode=FRIENDS', '/events', '/profile'])
  await user.click(within(navigation).getByRole('link', { name: 'Профиль' }))
  await user.click(await screen.findByRole('link', { name: 'Настройки' }))
  await user.click(await screen.findByRole('button', { name: 'Выйти из аккаунта' }))
  expect(await screen.findByRole('heading', { name: 'Вход через МИРЭА' })).toBeVisible()
  expect(useDemoSessionStore.getState().role).toBeNull()
})

it('restores a demo student session from storage for protected search', async () => {
  sessionStorage.setItem(
    'matcher-demo-session',
    JSON.stringify({ state: { role: 'student' }, version: 0 }),
  )
  await useDemoSessionStore.persist.rehydrate()

  renderWithProviders(null, { routes, path: '/search' })
  expect(await screen.findByRole('group', { name: 'Режим поиска' })).toBeVisible()
})
