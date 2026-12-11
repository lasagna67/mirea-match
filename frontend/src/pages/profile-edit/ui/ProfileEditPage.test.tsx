import { screen } from '@testing-library/react'
import { http } from 'msw'
import { expect, it, vi } from 'vitest'

import { mockProfiles } from '@/app/mocks/data/profiles'
import { routes } from '@/app/router/routes'
import { renderWithProviders } from '@/app/testing/render-with-providers'
import { server } from '@/app/testing/server'
import { useDemoSessionStore } from '@/entities/session'

it('validates required fields and saves the trimmed profile through PATCH', async () => {
  useDemoSessionStore.getState().login('student')
  const capture = vi.fn()
  server.use(
    http.patch('/api/v1/me/profile', async ({ request }) => {
      capture(request.headers.get('X-Demo-Role'), await request.clone().json())
    }),
  )
  const original = mockProfiles.student
  const { user, router } = renderWithProviders(null, { routes, path: '/profile/edit' })
  const bio = await screen.findByRole('textbox', { name: 'О себе' })
  const save = screen.getByRole('button', { name: 'Сохранить изменения' })

  await user.clear(bio)
  await user.type(bio, '   ')
  expect(save).toBeDisabled()

  await user.type(bio, 'Ищу команду для проекта.  ')
  await user.click(save)
  expect(await screen.findByRole('heading', { name: 'Мой профиль', level: 1 })).toBeVisible()
  expect(await screen.findByText('Ищу команду для проекта.')).toBeVisible()
  expect(router.state.location.pathname).toBe('/profile')
  expect(capture).toHaveBeenCalledExactlyOnceWith('student', {
    bio: 'Ищу команду для проекта.',
    photos: original.photos,
    interests: original.interests,
    skills: original.skills,
    goals: original.goals,
    telegram: original.telegram,
    github: original.github,
  })
})
