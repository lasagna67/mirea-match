import { randomUUID } from 'node:crypto'

import { expect, test } from './fixtures/real-test.ts'
import type { Page } from '@playwright/test'

test.use({ baseURL: 'http://localhost:4174' })

async function login(page: Page, role: 'teacher' | 'student' | 'admin', cohort: string) {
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

async function publish(page: Page, title: string, date = '2099-12-10') {
  await page.goto('/events/create')
  await page.getByLabel('Название мероприятия').fill(title)
  await page.getByLabel('Описание', { exact: true }).fill('Описание синтетической встречи')
  await page.getByLabel('Дата мероприятия').fill(date)
  await page.getByRole('button', { name: 'Опубликовать мероприятие' }).click()
  await expect(page.getByRole('heading', { name: title, exact: true })).toBeVisible()
  return new URL(page.url()).pathname
}

test('teacher creates and edits an event, then opens it again after reload', async ({ page }) => {
  await page.addInitScript(() => {
    localStorage.setItem('matcher-theme', JSON.stringify({ state: { theme: 'dark' }, version: 0 }))
  })
  await login(page, 'teacher', randomUUID())
  const created = page.waitForRequest(
    (request) => request.method() === 'POST' && request.url().endsWith('/api/v1/events'),
  )
  const path = await publish(page, 'Встреча преподавателя')
  await expect(page.locator('html')).toHaveAttribute('data-theme', 'dark')
  expect((await created).headers()['idempotency-key']).toMatch(/^[a-f0-9-]{36}$/)
  expect((await created).headers()['x-demo-role']).toBeUndefined()
  await page.getByRole('link', { name: 'Редактировать мероприятие' }).click()
  await expect(page.getByRole('button', { name: 'Сохранить изменения' })).toBeDisabled()
  const updatedTitle = 'Обновлённая встреча ' + 'Д'.repeat(100)
  await page.getByLabel('Название мероприятия').fill(updatedTitle)
  const patch = page.waitForRequest((request) => request.method() === 'PATCH')
  await page.getByRole('button', { name: 'Сохранить изменения' }).click()
  expect((await patch).postDataJSON()).toEqual({ title: updatedTitle })
  await expect(page).toHaveURL(new RegExp(`${path}$`))
  await page.reload()
  await expect(page.getByRole('heading', { name: updatedTitle })).toBeVisible()
  expect(
    await page.locator('#main-content').evaluate((main) => main.scrollWidth <= main.clientWidth),
  ).toBe(true)
  await expect(page.getByText('Описание синтетической встречи')).toBeVisible()
})

test('student joins and leaves an event after reload', async ({ page }) => {
  const cohort = randomUUID()
  await login(page, 'teacher', cohort)
  await publish(page, 'Первая встреча')
  await publish(page, 'Вторая встреча', '2099-12-11')
  await logout(page)
  await login(page, 'student', cohort)
  await page.goto('/events')
  await expect(page.locator('html')).toHaveAttribute('data-theme', 'light')
  await expect(page.getByRole('link', { name: /Первая встреча/ })).toHaveCount(1)
  await page.getByRole('button', { name: 'Загрузить ещё мероприятия' }).click()
  await page.getByRole('link', { name: /Вторая встреча/ }).click()
  await page.getByRole('button', { name: 'Участвую', exact: true }).click()
  await expect(page.getByText('Участников: 1')).toBeVisible()
  await expect(page.getByText('Студент', { exact: true })).toBeVisible()
  await page.reload()
  await page.getByRole('button', { name: 'Снять отметку' }).click()
  await expect(page.getByRole('button', { name: 'Участвую', exact: true })).toBeEnabled()
  await expect(page.getByText('Участников: 0')).toBeVisible()
  await page.goto('/events')
  await page.getByLabel('Показывать мероприятия').selectOption('joined')
  await expect(page.getByRole('heading', { name: 'Мероприятий пока нет' })).toBeVisible()
})

test('student cannot open the management page', async ({ page }) => {
  await login(page, 'student', randomUUID())
  await page.goto('/events/create')
  await expect(page.getByRole('heading', { name: 'Доступ запрещён' })).toBeVisible()
})

test('teacher confirms a rejection and the student cannot rejoin', async ({ page }) => {
  const cohort = randomUUID()
  await login(page, 'teacher', cohort)
  const path = await publish(page, 'Встреча с записью')
  await logout(page)
  await login(page, 'student', cohort)
  await page.goto(path)
  await page.getByRole('button', { name: 'Участвую', exact: true }).click()
  await expect(page.getByText('Участников: 1')).toBeVisible()
  await logout(page)
  await login(page, 'teacher', cohort)
  await page.goto(path)
  const cross = page.getByRole('button', { name: 'Отклонить заявку студента Студент' })
  await cross.click()
  const dialog = page.getByRole('dialog', {
    name: 'Вы уверены, что хотите отклонить заявку студента?',
  })
  await dialog.getByRole('button', { name: 'Нет' }).click()
  await expect(dialog).toBeHidden()
  await expect(cross).toBeVisible()
  await cross.click()
  const rejection = page.waitForResponse(
    (response) =>
      response.request().method() === 'DELETE' && response.url().includes(`${path}/members/`),
  )
  await dialog.getByRole('button', { name: 'Да, отклонить' }).click()
  expect((await rejection).status()).toBe(204)
  await expect(page.getByText('Участников: 0')).toBeVisible()
  await expect(cross).toHaveCount(0)
  await logout(page)
  await login(page, 'student', cohort)
  await page.goto(path)
  await expect(page.getByText('Организатор отклонил вашу заявку.')).toBeVisible()
  await expect(page.getByRole('button', { name: 'Участвую', exact: true })).toHaveCount(0)
  const session = await page.request.get('/api/v1/me')
  const rejoin = await page.request.put(`/api/v1${path}/members/me`, {
    headers: {
      Origin: new URL(page.url()).origin,
      'X-CSRF-Token': (await session.json()).csrfToken,
    },
  })
  expect(rejoin.status()).toBe(409)
})

test('account switch isolates membership and checks ownership even for admins', async ({
  page,
}) => {
  const cohort = randomUUID()
  await login(page, 'teacher', cohort)
  const path = await publish(page, 'Мероприятие для проверки доступа')
  await logout(page)
  await login(page, 'student', cohort)
  await page.getByRole('link', { name: 'События' }).click()
  await page.getByRole('link', { name: /Мероприятие для проверки доступа/ }).click()
  await page.getByRole('button', { name: 'Участвую', exact: true }).click()
  await expect(page.getByRole('button', { name: 'Снять отметку' })).toBeEnabled()
  await logout(page)
  // Submit from the existing SPA document so the previous query cache could leak.
  await page.getByLabel('Университетская почта').fill(`events-admin-${cohort}@example.test`)
  await page.getByLabel('Пароль', { exact: true }).fill('browser-test-password')
  await page.getByRole('button', { name: 'Войти через МИРЭА' }).click()
  await page.getByRole('link', { name: /Мероприятие для проверки доступа/ }).click()
  await expect(page.getByRole('button', { name: 'Участвую', exact: true })).toHaveCount(0)
  await expect(page.getByText('Участников: 1')).toBeVisible()
  await expect(page.getByRole('link', { name: 'Редактировать мероприятие' })).toHaveCount(0)
  await page.goto(`${path}/edit`)
  await expect(page.getByRole('heading', { name: 'Недостаточно прав' })).toBeVisible()
})

test('organizer opens the same member chat twice and removes the event after confirmation', async ({
  page,
}) => {
  const cohort = randomUUID()
  await login(page, 'teacher', cohort)
  const path = await publish(page, 'Встреча для связи с участником')
  await logout(page)
  await login(page, 'student', cohort)
  await page.goto(path)
  await page.getByRole('button', { name: 'Участвую', exact: true }).click()
  await expect(page.getByText('Участников: 1')).toBeVisible()
  await logout(page)
  await login(page, 'teacher', cohort)
  let chatId: string | undefined
  for (const status of [201, 200]) {
    await page.goto(path)
    const result = page.waitForResponse(
      (response) =>
        response.request().method() === 'POST' && /\/members\/[^/]+\/chat$/.test(response.url()),
    )
    await page.getByRole('button', { name: 'Написать', exact: true }).click()
    const response = await result
    const chat: { chatId: string; matchId: string | null } = await response.json()
    expect(response.status()).toBe(status)
    expect(chat.matchId).toBeNull()
    if (chatId) expect(chat.chatId).toBe(chatId)
    chatId = chat.chatId
    await expect(page).toHaveURL(new RegExp(`/chats/${chatId}$`))
  }
  await page.goto(path)
  page.once('dialog', (dialog) => dialog.dismiss())
  await page.getByRole('button', { name: 'Удалить мероприятие' }).click()
  await expect(page.getByRole('heading', { name: 'Встреча для связи с участником' })).toBeVisible()
  page.once('dialog', (dialog) => dialog.accept())
  await page.getByRole('button', { name: 'Удалить мероприятие' }).click()
  await expect(page).toHaveURL(/\/events$/)
  await page.goto(path)
  await expect(page.getByRole('heading', { name: 'Мероприятие не найдено' })).toBeVisible()
})
