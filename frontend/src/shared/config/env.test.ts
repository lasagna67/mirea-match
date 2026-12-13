import { expect, it, vi } from 'vitest'

import { resolveApiMode } from './env'

it.each([
  ['mock', 'mock'],
  ['hybrid', 'hybrid'],
  ['real', 'real'],
  ['invalid', 'mock'],
  ['', 'mock'],
  [undefined, 'mock'],
])('resolves %s to %s in development', (configured, expected) => {
  expect(resolveApiMode(true, configured)).toBe(expected)
})

it.each(['mock', 'hybrid', 'real', undefined])(
  'uses real HTTP in production with %s configured',
  (configured) => {
    expect(resolveApiMode(false, configured)).toBe('real')
  },
)

it('blocks mock startup and demo session login or hydration in production', async () => {
  sessionStorage.setItem('matcher-demo-session', JSON.stringify({ state: { role: 'admin' } }))
  vi.stubEnv('DEV', false)
  vi.stubEnv('PROD', true)
  vi.stubEnv('VITE_API_MODE', 'mock')
  vi.resetModules()

  try {
    const { env } = await import('./env')
    const { enableMocking } = await import('@/app/mocks/enable-mocking')
    const { useDemoSessionStore } = await import('@/entities/session')
    expect(env.apiMode).toBe('real')
    expect(env.enableMocks).toBe(false)
    // Starting the browser worker in jsdom would reject.
    await expect(enableMocking()).resolves.toBeUndefined()
    useDemoSessionStore.getState().login('admin')
    expect(useDemoSessionStore.getState().role).toBeNull()
  } finally {
    vi.unstubAllEnvs()
    vi.resetModules()
  }
})
