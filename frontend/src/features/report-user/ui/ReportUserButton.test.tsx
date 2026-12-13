import { screen } from '@testing-library/react'
import { http } from 'msw'
import { expect, it, vi } from 'vitest'

import { renderWithProviders } from '@/app/testing/render-with-providers'
import { server } from '@/app/testing/server'
import { reportApi } from '@/entities/report'
import type { CreateReport } from '@/entities/report'
import { apiClient } from '@/shared/api'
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

  const { user } = renderWithProviders(
    <ReportUserButton targetUserId="c3c60240-64a8-56df-bedd-f255e8d95141" />,
  )
  await user.click(screen.getByRole('button', { name: 'Пожаловаться на пользователя' }))
  expect(screen.getByRole('dialog', { name: 'Жалоба на пользователя' })).toBeVisible()
  const submit = screen.getByRole('button', { name: 'Отправить жалобу' })
  expect(submit).toBeDisabled()
  await user.click(screen.getByRole('radio', { name: 'Спам' }))
  await user.type(screen.getByLabelText('Дополнительное описание'), '  Повторяющаяся реклама  ')
  await user.click(submit)

  expect(await screen.findByRole('heading', { name: 'Жалоба отправлена' })).toBeVisible()
  expect(capture).toHaveBeenCalledExactlyOnceWith('student', {
    targetUserId: 'c3c60240-64a8-56df-bedd-f255e8d95141',
    reasonCode: 'spam',
    description: 'Повторяющаяся реклама',
  })
})

it('matches the server limit and accepts the current moderation reason codes', async () => {
  const base: CreateReport = {
    targetUserId: 'c3c60240-64a8-56df-bedd-f255e8d95141',
    reasonCode: 'fake_profile',
  }

  await expect(
    reportApi.create('student', { ...base, description: '🙂'.repeat(1001) }),
  ).rejects.toMatchObject({
    status: 422,
  })
  await expect(
    apiClient.post(
      '/reports',
      { ...base, reasonCode: 'harassment' },
      {
        headers: { 'X-Demo-Role': 'student' },
      },
    ),
  ).rejects.toMatchObject({
    status: 422,
  })
  await expect(
    reportApi.create('student', { ...base, description: '🙂'.repeat(1000) }),
  ).resolves.toMatchObject({
    status: 'OPEN',
  })
})

it('returns Retry-After after five attempts in the mock window', async () => {
  const request: CreateReport = {
    targetUserId: 'c3c60240-64a8-56df-bedd-f255e8d95141',
    reasonCode: 'spam',
  }
  const receipts = await Promise.all(
    Array.from({ length: 5 }, () => reportApi.create('student', request)),
  )
  expect(receipts.every(({ status }) => status === 'OPEN')).toBe(true)
  await expect(reportApi.create('student', request)).rejects.toMatchObject({
    status: 429,
    retryAfter: expect.stringMatching(/^\d+$/),
  })
})
