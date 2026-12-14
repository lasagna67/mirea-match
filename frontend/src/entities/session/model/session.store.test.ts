import { QueryObserver } from '@tanstack/react-query'
import { notificationKeys, notificationQueries } from '@/entities/notification'
import { waitFor } from '@testing-library/react'
import { http, HttpResponse } from 'msw'
import { afterEach, beforeEach, expect, it, vi } from 'vitest'

import { authFailure, testAuthHandlers, testSession } from '@/app/mocks/handlers/auth'
import { server } from '@/app/testing/server'
import { apiClient, getCsrfToken, queryClient, registerSessionRecovery } from '@/shared/api'
import * as routing from '@/shared/api/routing'

import {
  bootstrapSession,
  loginSession,
  logoutSession,
  realSessionRecovery,
  useSessionStore,
} from './session.store'

const rotated = { ...testSession, csrfToken: 'rotated-csrf' }
const credentials = { email: testSession.account.email, password: 'test-only' }

beforeEach(() => {
  vi.spyOn(routing, 'usesMockApi').mockReturnValue(false)
})

let unregister: () => void

beforeEach(() => {
  unregister = registerSessionRecovery(realSessionRecovery)
})

afterEach(() => {
  unregister()
  useSessionStore.setState(useSessionStore.getInitialState(), true)
  queryClient.clear()
})

it('shares repeated bootstrap calls and blocks business calls until me resolves', async () => {
  let release!: () => void
  const pause = new Promise<void>((resolve) => (release = resolve))
  const me = vi.fn(async () => {
    await pause
    return HttpResponse.json(testSession)
  })
  server.use(http.get('/api/v1/me', me))

  const first = bootstrapSession()
  expect(bootstrapSession()).toBe(first)
  await expect(apiClient.get('/events')).rejects.toMatchObject({ code: 'ERR_CANCELED' })
  expect(useSessionStore.getState().status).toBe('initializing')
  release()
  await first

  expect(me).toHaveBeenCalledTimes(1)
  expect(useSessionStore.getState()).toMatchObject({
    status: 'authenticated',
    account: testSession.account,
  })
  expect(getCsrfToken()).toBe(testSession.csrfToken)
  expect(sessionStorage.length).toBe(0)
  expect(localStorage.length).toBe(0)
})

it.each([200, 401])('bootstraps with refresh returning %s after me returns 401', async (status) => {
  const refresh = vi.fn(() => (status === 200 ? HttpResponse.json(rotated) : authFailure(status)))
  server.use(
    http.get('/api/v1/me', () => authFailure(401)),
    http.post('/api/v1/auth/refresh', refresh),
  )
  await bootstrapSession()
  expect(refresh).toHaveBeenCalledTimes(1)
  expect(useSessionStore.getState().status).toBe(
    status === 200 ? 'authenticated' : 'unauthenticated',
  )
  expect(getCsrfToken()).toBe(status === 200 ? rotated.csrfToken : null)
})

it.each(['login', 'refresh'])('recovers cookies with me after %s returns 503', async (action) => {
  let hasCookie = false
  const me = vi.fn(() => (hasCookie ? HttpResponse.json(rotated) : authFailure(401)))
  const writeCookies = vi.fn(() => {
    hasCookie = true
    return authFailure(503)
  })
  server.use(
    http.get('/api/v1/me', me),
    http.post('/api/v1/auth/refresh', action === 'refresh' ? writeCookies : () => authFailure(401)),
    http.post('/api/v1/auth/login', writeCookies),
  )

  await bootstrapSession()
  if (action === 'login') {
    await loginSession(credentials)
  }

  expect(me).toHaveBeenCalledTimes(2)
  expect(writeCookies).toHaveBeenCalledTimes(1)
  expect(useSessionStore.getState().status).toBe('authenticated')
  expect(getCsrfToken()).toBe(rotated.csrfToken)
})

it('retries only me when Profile stays unavailable after refresh has rotated cookies', async () => {
  let profileStatus = 401
  const refresh = vi.fn(() => {
    profileStatus = 503
    return authFailure(503)
  })
  server.use(
    http.get('/api/v1/me', () =>
      profileStatus === 200 ? HttpResponse.json(rotated) : authFailure(profileStatus),
    ),
    http.post('/api/v1/auth/refresh', refresh),
  )

  await bootstrapSession()
  await bootstrapSession()
  expect(useSessionStore.getState().status).toBe('unavailable')
  profileStatus = 200
  await bootstrapSession()
  expect(useSessionStore.getState().status).toBe('authenticated')
  expect(refresh).toHaveBeenCalledTimes(1)
})

