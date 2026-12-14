import { randomUUID } from 'node:crypto'

import { expect, test } from './fixtures/real-test.ts'
import type { Page } from '@playwright/test'

test.use({ baseURL: 'http://localhost:4174' })

async function login(page: Page, role: 'student' | 'teacher' | 'admin', cohort: string) {
  await page.goto('/login')
  await page.getByLabel('Университетская почта').fill(`events-${role}-${cohort}@example.test`)
  await page.getByLabel('Пароль', { exact: true }).fill('browser-test-password')
  await page.getByRole('button', { name: 'Войти через МИРЭА' }).click()
  await expect(page.getByRole('navigation', { name: 'Основная навигация' })).toBeVisible()
}

async function logout(page: Page) {
  await page.getByRole('link', { name: /^Профиль$/ }).click()
  await page.getByRole('link', { name: /^Настройки$/ }).click()
  await page.getByRole('button', { name: 'Выйти из аккаунта' }).click()
  await expect(page).toHaveURL(/\/login$/)
}

async function seedReport(page: Page, reasonCode = 'spam', description = 'Синтетическое описание') {
  return page.evaluate(
    async ({ targetUserId, reasonCode, description }) => {
      const info: unknown = await (await fetch('/api/v1/me')).json()
      if (
        !info ||
        typeof info !== 'object' ||
        !('csrfToken' in info) ||
        typeof info.csrfToken !== 'string'
      ) {
        throw new Error('Fixture session is missing CSRF')
      }
      const receipt = await fetch('/api/v1/reports', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json', 'X-CSRF-Token': info.csrfToken },
        body: JSON.stringify({ targetUserId, reasonCode, description }),
      })
      if (receipt.status !== 201) throw new Error(`Fixture failed: ${receipt.status}`)
      const result: unknown = await receipt.json()
      if (
        !result ||
        typeof result !== 'object' ||
        !('reportId' in result) ||
        typeof result.reportId !== 'string'
      ) {
        throw new Error('Fixture receipt is missing report ID')
      }
      return result.reportId
    },
    { targetUserId: randomUUID(), reasonCode, description },
  )
}

test('student reports a real event organizer through the form', async ({ page }) => {
  const cohort = randomUUID()
  await login(page, 'teacher', cohort)
  await page.goto('/events/create')
  await page.getByLabel('Название мероприятия').fill('Синтетическое мероприятие')
  await page.getByLabel('Описание', { exact: true }).fill('Проверка формы жалобы')
  await page.getByLabel('Дата мероприятия').fill('2099-12-10')
  await page.getByRole('button', { name: 'Опубликовать мероприятие' }).click()
  await expect(page.getByRole('heading', { name: 'Синтетическое мероприятие' })).toBeVisible()
  const eventPath = new URL(page.url()).pathname
  await expect(page.getByRole('button', { name: 'Пожаловаться на пользователя' })).toHaveCount(0)

  await logout(page)
  await login(page, 'student', cohort)
  await page.goto(eventPath)
  await page.getByRole('button', { name: 'Пожаловаться на пользователя' }).click()
  await page.getByRole('radio', { name: 'Спам' }).check()
  await page.getByLabel('Дополнительное описание').fill('Тестовая жалоба')
  const submitted = page.waitForRequest(
    (request) => request.method() === 'POST' && request.url().endsWith('/api/v1/reports'),
  )
  await page.getByRole('button', { name: 'Отправить жалобу' }).click()
  await expect(page.getByRole('heading', { name: 'Жалоба отправлена' })).toBeVisible()
  const request = await submitted
  expect(request.headers()['x-demo-role']).toBeUndefined()
  expect(request.postDataJSON()).toEqual({
    targetUserId: expect.stringMatching(/^[a-f0-9-]{36}$/),
    reasonCode: 'spam',
    description: 'Тестовая жалоба',
  })
})

