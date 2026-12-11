import { http } from 'msw'
import { expect, it, vi } from 'vitest'

import { server } from '@/app/testing/server'
import { eventApi } from '@/entities/event'
import { matchApi } from '@/entities/match'
import { profileApi } from '@/entities/profile'

import { apiClient } from './client'
import { setCsrfToken } from './csrf'

it('adds CSRF to a mutating API request and omits it on reads', async () => {
  setCsrfToken('test-token')
  const capture = vi.fn()
  server.use(
    http.get('/api/v1/events', ({ request }) =>
      capture('GET', request.headers.get('X-CSRF-Token')),
    ),
    http.put('/api/v1/me/swipes/demo-anna', ({ request }) =>
      capture('PUT', request.headers.get('X-CSRF-Token')),
    ),
  )
  await eventApi.getList()
  await matchApi.swipe('demo-anna', { decision: 'DISLIKE' })
  expect(capture.mock.calls).toEqual([
    ['GET', null],
    ['PUT', 'test-token'],
  ])
})

it('normalizes the missing demo role response as 401', async () => {
  await expect(apiClient.get('/me/profile')).rejects.toMatchObject({
    status: 401,
    code: 'UNAUTHENTICATED',
  })
})

it('rejects event creation by students as 403', async () => {
  await expect(
    eventApi.create({ title: 'Встреча', description: 'Описание', date: '2099-01-01' }, 'student'),
  ).rejects.toMatchObject({ status: 403, code: 'FORBIDDEN' })
})

it('keeps the first decision when a contradictory swipe returns 409', async () => {
  await matchApi.swipe('demo-anna', { decision: 'DISLIKE' })
  await expect(matchApi.swipe('demo-anna', { decision: 'LIKE' })).rejects.toMatchObject({
    status: 409,
    code: 'CONFLICT',
  })
})

it('returns a 422 when an incomplete profile is sent to the API', async () => {
  await expect(
    profileApi.updateOwn('student', {
      bio: '',
      photos: [],
      interests: [],
      skills: [],
      goals: [],
      telegram: '',
      github: '',
    }),
  ).rejects.toMatchObject({ status: 422, code: 'VALIDATION_FAILED' })
})
