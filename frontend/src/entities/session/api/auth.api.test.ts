import { http, HttpResponse } from 'msw'
import { expect, it, vi } from 'vitest'

import { authFailure, testAuthHandlers, testSession } from '@/app/mocks/handlers/auth'
import { server } from '@/app/testing/server'
import { apiClient, setCsrfToken } from '@/shared/api'

import { authApi } from './auth.api'

it('uses the cookie auth contract for login, me, refresh and logout', async () => {
  server.use(...testAuthHandlers())
  await expect(authApi.me()).rejects.toMatchObject({ status: 401 })
  await expect(
    authApi.login({ email: testSession.account.email, password: 'bad-password' }),
  ).rejects.toMatchObject({ status: 401 })
  await expect(
    authApi.login({ email: testSession.account.email, password: 'test-only' }),
  ).resolves.toEqual(testSession)
  await expect(authApi.me()).resolves.toEqual(testSession)
  await expect(authApi.refresh()).resolves.toMatchObject({ csrfToken: 'test-csrf-rotated' })
  await authApi.logout()
  await expect(authApi.me()).rejects.toMatchObject({ status: 401 })
})

it('passes AbortSignal to me', async () => {
  const request = vi.fn(() => HttpResponse.json(testSession))
  server.use(http.get('/api/v1/me', request))
  const controller = new AbortController()
  controller.abort()
  await expect(authApi.me(controller.signal)).rejects.toMatchObject({ code: 'ERR_CANCELED' })
  expect(request).not.toHaveBeenCalled()
})

it('rejects login bodies outside the contract before creating a session', async () => {
  server.use(...testAuthHandlers())
  await expect(
    apiClient.post('/auth/login', {
      email: testSession.account.email,
      password: 'test-only',
      role: 'ADMIN',
    }),
  ).rejects.toMatchObject({ status: 400 })
  await expect(authApi.me()).rejects.toMatchObject({ status: 401 })
})

it('leaves auth POSTs to browser Origin and omits authorization and CSRF', async () => {
  setCsrfToken('session-csrf')
  const capture = vi.fn()
  server.use(
    http.post('/api/v1/auth/refresh', async ({ request }) => {
      capture(
        await request.text(),
        request.headers.get('Authorization'),
        request.headers.get('X-CSRF-Token'),
      )
      return authFailure(429)
    }),
  )

  await expect(authApi.refresh()).rejects.toMatchObject({ status: 429 })
  expect(capture).toHaveBeenCalledExactlyOnceWith('', null, null)
})

it.each(['STUDENT', 'TEACHER', 'ADMIN'] as const)(
  'normalizes Gateway roles for %s in login, me and refresh',
  async (role) => {
    const response = {
      ...testSession,
      account: {
        userId: testSession.account.userId,
        email: testSession.account.email,
        profileState: testSession.account.profileState,
        roles: [role],
      },
    }
    server.use(
      http.post('/api/v1/auth/login', () => HttpResponse.json(response)),
      http.get('/api/v1/me', () => HttpResponse.json(response)),
      http.post('/api/v1/auth/refresh', () => HttpResponse.json(response)),
    )
    const expected = { ...testSession, account: { ...testSession.account, role } }
    await expect(
      authApi.login({ email: response.account.email, password: 'test-only' }),
    ).resolves.toEqual(expected)
    await expect(authApi.me()).resolves.toEqual(expected)
    await expect(authApi.refresh()).resolves.toEqual(expected)
  },
)

it.each([{ roles: [] }, { roles: ['STUDENT', 'ADMIN'] }, { roles: ['UNKNOWN'] }])(
  'rejects missing, ambiguous or unknown Gateway roles: $roles',
  async ({ roles }) => {
    server.use(
      http.post('/api/v1/auth/login', () =>
        HttpResponse.json({
          ...testSession,
          account: {
            userId: testSession.account.userId,
            email: testSession.account.email,
            profileState: 'COMPLETE',
            roles,
          },
        }),
      ),
    )
    await expect(
      authApi.login({ email: testSession.account.email, password: 'test-only' }),
    ).rejects.toThrow('Некорректная роль в ответе сервера')
  },
)
