import { expect, test } from './fixtures/real-test.ts'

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
  const firstName = page.getByLabel('Имя', { exact: true })
  await expect(firstName).toHaveValue('Анна')
  await expect(firstName).toHaveAttribute('readonly', '')
  await expect(page.getByLabel('Учебная группа')).toHaveValue('ИКБО-10-25')
  await page.getByLabel('О себе').fill('Ищу команду.')
  await page.getByLabel('Пол', { exact: true }).selectOption('FEMALE')
  await page.getByLabel('Telegram').fill('@anna')
  await page.getByLabel('Портфолио').fill('https://example.test/anna')
  const photos = page.getByRole('region', { name: 'Фотографии', exact: true })
  await photos.getByLabel('Загрузить фото').setInputFiles('public/Scream.jpg')
  await expect(photos.getByRole('img', { name: 'Предпросмотр фотографии' })).toBeVisible()
  await photos.getByRole('button', { name: 'Загрузить фотографию' }).click()
  await expect(photos.getByRole('img', { name: 'Предпросмотр фотографии' })).toHaveCount(0)
  await expect(photos.getByRole('img')).toHaveCount(1)
  await expect(photos.getByRole('img')).toBeVisible()

  const skills = page.getByRole('group', { name: /^Hard skills/ })
  await skills.getByRole('button', { name: 'Go', exact: true }).click()
  await skills.getByRole('button', { name: 'Убрать Go' }).click()
  await skills.getByRole('button', { name: 'Go', exact: true }).click()
  await page
    .getByRole('group', { name: /^Интересы/ })
    .getByRole('button', { name: 'IT' })
    .click()
  await page
    .getByRole('group', { name: /^Цели/ })
    .getByRole('button', { name: 'Найти команду' })
    .click()
  await expect(page.getByRole('button', { name: 'Создать и выбрать' })).toHaveCount(0)
  await expect(progress).toHaveAttribute('aria-valuenow', '100')
  await expect(page).toHaveURL(/\/onboarding$/)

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
  expect(saved.request().postDataJSON()).toEqual({
    bio: 'Ищу команду.',
    gender: 'FEMALE',
    telegram: '@anna',
    portfolioUrl: 'https://example.test/anna',
    tagIds: expect.arrayContaining([
      'cbd8e3dc-22a3-4f48-a0b5-d35b8b8dfc92',
      'cbd8e3dc-22a3-4f48-a0b5-d35b8b8dfc91',
    ]),
    goalIds: ['cbd8e3dc-22a3-4f48-a0b5-d35b8b8dfc93'],
  })
  await expect(page).toHaveURL(/\/search$/)

  await page.getByRole('link', { name: 'Профиль', exact: true }).click()
  await expect(page.getByRole('heading', { name: 'Анна Петрова' })).toBeVisible()
  await page.reload()
  await expect(page.getByText('Найти команду', { exact: true })).toBeVisible()

  await page.getByRole('link', { name: 'Редактировать анкету' }).click()
  await expect(page.getByLabel('О себе')).toHaveValue('Ищу команду.')
  await page.getByLabel('Telegram').fill('')
  const patch = page.waitForResponse(
    (response) =>
      response.url().endsWith('/api/v1/me/profile') && response.request().method() === 'PATCH',
  )
  await page.getByRole('button', { name: 'Сохранить анкету' }).click()
  expect((await patch).request().postDataJSON()).toEqual({ telegram: null })
  await expect(page).toHaveURL(/\/profile$/)

  await page.getByRole('link', { name: 'Настройки' }).click()
  await page.getByLabel('Доступ к анкете').selectOption('LINKS')
  await expect(page.getByLabel('Доступ к анкете')).toHaveValue('LINKS')
  await page.reload()
  await expect(page.getByLabel('Доступ к анкете')).toHaveValue('LINKS')
})