test('admin reviews and resolves a report and reloads the detail URL', async ({ page }) => {
  await page.addInitScript(() => {
    localStorage.setItem('matcher-theme', JSON.stringify({ state: { theme: 'dark' }, version: 0 }))
  })
  await login(page, 'admin', randomUUID())
  const description = 'Д'.repeat(1000)
  const reportId = await seedReport(page, 'spam', description)
  await page.getByRole('navigation').getByRole('link', { name: 'Жалобы' }).click()
  await page.getByRole('link', { name: new RegExp(reportId) }).click()
  await expect(
    page.getByRole('region', { name: 'Информация о жалобе' }).getByText(description),
  ).toBeVisible()
  await page.getByRole('button', { name: 'Взять в работу' }).click()
  await expect(page.getByRole('button', { name: 'Взять в работу' })).toHaveCount(0)
  page.once('dialog', (dialog) => dialog.dismiss())
  await page.getByRole('button', { name: 'Завершить рассмотрение' }).click()
  await expect(page.getByRole('button', { name: 'Завершить рассмотрение' })).toBeEnabled()
  page.once('dialog', (dialog) => dialog.accept())
  await page.getByRole('button', { name: 'Завершить рассмотрение' }).click()
  await expect(page.getByText('Рассмотрение завершено.')).toBeVisible()
  await page.reload()
  await expect(page).toHaveURL(new RegExp(`/reports/${reportId}$`))
  await expect(page.getByText('Рассмотрение завершено.')).toBeVisible()
  await expect(page.locator('html')).toHaveAttribute('data-theme', 'dark')
  expect(
    await page.locator('#main-content').evaluate((main) => main.scrollWidth <= main.clientWidth),
  ).toBe(true)
})

test('admin filters, follows an opaque cursor and dismisses from the second page', async ({
  page,
}) => {
  await login(page, 'admin', randomUUID())
  const older = await seedReport(page)
  await seedReport(page, 'insult')
  await page.goto('/reports')
  await expect(page.locator('html')).toHaveAttribute('data-theme', 'light')
  await page.getByLabel('Фильтр по статусу').selectOption('OPEN')
  const next = page.waitForRequest((request) => new URL(request.url()).searchParams.has('cursor'))
  await page.getByRole('button', { name: 'Загрузить ещё жалобы' }).click()
  expect(new URL((await next).url()).searchParams.get('cursor')).toMatch(/^after\+/)
  await page.getByRole('link', { name: new RegExp(older) }).click()
  page.once('dialog', (dialog) => dialog.accept())
  await page.getByRole('button', { name: 'Отклонить жалобу' }).click()
  await expect(page.getByText('Рассмотрение завершено.')).toBeVisible()
  await page.getByRole('link', { name: 'К списку жалоб' }).click()
  await expect(page.getByRole('link', { name: new RegExp(older) })).toHaveCount(0)
})

test('teacher cannot open direct admin URLs', async ({ page }) => {
  await login(page, 'teacher', randomUUID())
  await expect(page.getByRole('link', { name: 'Жалобы' })).toHaveCount(0)
  for (const path of ['/reports', `/reports/${randomUUID()}`]) {
    await page.goto(path)
    await expect(page.getByRole('heading', { name: 'Доступ запрещён' })).toBeVisible()
  }
})

test('admin logout followed by student login hides previously cached reports', async ({ page }) => {
  const cohort = randomUUID()
  await login(page, 'admin', cohort)
  const reportId = await seedReport(page)
  await page.goto(`/reports/${reportId}`)
  await expect(
    page.getByRole('region', { name: 'Информация о жалобе' }).getByText('Синтетическое описание'),
  ).toBeVisible()
  await logout(page)
  await login(page, 'student', cohort)
  await page.goto(`/reports/${reportId}`)
  await expect(page.getByRole('heading', { name: 'Доступ запрещён' })).toBeVisible()
  await expect(page.getByText('Синтетическое описание')).toHaveCount(0)
})
