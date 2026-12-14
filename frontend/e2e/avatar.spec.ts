import { expect, test } from './fixtures/real-test.ts'

test.use({ baseURL: 'http://localhost:4174' })

const png = Buffer.from(
  'iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVQIHWP4z8DwHwAFgAI/ScLbtAAAAABJRU5ErkJggg==',
  'base64',
)

test('uploads, reloads, replaces and removes an avatar', async ({ page }, testInfo) => {
  await page.goto('/profile')
  await page.getByLabel('Университетская почта').fill(`avatar-${testInfo.workerIndex}@example.test`)
  await page.getByLabel('Пароль', { exact: true }).fill('browser-test-password')
  await page.getByRole('button', { name: 'Войти через МИРЭА' }).click()
  await page.getByRole('link', { name: 'Профиль', exact: true }).click()
  await page.getByRole('link', { name: 'Редактировать профиль' }).click()
  await expect(page.getByRole('button', { name: 'Go', exact: true })).toBeVisible()
  await expect(page.getByRole('button', { name: 'Найти команду', exact: true })).toBeVisible()

  const avatar = page.getByRole('img', { name: 'Анна Петрова' })
  for (const label of ['Загрузить фото', 'Заменить фотографию']) {
    const previous = (await avatar.count()) ? await avatar.getAttribute('src') : null
    await page
      .getByLabel(label)
      .setInputFiles({ name: 'avatar.png', mimeType: 'image/png', buffer: png })
    await expect(page.getByRole('img', { name: 'Предпросмотр фотографии' })).toBeVisible()
    const upload = page.waitForResponse(
      (response) =>
        response.url().includes('/profile-media/') && response.request().method() === 'PUT',
    )
    await page.getByRole('button', { name: 'Загрузить фотографию' }).click()
    expect((await upload).status()).toBe(200)
    await expect(avatar).toHaveAttribute('src', /\/profile-media\/avatars\//)
    if (previous) await expect(avatar).not.toHaveAttribute('src', previous)
    await expect
      .poll(() =>
        avatar.evaluate((image) => (image as unknown as { naturalWidth: number }).naturalWidth),
      )
      .toBe(1)
    if (!previous) {
      await page.reload()
      await expect(avatar).toBeVisible()
      await expect(page.getByRole('button', { name: 'Go', exact: true })).toBeVisible()
      await expect(page.getByRole('button', { name: 'Найти команду', exact: true })).toBeVisible()
    }
  }

  await page.getByRole('button', { name: 'Удалить фотографию' }).click()
  const confirmation = page.getByRole('dialog', { name: 'Удалить фотографию?' })
  await expect(confirmation).toBeVisible()
  await confirmation.getByRole('button', { name: 'Отмена', exact: true }).click()
  await expect(confirmation).toHaveCount(0)
  await expect(avatar).toBeVisible()
  await page.getByRole('button', { name: 'Удалить фотографию' }).click()
  await confirmation.getByRole('button', { name: 'Удалить', exact: true }).click()
  await expect(confirmation).toHaveCount(0)
  await expect(avatar).toHaveCount(0)
  await expect(page.getByLabel('Загрузить фото')).toBeEnabled()
  await page.reload()
  await expect(page.getByLabel('Загрузить фото')).toBeEnabled()
  await expect(avatar).toHaveCount(0)
})