it('shares refresh across concurrent 401s, reuses rotation for a late 401 and never loops', async () => {
  let releaseLate!: () => void
  const late = new Promise<void>((resolve) => (releaseLate = resolve))
  let releaseRefresh!: () => void
  const rotation = new Promise<void>((resolve) => (releaseRefresh = resolve))
  let refreshed = false
  const refresh = vi.fn(async () => {
    await rotation
    refreshed = true
    return HttpResponse.json(rotated)
  })
  const read = vi.fn(async ({ request }: { request: Request }) => {
    const name = new URL(request.url).searchParams.get('name')
    if (name === 'late' && !refreshed) {
      await late
      return authFailure(401)
    }
    return refreshed && name !== 'always-401' ? HttpResponse.json({}) : authFailure(401)
  })

  server.use(
    ...testAuthHandlers(testSession).slice(0, 1),
    http.post('/api/v1/auth/refresh', refresh),
    http.get('/api/v1/events', read),
  )
  await bootstrapSession()
  const pending = ['one', 'two', 'late', 'always-401'].map((name) =>
    apiClient.get('/events', { params: { name } }),
  )
  const attempts = Promise.allSettled(pending)
  await waitFor(() => {
    expect(read).toHaveBeenCalledTimes(4)
    expect(refresh).toHaveBeenCalledTimes(1)
  })
  releaseRefresh()
  await pending[0]
  releaseLate()
  const results = await attempts

  expect(results.map(({ status }) => status)).toEqual([
    'fulfilled',
    'fulfilled',
    'fulfilled',
    'rejected',
  ])
  expect(read).toHaveBeenCalledTimes(8)
  expect(refresh).toHaveBeenCalledTimes(1)
  expect(getCsrfToken()).toBe(rotated.csrfToken)
})

it('never replays a mutation and uses rotated CSRF on subsequent requests', async () => {
  const mutation = vi.fn(({ request }: { request: Request }) =>
    request.headers.get('X-CSRF-Token') === rotated.csrfToken
      ? HttpResponse.json({})
      : authFailure(401),
  )
  server.use(
    ...testAuthHandlers(testSession).slice(0, 1),
    http.post('/api/v1/auth/refresh', () => HttpResponse.json(rotated)),
    http.post('/api/v1/events', mutation),
  )
  await bootstrapSession()
  await expect(apiClient.post('/events', {})).rejects.toMatchObject({ status: 401 })
  expect(mutation).toHaveBeenCalledTimes(1)
  await apiClient.post('/events', {})
  expect(mutation).toHaveBeenCalledTimes(2)
})

it.each([403, 429, 503])('does not refresh or log out after a business %s', async (status) => {
  const refresh = vi.fn(() => authFailure(401))
  server.use(
    ...testAuthHandlers(testSession).slice(0, 1),
    http.post('/api/v1/auth/refresh', refresh),
    http.get('/api/v1/events', () => authFailure(status)),
  )
  await bootstrapSession()
  await expect(apiClient.get('/events')).rejects.toMatchObject({ status })
  expect(refresh).not.toHaveBeenCalled()
  expect(useSessionStore.getState().status).toBe('authenticated')
})

it('retains the account when refresh and me are temporarily unavailable', async () => {
  let profileUnavailable = false
  server.use(
    http.get('/api/v1/me', () =>
      profileUnavailable ? authFailure(503) : HttpResponse.json(testSession),
    ),
    http.post('/api/v1/auth/refresh', () => authFailure(503)),
    http.get('/api/v1/events', () => authFailure(401)),
  )
  await bootstrapSession()
  profileUnavailable = true
  await expect(apiClient.get('/events')).rejects.toMatchObject({ status: 401 })
  expect(useSessionStore.getState()).toMatchObject({
    status: 'unavailable',
    account: testSession.account,
  })
})

