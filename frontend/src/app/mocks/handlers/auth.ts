import { http, HttpResponse } from 'msw'

import type { components } from '@/shared/api'

export function authFailure(status: number) {
  return HttpResponse.json(
    { error: { code: 'TEST_AUTH_ERROR', message: 'Test auth error', requestId: 'test-auth' } },
    { status },
  )
}

type SessionInfo = components['schemas']['SessionInfo']

export const testSession: SessionInfo = {
  account: {
    userId: 'd48b72dd-f191-4d2a-abb8-13213955e996',
    email: 'account@example.test',
    role: 'STUDENT',
    profileState: 'COMPLETE',
  },
  csrfToken: 'test-csrf',
  accessExpiresIn: 900,
}

// Opt-in fixtures for real-mode tests. The demo app uses its separate demo session.
export function testAuthHandlers(initialSession?: SessionInfo) {
  let session = initialSession

  return [
    http.get('/api/v1/me', () => (session ? HttpResponse.json(session) : authFailure(401))),
    http.post('/api/v1/auth/login', async ({ request }) => {
      const credentials: unknown = await request.json().catch(() => null)
      if (
        !credentials ||
        typeof credentials !== 'object' ||
        !('email' in credentials) ||
        !('password' in credentials) ||
        typeof credentials.email !== 'string' ||
        typeof credentials.password !== 'string' ||
        Object.keys(credentials).length !== 2
      ) {
        return authFailure(400)
      }
      if (credentials.email !== testSession.account.email || credentials.password !== 'test-only') {
        return authFailure(401)
      }
      session = testSession
      return HttpResponse.json(session)
    }),
    http.post('/api/v1/auth/refresh', () => {
      if (!session) {
        return authFailure(401)
      }
      session = { ...session, csrfToken: 'test-csrf-rotated' }
      return HttpResponse.json(session)
    }),
    http.post('/api/v1/auth/logout', () => {
      session = undefined
      return new HttpResponse(null, { status: 204 })
    }),
    http.get('/api/v1/chats', () => HttpResponse.json({ items: [], nextCursor: null })),
    http.get('/api/v1/discovery', () => HttpResponse.json({ items: [], nextCursor: null })),
    http.get('/api/v1/matches', () => HttpResponse.json({ items: [], nextCursor: null })),
    http.get('/api/v1/me/incoming-likes', () => HttpResponse.json({ items: [], nextCursor: null })),
  ]
}
