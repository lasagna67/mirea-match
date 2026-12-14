import { expect, test } from './fixtures/real-test.ts'

import type { Response } from '@playwright/test'

test.use({ baseURL: 'http://localhost:4174' })

function apiResponse(path: string) {
  return (response: Response) => new URL(response.url()).pathname === `/api/v1${path}`
}

async function expectStudentSession(response: Response) {
  expect(response.status()).toBe(200)
  const body: unknown = await response.json()
  expect(body).toEqual({
    account: {
      userId: expect.stringMatching(/^[\da-f]{8}-(?:[\da-f]{4}-){3}[\da-f]{12}$/i),
      email: 'browser-auth@example.test',
      role: 'STUDENT',
      profileState: 'COMPLETE',
    },
    csrfToken: expect.stringMatching(/.+/),
    accessExpiresIn: expect.any(Number),
  })
  if (
    !body ||
    typeof body !== 'object' ||
    !('csrfToken' in body) ||
    typeof body.csrfToken !== 'string'
  ) {
    throw new Error('Expected a CSRF token in the session response')
  }
  return body.csrfToken
}

test('logs in with cookies, reloads, rotates the session and logs out', async ({
  context,
  page,
}) => {
  await page.goto('/search')
  await expect(page).toHaveURL(/\/login$/)
  await expect(page.getByLabel('Демоаккаунт')).toHaveCount(0)

  await page.getByLabel('Университетская почта').fill('browser-auth@example.test')
  const password = page.getByLabel('Пароль', { exact: true })
  await password.fill('wrong-password')
  await page.getByRole('button', { name: 'Показать пароль' }).click()
  await expect(password).toHaveAttribute('type', 'text')
  await page.getByRole('button', { name: 'Скрыть пароль' }).click()
  await expect(password).toHaveAttribute('type', 'password')
  await page.getByRole('button', { name: 'Войти через МИРЭА' }).click()
  await expect(page.getByRole('alert')).toHaveText('Неверный email или пароль.')

  await password.fill('browser-test-password')
  const login = page.waitForResponse(apiResponse('/auth/login'))
  await page.getByRole('button', { name: 'Войти через МИРЭА' }).click()
  const loginResponse = await login
  const csrfToken = await expectStudentSession(loginResponse)
  const requestHeaders = await loginResponse.request().allHeaders()
  expect(requestHeaders.origin).toBe('http://localhost:4174')
  expect(requestHeaders['x-demo-role']).toBeUndefined()

  await expect(page).toHaveURL(/\/search$/)
  const cookies = await context.cookies()
  expect(cookies).toEqual(
    expect.arrayContaining([
      expect.objectContaining({
        name: 'matcher_session',
        path: '/api/v1',
        httpOnly: true,
        secure: true,
        sameSite: 'Lax',
      }),
      expect.objectContaining({
        name: 'matcher_refresh',
        path: '/api/v1/auth',
        httpOnly: true,
        secure: true,
        sameSite: 'Lax',
      }),
    ]),
  )
  expect(await page.evaluate<string>('document.cookie')).not.toContain('matcher_session')
  expect(await page.evaluate(() => JSON.stringify([localStorage, sessionStorage]))).not.toContain(
    csrfToken,
  )

  const me = page.waitForResponse(apiResponse('/me'))
  await page.reload()
  await expectStudentSession(await me)
  await expect(page.getByRole('heading', { name: 'Поиск' })).toBeVisible()

  await context.clearCookies({ name: 'matcher_session' })
  const refresh = page.waitForResponse(apiResponse('/auth/refresh'))
  await page.reload()
  const refreshResponse = await refresh
  expect(await expectStudentSession(refreshResponse)).not.toBe(csrfToken)
  const rotated = await context.cookies()
  for (const previous of cookies.filter(({ name }) => name.startsWith('matcher_'))) {
    expect(rotated.find(({ name }) => name === previous.name)?.value).not.toBe(previous.value)
  }
  await expect(page.getByRole('heading', { name: 'Поиск' })).toBeVisible()

  await page.getByRole('link', { name: /^Профиль$/ }).click()
  await page.getByRole('link', { name: /^Настройки$/ }).click()
  const logout = page.waitForResponse(apiResponse('/auth/logout'))
  await page.getByRole('button', { name: 'Выйти из аккаунта' }).click()
  expect((await logout).status()).toBe(204)
  await expect(page).toHaveURL(/\/login$/)
  expect((await context.cookies()).filter(({ name }) => name.startsWith('matcher_'))).toHaveLength(
    0,
  )
  const anonymousMe = page.waitForResponse(apiResponse('/me'))
  await page.goto('/profile')
  expect((await anonymousMe).status()).toBe(401)
  await expect(page).toHaveURL(/\/login$/)
})

test('retries session bootstrap after Gateway becomes available', async ({ page }) => {
  await page.route('**/api/v1/me', (route) => route.abort(), { times: 1 })
  await page.goto('/search')
  await expect(page.getByRole('heading', { name: 'Сервис временно недоступен' })).toBeVisible()
  await expect(page).toHaveURL(/\/search$/)
  await page.getByRole('button', { name: 'Повторить' }).click()
  await expect(page).toHaveURL(/\/login$/)
})
