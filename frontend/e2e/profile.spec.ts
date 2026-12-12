import { expect, test } from '@playwright/test'

test.use({ baseURL: 'http://localhost:4174' })

test('completes onboarding, reloads, edits the profile and updates privacy', async ({
  page,
}, testInfo) => {
  const theme = testInfo.project.name.includes('iPhone') ? 'dark' : 'light'
  await page.addInitScript((theme) => {
    localStorage.setItem('matcher-theme', JSON.stringify({ state: { theme }, version: 0 }))
  }, theme)
  await page.goto('/profile')
  await page
    .getByLabel('Университетская почта')
    .fill(`onboarding-${testInfo.workerIndex}@example.test`)
  await page.getByLabel('Пароль', { exact: true }).fill('browser-test-password')
  await page.getByRole('button', { name: 'Войти через МИРЭА' }).click()
  await expect(page).toHaveURL(/\/onboarding$/)
  await expect(page.locator('html')).toHaveAttribute('data-theme', theme)
  expect(await page.evaluate<number>('document.documentElement.scrollWidth')).toBeLessThanOrEqual(
    page.viewportSize()!.width,
  )

  const progress = page.getByRole('progressbar', { name: 'Заполнение профиля' })
  await expect(progress).toHaveAttribute('aria-valuenow', '0')
  await page.getByLabel('Имя', { exact: true }).fill('Анна')
  await page.getByLabel('Фамилия').fill('Петрова')
  await page.getByLabel('Институт').fill('ИИТ')
  await page.getByLabel('Курс').fill('2')
  await page.getByLabel('Учебная группа').fill('ИКБО-10-25')
  await page.getByLabel('О себе').fill('Ищу команду.')
  await expect(progress).toHaveAttribute('aria-valuenow', '100')
  await expect(page).toHaveURL(/\/onboarding$/)
  const tags = page.getByRole('group', { name: /^Теги/ })
  await tags.getByRole('button', { name: 'Go', exact: true }).click()
  await tags.getByRole('button', { name: 'Убрать Go' }).click()
  await expect(tags.getByRole('button', { name: 'Go', exact: true })).toBeVisible()
  await tags.getByLabel('Поиск · Теги').fill('Архитектура сервисов')
  const createTag = page.waitForResponse(
    (response) => response.url().endsWith('/api/v1/tags') && response.request().method() === 'POST',
  )
  await tags.getByRole('button', { name: 'Создать и выбрать' }).click()
  const tagResponse = await createTag
  expect(tagResponse.ok()).toBe(true)
  expect(tagResponse.request().postDataJSON()).toEqual({
    title: 'Архитектура сервисов',
    scope: 'GLOBAL',
  })
  await expect(tags.getByRole('button', { name: 'Убрать Архитектура сервисов' })).toBeVisible()
  const goals = page.getByRole('group', { name: /^Цели/ })
  await goals.getByRole('button', { name: 'Найти команду' }).click()
  await goals.getByLabel('Поиск · Цели').fill('Собрать прототип')
  const create = page.waitForResponse(
    (response) =>
      response.url().endsWith('/api/v1/goals') && response.request().method() === 'POST',
  )
  await goals.getByRole('button', { name: 'Создать и выбрать' }).click()
  const item = await (await create).json()
  await expect(goals.getByRole('button', { name: 'Убрать Собрать прототип' })).toBeVisible()

  const put = page.waitForResponse(
    (response) =>
      response.url().endsWith('/api/v1/me/profile') && response.request().method() === 'PUT',
  )
  const refreshedAccount = page.waitForResponse(
    (response) => response.url().endsWith('/api/v1/me') && response.request().method() === 'GET',
  )
  await page.getByRole('button', { name: 'Завершить заполнение' }).click()
  expect((await (await refreshedAccount).json()).account.profileState).toBe('COMPLETE')
  const saved = await put
  expect(saved.status()).toBe(201)
  expect(saved.request().headers()['x-demo-role']).toBeUndefined()
  expect(saved.request().postDataJSON().goalIds).toContain(item.id)
  await expect(page).toHaveURL(/\/search$/)

  await page.getByRole('link', { name: 'Профиль', exact: true }).click()
  await expect(page.getByRole('heading', { name: 'Анна Петрова' })).toBeVisible()
  await page.reload()
  await expect(page.getByText('Собрать прототип', { exact: true })).toBeVisible()

  await page.getByRole('link', { name: 'Редактировать анкету' }).click()
  await expect(page.getByLabel('О себе')).toHaveValue('Ищу команду.')
  await page.getByLabel('О себе').fill('')
  const patch = page.waitForResponse(
    (response) =>
      response.url().endsWith('/api/v1/me/profile') && response.request().method() === 'PATCH',
  )
  await page.getByRole('button', { name: 'Сохранить анкету' }).click()
  expect((await patch).request().postDataJSON()).toEqual({ bio: '' })
  await expect(page).toHaveURL(/\/profile$/)

  await page.getByRole('link', { name: 'Настройки' }).click()
  await page.getByLabel('Доступ к анкете').selectOption('LINKS')
  await expect(page.getByLabel('Доступ к анкете')).toHaveValue('LINKS')
  await page.reload()
  await expect(page.getByLabel('Доступ к анкете')).toHaveValue('LINKS')
})
