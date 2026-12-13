import { useDemoSessionStore } from '@/entities/session'

import { http, HttpResponse } from 'msw'
import { expect, it, vi } from 'vitest'

import { server } from '@/app/testing/server'
import { eventApi } from '@/entities/event'
import { matchApi } from '@/entities/match'

import { env } from '@/shared/config/env'

import * as routing from './routing'

import { apiClient } from './client'
import { setCsrfToken } from './csrf'

it('adds CSRF to a mutating API request and omits it on reads', async () => {
  useDemoSessionStore.getState().login('student')
  setCsrfToken('test-token')
  const capture = vi.fn()
  server.use(
    http.get('/api/v1/events', ({ request }) =>
      capture('GET', request.headers.get('X-CSRF-Token')),
    ),
    http.put('/api/v1/me/swipes/c3c60240-64a8-56df-bedd-f255e8d95141', ({ request }) =>
      capture('PUT', request.headers.get('X-CSRF-Token')),
    ),
  )
  await eventApi.getList()
  await matchApi.swipe('c3c60240-64a8-56df-bedd-f255e8d95141', { decision: 'DISLIKE' })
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
    eventApi.create(
      { title: 'Встреча', description: 'Описание', date: '2099-01-01', isTag: false },
      'student',
    ),
  ).rejects.toMatchObject({ status: 403, code: 'FORBIDDEN' })
})

it('keeps the first decision when a contradictory swipe returns 409', async () => {
  useDemoSessionStore.getState().login('student')
  await matchApi.swipe('c3c60240-64a8-56df-bedd-f255e8d95141', { decision: 'DISLIKE' })
  await expect(
    matchApi.swipe('c3c60240-64a8-56df-bedd-f255e8d95141', { decision: 'LIKE' }),
  ).rejects.toMatchObject({
    status: 409,
    code: 'CONFLICT',
  })
})

it('returns 422 for a profile replacement missing the required gender', async () => {
  await expect(
    apiClient.put(
      '/me/profile',
      { bio: '', tagIds: [], goalIds: [] },
      {
        headers: { 'X-Demo-Role': 'student' },
      },
    ),
  ).rejects.toMatchObject({ status: 422, code: 'VALIDATION_FAILED' })
})

it('uses the same-origin API base and sends requests with cookie credentials', async () => {
  expect(apiClient.defaults.baseURL).toBe('/api/v1')

  await apiClient.get('/events', {
    async adapter(config) {
      expect(config.withCredentials).toBe(true)
      return { data: {}, status: 200, statusText: 'OK', headers: {}, config }
    },
  })
})

it('serializes OpenAPI array filters as repeated query parameters', async () => {
  const tagId = ['cbd8e3dc-22a3-4f48-a0b5-d35b8b8dfc92', 'cbd8e3dc-22a3-4f48-a0b5-d35b8b8dfc93']
  const capture = vi.fn()
  server.use(
    http.get('/api/v1/events', ({ request }) => {
      const params = new URL(request.url).searchParams
      capture(params.getAll('tagId'), params.has('tagId[]'))
    }),
  )

  await eventApi.getList({ tagId })

  expect(capture).toHaveBeenCalledExactlyOnceWith(tagId, false)
})

it('excludes auth mutations from the CSRF header', async () => {
  setCsrfToken('test-token')
  const capture = vi.fn()
  server.use(
    http.post('/api/v1/auth/:action', ({ request }) => {
      capture(request.headers.get('X-CSRF-Token'))
      return new HttpResponse(null, { status: 204 })
    }),
  )

  await Promise.all(
    ['login', 'logout', 'refresh'].map((action) => apiClient.post(`/auth/${action}`)),
  )

  expect(capture.mock.calls).toEqual([[null], [null], [null]])
})

it('preserves Axios cancellation for AbortSignal consumers', async () => {
  const controller = new AbortController()
  controller.abort()

  await expect(eventApi.getList({}, controller.signal)).rejects.toMatchObject({
    code: 'ERR_CANCELED',
  })
})

it.each(['real', 'hybrid'] as const)(
  'strips demo identity on a real request in %s mode',
  async (mode) => {
    const useMock = routing.usesMockApi
    vi.spyOn(routing, 'usesMockApi').mockImplementation((url, method) =>
      useMock(url, method, mode, [{ method: 'POST', path: /^\/api\/v1\/events$/ }]),
    )
    expect(env.apiMode).toBe('mock')

    const capture = vi.fn()
    server.use(
      http.post('/api/v1/events', ({ request }) => {
        capture(request.headers.get('X-Demo-Role'))
        return HttpResponse.json({})
      }),
    )

    await apiClient.post('/events', {}, { headers: { 'x-demo-role': 'admin' } })

    expect(capture).toHaveBeenCalledExactlyOnceWith(null)
  },
)

it('accepts a partial event update and preserves omitted fields', async () => {
  const event = await eventApi.create(
    { title: 'Встреча', description: 'Описание', date: '2099-01-01', isTag: false },
    'admin',
  )

  await expect(
    eventApi.update(event.eventId, { title: 'Новое название' }, 'admin'),
  ).resolves.toMatchObject({
    title: 'Новое название',
    description: event.description,
    date: event.date,
  })
})