it('ends an expired session and clears cache when refresh returns 401', async () => {
  server.use(
    ...testAuthHandlers(testSession).slice(0, 1),
    http.get('/api/v1/events', () => authFailure(401)),
    http.post('/api/v1/auth/refresh', () => authFailure(401)),
  )
  await bootstrapSession()
  queryClient.setQueryData(['account-data'], 'private')
  await expect(apiClient.get('/events')).rejects.toBeDefined()
  expect(useSessionStore.getState()).toMatchObject({ status: 'unauthenticated', account: null })
  expect(queryClient.getQueryData(['account-data'])).toBeUndefined()
  expect(getCsrfToken()).toBeNull()
})

it('skips retry after the caller aborts during refresh', async () => {
  const controller = new AbortController()
  const read = vi.fn(() => authFailure(401))
  server.use(
    ...testAuthHandlers(testSession).slice(0, 1),
    http.post('/api/v1/auth/refresh', () => {
      controller.abort()
      return HttpResponse.json(rotated)
    }),
    http.get('/api/v1/events', read),
  )
  await bootstrapSession()
  await expect(apiClient.get('/events', { signal: controller.signal })).rejects.toMatchObject({
    code: 'ERR_CANCELED',
  })
  expect(read).toHaveBeenCalledTimes(1)
})

it('cancels active requests and serializes logout behind an in-flight rotation', async () => {
  let release!: () => void
  const pause = new Promise<void>((resolve) => (release = resolve))
  const refresh = vi.fn(async () => {
    await pause
    return HttpResponse.json(rotated)
  })
  const logout = vi.fn(() => new HttpResponse(null, { status: 204 }))
  const read = vi.fn(() => authFailure(401))
  server.use(
    ...testAuthHandlers(testSession).slice(0, 1),
    http.post('/api/v1/auth/refresh', refresh),
    http.get('/api/v1/events', read),
    http.post('/api/v1/auth/logout', logout),
  )
  await bootstrapSession()
  queryClient.setQueryData(['account-data'], 'private')
  const readResult = expect(apiClient.get('/events')).rejects.toMatchObject({
    code: 'ERR_CANCELED',
  })
  await waitFor(() => expect(refresh).toHaveBeenCalledTimes(1))
  const finished = logoutSession()
  expect(logout).not.toHaveBeenCalled()
  release()
  await finished
  await readResult
  expect(logout).toHaveBeenCalledTimes(1)
  expect(read).toHaveBeenCalledTimes(1)
  expect(getCsrfToken()).toBeNull()
  expect(useSessionStore.getState()).toMatchObject({ status: 'unauthenticated', account: null })
  expect(queryClient.getQueryData(['account-data'])).toBeUndefined()
})

it.each([
  ['different account', { ...testSession.account, userId: '9a8b26ca-0755-4534-a7ca-4274fd2fbfe0' }],
  ['different role on the same account', { ...testSession.account, role: 'TEACHER' }],
] as const)(
  'clears private cache and rejects replay after refresh with a %s',
  async (_, account) => {
    const read = vi.fn(() => authFailure(401))
    server.use(
      ...testAuthHandlers(testSession).slice(0, 1),
      http.post('/api/v1/auth/refresh', () => HttpResponse.json({ ...rotated, account })),
      http.get('/api/v1/events', read),
    )
    await bootstrapSession()
    const profileKey = ['profile', 'real', testSession.account.userId]
    const catalogKey = ['catalog', testSession.account.userId, 'tags']
    queryClient.setQueryData(profileKey, 'old profile')
    queryClient.setQueryData(catalogKey, 'old catalog')
    await expect(apiClient.get('/events')).rejects.toMatchObject({ code: 'ERR_CANCELED' })
    expect(read).toHaveBeenCalledTimes(1)
    expect(useSessionStore.getState().account).toEqual(account)
    expect(getCsrfToken()).toBe(rotated.csrfToken)
    expect(queryClient.getQueryData(profileKey)).toBeUndefined()
    expect(queryClient.getQueryData(catalogKey)).toBeUndefined()
  },
)

it('retains the session on logout failure and allows retry', async () => {
  server.use(
    http.post('/api/v1/auth/logout', () => authFailure(503)),
    ...testAuthHandlers(testSession),
  )
  await bootstrapSession()
  await expect(logoutSession()).rejects.toMatchObject({ status: 503 })
  expect(useSessionStore.getState()).toMatchObject({ status: 'authenticated', loggingOut: false })
  expect(getCsrfToken()).toBe(testSession.csrfToken)

  server.use(http.post('/api/v1/auth/logout', () => new HttpResponse(null, { status: 204 })))
  await logoutSession()
  expect(useSessionStore.getState().status).toBe('unauthenticated')
})

