import { expect, test } from '@playwright/test'

import type { Page, Response } from '@playwright/test'

const password = 'DevMatch2026!'
const api = (path: string) => (response: Response) =>
  new URL(response.url()).pathname === `/api/v1${path}`

async function login(page: Page, name: string) {
  if (!page.url().endsWith('/login')) await page.goto('/login')
  await expect(page.getByLabel('Демоаккаунт')).toHaveCount(0)
  await page.getByLabel('Университетская почта').fill(`${name}@dev.mirea.test`)
  await page.getByLabel('Пароль', { exact: true }).fill(password)
  const response = page.waitForResponse(api('/auth/login'))
  await page.getByRole('button', { name: 'Войти через МИРЭА' }).click()
  const result = await response
  expect(result.status()).toBe(200)
  expect(await result.request().headerValue('origin')).toBe('http://localhost:5173')
  expect(await result.request().headerValue('x-demo-role')).toBeNull()
  return result.json()
}

async function logout(page: Page) {
  await page.getByRole('link', { name: /^Профиль$/ }).click()
  await page.getByRole('link', { name: /^Настройки$/ }).click()
  const response = page.waitForResponse(api('/auth/logout'))
  await page.getByRole('button', { name: 'Выйти из аккаунта' }).click()
  expect((await response).status()).toBe(204)
  await expect(page).toHaveURL(/\/login$/)
}

test.beforeEach(async ({ request }) => {
  expect((await request.get('http://127.0.0.1:8080/ready')).status()).toBe(200)
})

for (const [name, role, suffix, home, fullName] of [
  ['student1', 'STUDENT', '1', 'search', 'Анна Смирнова'],
  ['teacher', 'TEACHER', '6', 'events', 'Елена Морозова'],
  ['admin', 'ADMIN', '7', 'events', 'Алексей Орлов'],
]) {
  test(`logs in ${role} with secure cookies and valid CSRF`, async ({ page, context }) => {
    const info = await login(page, name)
    expect(info.account.userId).toBe(`de000000-0000-4000-8000-00000000000${suffix}`)
    expect(info.account.roles ?? [info.account.role]).toEqual([role])
    expect(info.account.profileState).toBe('COMPLETE')
    expect(info.csrfToken).toEqual(expect.stringMatching(/.+/))
    await expect(page).toHaveURL(new RegExp(`/${home}$`))
    expect(
      await page.evaluate(() => navigator.serviceWorker.getRegistrations().then((r) => r.length)),
    ).toBe(0)
    const cookies = await context.cookies()
    for (const [name, path] of [
      ['matcher_session', '/api/v1'],
      ['matcher_refresh', '/api/v1/auth'],
    ]) {
      expect(cookies).toContainEqual(
        expect.objectContaining({ name, path, secure: true, httpOnly: true, sameSite: 'Lax' }),
      )
    }
    expect(await page.evaluate(() => document.cookie)).not.toContain('matcher_')
    expect(await page.evaluate(() => JSON.stringify([localStorage, sessionStorage]))).not.toContain(
      info.csrfToken,
    )
    const statuses = await page.evaluate(async (token: string) => {
      const results = []
      for (const csrf of [undefined, 'invalid-csrf-token', token]) {
        const response = await fetch('/api/v1/me/profile', {
          method: 'PATCH',
          headers: {
            'Content-Type': 'application/json',
            ...(csrf ? { 'X-CSRF-Token': csrf } : {}),
          },
          // Invalid data must never change the seeded profile, even with valid CSRF.
          body: JSON.stringify({ bio: 42 }),
        })
        results.push(response.status)
      }
      return results
    }, info.csrfToken)
    expect(statuses).toEqual([403, 403, 400])
    await page.goto('/profile')
    await expect(page.getByRole('heading', { name: fullName })).toBeVisible()
    await logout(page)
    expect(
      (await context.cookies()).filter((cookie) => cookie.name.startsWith('matcher_')),
    ).toHaveLength(0)
  })
}

test('reloads and refreshes after the access cookie expires, then logs out', async ({
  page,
  context,
}) => {
  const info = await login(page, 'student1')
  await expect(page).toHaveURL(/\/search$/)
  const original = (await context.cookies()).filter((cookie) => cookie.name.startsWith('matcher_'))
  const me = page.waitForResponse(api('/me'))
  await page.reload()
  expect((await me).status()).toBe(200)
  await expect(page).toHaveURL(/\/search$/)

  await context.addCookies(
    original
      .filter((cookie) => cookie.name === 'matcher_session')
      .map((cookie) => ({ ...cookie, expires: 1 })),
  )
  const expiredAccess = page.waitForResponse(
    (response) => api('/me')(response) && response.status() === 401,
  )
  const refresh = page.waitForResponse(api('/auth/refresh'))
  await page.reload()
  expect((await expiredAccess).status()).toBe(401)
  const refreshed = await refresh
  expect(refreshed.status()).toBe(200)
  const rotated = await refreshed.json()
  expect(rotated.account).toEqual(info.account)
  expect(rotated.csrfToken).not.toBe(info.csrfToken)
  await expect(page).toHaveURL(/\/search$/)
  const cookies = await context.cookies()
  for (const previous of original) {
    const current = cookies.find(({ name }) => name === previous.name)
    expect(current).toBeDefined()
    expect(current!.value).not.toBe(previous.value)
  }
  await logout(page)
  expect((await context.request.get('/api/v1/me')).status()).toBe(401)
  await page.goto('/profile')
  await expect(page).toHaveURL(/\/login$/)
})

