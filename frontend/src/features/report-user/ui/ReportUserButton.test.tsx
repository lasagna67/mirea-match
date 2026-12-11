import { screen } from '@testing-library/react'
import { http } from 'msw'
import { expect, it, vi } from 'vitest'

import { renderWithProviders } from '@/app/testing/render-with-providers'
import { server } from '@/app/testing/server'
import { useDemoSessionStore } from '@/entities/session'

import { ReportUserButton } from './ReportUserButton'

it('requires a reason and reports a candidate with a trimmed description', async () => {
  useDemoSessionStore.getState().login('student')
  const capture = vi.fn()
  server.use(
    http.post('/api/v1/reports', async ({ request }) => {
      capture(request.headers.get('X-Demo-Role'), await request.clone().json())
    }),
  )

  const { user } = renderWithProviders(<ReportUserButton targetUserId="demo-anna" />)
  await user.click(screen.getByRole('button', { name: 'Пожаловаться на пользователя' }))
  expect(screen.getByRole('dialog', { name: 'Жалоба на пользователя' })).toBeVisible()
  const submit = screen.getByRole('button', { name: 'Отправить жалобу' })
  expect(submit).toBeDisabled()
  await user.click(screen.getByRole('radio', { name: 'Спам' }))
  await user.type(screen.getByLabelText('Дополнительное описание'), '  Повторяющаяся реклама  ')
  await user.click(submit)

  expect(await screen.findByRole('heading', { name: 'Жалоба отправлена' })).toBeVisible()
  expect(capture).toHaveBeenCalledExactlyOnceWith('student', {
    targetUserId: 'demo-anna',
    reasonCode: 'spam',
    description: 'Повторяющаяся реклама',
  })
})
