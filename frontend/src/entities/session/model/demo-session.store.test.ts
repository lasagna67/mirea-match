import { expect, it } from 'vitest'

import { getDemoHomePath, useDemoSessionStore } from './demo-session.store'

it('persists login and clears the role on logout', () => {
  const { login, logout } = useDemoSessionStore.getState()
  login('teacher')
  expect(sessionStorage.getItem('matcher-demo-session')).toContain('"role":"teacher"')
  logout()
  expect(sessionStorage.getItem('matcher-demo-session')).toContain('"role":null')
})

it.each([
  ['student', '/search'],
  ['teacher', '/events'],
  ['admin', '/events'],
] as const)('selects the home page for %s', (role, path) =>
  expect(getDemoHomePath(role)).toBe(path),
)