for (const [name, canCreate, canModerate] of [
  ['student1', false, false],
  ['teacher', true, false],
  ['admin', true, true],
] as const) {
  test(`enforces role guards for ${name}`, async ({ page }) => {
    await login(page, name)
    await expect(page).not.toHaveURL(/\/login$/)
    await page.goto('/events/create')
    await expect(
      page.getByRole('heading', { name: canCreate ? 'Новое мероприятие' : 'Доступ запрещён' }),
    ).toBeVisible()
    await page.goto('/reports')
    await expect(
      page.getByRole('heading', { name: canModerate ? 'Модерация жалоб' : 'Доступ запрещён' }),
    ).toBeVisible()
    await logout(page)
  })
}

test('protects private routes without a session', async ({ page }) => {
  for (const path of ['/search', '/profile', '/chats', '/events/create', '/reports']) {
    await page.goto(path)
    await expect(page).toHaveURL(/\/login$/)
    await expect(page.getByRole('button', { name: 'Войти через МИРЭА' })).toBeVisible()
  }
})

test('keeps student5 on onboarding without changing the incomplete profile', async ({
  page,
  context,
}) => {
  const writes: string[] = []
  page.on('request', (request) => {
    if (
      new URL(request.url()).pathname.startsWith('/api/v1/me/profile') &&
      request.method() !== 'GET'
    )
      writes.push(request.method())
  })
  const info = await login(page, 'student5')
  expect(info.account.profileState).toBe('INCOMPLETE')
  await expect(page).toHaveURL(/\/onboarding$/)
  const before = await (await context.request.get('/api/v1/me/profile')).json()
  expect(before.state).toBe('INCOMPLETE')
  expect(before.photos).toEqual([])
  for (const path of ['/search', '/chats']) {
    await page.goto(path)
    await expect(page).toHaveURL(/\/onboarding$/)
  }
  const me = page.waitForResponse(api('/me'))
  await page.reload()
  expect((await (await me).json()).account.profileState).toBe('INCOMPLETE')
  await expect(page).toHaveURL(/\/onboarding$/)
  expect(await (await context.request.get('/api/v1/me/profile')).json()).toEqual(before)
  await page.getByRole('link', { name: /^Профиль$/ }).click()
  await expect(page).toHaveURL(/\/profile$/)
  await expect(page.getByRole('link', { name: /^Настройки$/ })).toBeVisible()
  expect(writes).toEqual([])
  await logout(page)
})

test('isolates cached profiles when switching accounts without reloading', async ({ page }) => {
  await login(page, 'student1')
  await expect(page).toHaveURL(/\/search$/)
  await page.getByRole('link', { name: /^Профиль$/ }).click()
  await expect(page.getByRole('heading', { name: 'Анна Смирнова' })).toBeVisible()
  await expect(page.getByText(/^Go$/)).toBeVisible()
  await logout(page)
  // The runtime and QueryClient survive logout/login; a new document would mask stale cache.
  const document = await page.evaluate(() => performance.timeOrigin)
  await login(page, 'student2')
  await expect(page).toHaveURL(/\/search$/)
  await page.getByRole('link', { name: /^Профиль$/ }).click()
  await expect(page.getByRole('heading', { name: 'Мария Соколова' })).toBeVisible()
  await expect(page.getByText(/^TypeScript$/)).toBeVisible()
  await expect(page.getByRole('heading', { name: 'Анна Смирнова' })).toHaveCount(0)
  await expect(page.getByText(/^Go$/)).toHaveCount(0)
  expect(await page.evaluate(() => performance.timeOrigin)).toBe(document)
  await logout(page)
})

test('rejects invalid credentials without creating a session', async ({ page, context }) => {
  await page.goto('/login')
  await page.getByLabel('Университетская почта').fill('student1@dev.mirea.test')
  await page.getByLabel('Пароль', { exact: true }).fill('incorrect-dev-password')
  const response = page.waitForResponse(api('/auth/login'))
  await page.getByRole('button', { name: 'Войти через МИРЭА' }).click()
  expect((await response).status()).toBe(401)
  await expect(page.getByRole('alert')).toHaveText('Неверный email или пароль.')
  await expect(page).toHaveURL(/\/login$/)
  expect(
    (await context.cookies()).filter((cookie) => cookie.name.startsWith('matcher_')),
  ).toHaveLength(0)
})

test('returns to login after both browser session cookies expire', async ({ page, context }) => {
  await login(page, 'student1')
  await expect(page).toHaveURL(/\/search$/)
  await context.addCookies(
    (await context.cookies())
      .filter((cookie) => cookie.name.startsWith('matcher_'))
      .map((cookie) => ({ ...cookie, expires: 1 })),
  )
  const me = page.waitForResponse(api('/me'))
  const refresh = page.waitForResponse(api('/auth/refresh'))
  await page.reload()
  expect((await me).status()).toBe(401)
  expect((await refresh).status()).toBe(401)
  await expect(page).toHaveURL(/\/login$/)
  await expect(page.getByRole('heading', { name: 'Анна Смирнова' })).toHaveCount(0)
})

test('rejects a session revoked through the real logout endpoint', async ({ page, context }) => {
  await login(page, 'student1')
  await expect(page).toHaveURL(/\/search$/)
  const cookies = await context.cookies()
  const response = await context.request.post('/api/v1/auth/logout', {
    headers: { Origin: 'http://localhost:5173' },
  })
  expect(response.status()).toBe(204)
  // Replay the old browser cookies: Auth must reject the revoked server-side session.
  await context.addCookies(cookies)
  const me = page.waitForResponse(api('/me'))
  const refresh = page.waitForResponse(api('/auth/refresh'))
  await page.reload()
  expect((await me).status()).toBe(401)
  expect((await refresh).status()).toBe(401)
  await expect(page).toHaveURL(/\/login$/)
})