it('reverts pending notification queries and resumes them after failed logout', async () => {
  let release!: () => void
  const pending = new Promise<void>((resolve) => (release = resolve))
  let settingsReads = 0
  let unreadReads = 0
  const setting = {
    categoryCode: 'new_event',
    title: 'Новые мероприятия',
    enabled: true,
    defaultEnabled: true,
  }
  server.use(
    http.post('/api/v1/auth/logout', () => authFailure(503)),
    ...testAuthHandlers(testSession),
    http.get('/api/v1/me/notification-settings', async () => {
      if (++settingsReads === 1) await pending
      return HttpResponse.json({ items: [setting] })
    }),
    http.get('/api/v1/notifications', async () => {
      if (++unreadReads === 1) await pending
      return HttpResponse.json({ items: [], nextCursor: null, unreadCount: 7 })
    }),
  )
  await bootstrapSession()
  const accountId = testSession.account.userId
  const settings = new QueryObserver(queryClient, notificationQueries.settings(null, accountId))
  const unread = new QueryObserver(queryClient, notificationQueries.unreadCount(accountId))
  const stopSettings = settings.subscribe(() => undefined)
  const stopUnread = unread.subscribe(() => undefined)
  try {
    await waitFor(() => {
      expect(settingsReads).toBe(1)
      expect(unreadReads).toBe(1)
    })
    await expect(logoutSession()).rejects.toMatchObject({ status: 503 })
    expect(useSessionStore.getState()).toMatchObject({
      status: 'authenticated',
      account: testSession.account,
      loggingOut: false,
    })
    await waitFor(() => {
      expect(settings.getCurrentResult().data?.items).toEqual([setting])
      expect(unread.getCurrentResult().data).toBe(7)
    })
    expect(settings.getCurrentResult().error).toBeNull()
    expect(unread.getCurrentResult().error).toBeNull()
    expect(settingsReads).toBe(2)
    expect(unreadReads).toBe(2)
    expect(
      queryClient.getQueryData(notificationKeys.settings(null, 'another-account')),
    ).toBeUndefined()
  } finally {
    stopSettings()
    stopUnread()
    release()
  }
})

it('cancels a pending user query and drops its cache on successful logout', async () => {
  let release!: () => void
  const pause = new Promise<void>((resolve) => (release = resolve))
  const read = vi.fn(async () => {
    await pause
    return HttpResponse.json({ private: 'old account' })
  })
  server.use(...testAuthHandlers(testSession), http.get('/api/v1/me/profile', read))

  await bootstrapSession()
  const key = ['profile', 'real', testSession.account.userId]
  const result = queryClient
    .fetchQuery({
      queryKey: key,
      queryFn: async ({ signal }) => (await apiClient.get('/me/profile', { signal })).data,
    })
    .catch((error: unknown) => error)
  await waitFor(() => expect(read).toHaveBeenCalledTimes(1))

  try {
    await logoutSession()
    expect(await result).toBeInstanceOf(Error)
  } finally {
    release()
  }
  expect(queryClient.getQueryState(key)).toBeUndefined()
})

it('recovers current CSRF if logout fails after a concurrent rotation', async () => {
  let release!: () => void
  const pause = new Promise<void>((resolve) => (release = resolve))
  let activeSession = testSession
  const refresh = vi.fn(async () => {
    await pause
    activeSession = rotated
    return HttpResponse.json(rotated)
  })
  server.use(
    http.get('/api/v1/me', () => HttpResponse.json(activeSession)),
    http.get('/api/v1/events', () => authFailure(401)),
    http.post('/api/v1/auth/refresh', refresh),
    http.post('/api/v1/auth/logout', () => authFailure(503)),
  )

  await bootstrapSession()
  const read = expect(apiClient.get('/events')).rejects.toMatchObject({ code: 'ERR_CANCELED' })
  await waitFor(() => expect(refresh).toHaveBeenCalledTimes(1))
  const logout = expect(logoutSession()).rejects.toMatchObject({ status: 503 })
  release()

  await logout
  await read
  expect(useSessionStore.getState()).toMatchObject({ status: 'authenticated', loggingOut: false })
  expect(getCsrfToken()).toBe(rotated.csrfToken)
})
