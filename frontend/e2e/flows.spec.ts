import { expect, test } from '@playwright/test'
import type { Locator, Page } from '@playwright/test'

async function login(page: Page) {
  await page.getByLabel('Демоаккаунт').selectOption('student')
  await page.getByRole('button', { name: 'Войти через МИРЭА' }).click()
}

async function swipeLeft(page: Page, card: Locator, touch: boolean) {
  await card.scrollIntoViewIfNeeded()
  const box = await card.boundingBox()
  if (!box) throw new Error('Candidate card is outside the viewport')

  const startX = Math.round(box.x + box.width * 0.75)
  const y = Math.round(box.y + Math.min(box.height / 2, 100))
  const distance = 150

  if (touch) {
    const session = await page.context().newCDPSession(page)
    try {
      await session.send('Input.dispatchTouchEvent', {
        type: 'touchStart',
        touchPoints: [{ x: startX, y }],
      })
      for (let step = 1; step <= 10; step++) {
        await session.send('Input.dispatchTouchEvent', {
          type: 'touchMove',
          touchPoints: [{ x: startX - (distance * step) / 10, y }],
        })
      }
      await session.send('Input.dispatchTouchEvent', { type: 'touchEnd', touchPoints: [] })
    } finally {
      await session.detach()
    }
  } else {
    await page.mouse.move(startX, y)
    await page.mouse.down()
    await page.mouse.move(startX - distance, y, { steps: 10 })
    await page.mouse.up()
  }
}

test.beforeEach(async ({ page }) => {
  // The shared MSW fixtures have dated events, and the app hides past events.
  await page.clock.setFixedTime(new Date('2027-01-10T12:00:00Z'))
})

test('signs into protected search, recovers the session on reload and logs out', async ({
  page,
}) => {
  await page.goto('/search')
  await expect(page).toHaveURL(/\/login$/)
  await login(page)
  await expect(page.getByRole('group', { name: 'Режим поиска' })).toBeVisible()

  await page.reload()
  await expect(page.getByRole('group', { name: 'Режим поиска' })).toBeVisible()

  await page.getByRole('link', { name: 'Профиль' }).click()
  await page.getByRole('link', { name: 'Настройки' }).click()
  page.once('dialog', (dialog) => dialog.accept())
  await page.getByRole('button', { name: 'Выйти из аккаунта' }).click()
  await expect(page).toHaveURL(/\/login$/)
  await page.goto('/search')
  await expect(page).toHaveURL(/\/login$/)
})

test('completes the student profile before opening search', async ({ page }) => {
  await page.goto('/login')
  await expect(page.getByLabel('Демоаккаунт')).toBeVisible()

  // Seed the same in-browser MSW fixture used by the profile handlers.
  await page.evaluate(async (fixtureUrl) => {
    const { mockProfiles }: { mockProfiles: { student: object } } = await import(fixtureUrl)
    Object.assign(mockProfiles.student, { bio: '', photos: [], interests: [], skills: [] })
  }, '/src/app/mocks/data/profiles.ts')
  await login(page)

  await expect(page).toHaveURL(/\/onboarding$/)
  const complete = page.getByRole('button', { name: 'Завершить заполнение' })
  await expect(complete).toBeDisabled()
  await page.getByLabel('Добавить фотографии').setInputFiles('public/Scream.jpg')
  await page.getByRole('textbox', { name: 'О себе' }).fill('Ищу друзей в университете.')
  await page.getByRole('button', { name: 'IT', exact: true }).click()
  await page.getByRole('button', { name: 'React', exact: true }).click()
  await complete.click()
  await expect(page).toHaveURL(/\/search$/)
  await expect(page.getByRole('group', { name: 'Режим поиска' })).toBeVisible()
})

test('switches to team search, filters by skill and swipes past a candidate', async ({
  page,
  hasTouch,
}) => {
  await page.goto('/login')
  await login(page)
  await page.getByRole('button', { name: 'Команда' }).click()
  await page.getByRole('link', { name: 'Фильтры: 0' }).click()
  await page.getByRole('button', { name: 'Python', exact: true }).click()
  await page.getByRole('button', { name: 'Применить' }).click()

  const card = page.getByRole('button', { name: /^Анкета Дмитрий Волков/ })
  await expect(card).toBeVisible()
  await expect(page.getByText('Найдено анкет: 1')).toBeVisible()
  const [response] = await Promise.all([
    page.waitForResponse(
      (response) =>
        response.url().endsWith('/api/v1/me/swipes/demo-dmitry') &&
        response.request().method() === 'PUT',
    ),
    swipeLeft(page, card, hasTouch ?? false),
  ])
  expect(response.ok()).toBe(true)
  expect(response.request().postDataJSON()).toEqual({ decision: 'DISLIKE' })
  await expect(page.getByRole('heading', { name: 'Анкет больше нет' })).toBeVisible()
})

test('opens an event from the events list', async ({ page }) => {
  await page.goto('/login')
  await login(page)
  await page.getByRole('link', { name: 'События' }).click()
  await page.getByRole('link', { name: /Хакатон МИРЭА/ }).click()
  await expect(page.getByRole('heading', { name: 'Хакатон МИРЭА', exact: true })).toBeVisible()
  await expect(page.getByRole('heading', { name: 'О мероприятии' })).toBeVisible()
})

test('opens an existing chat and sends a message', async ({ page }) => {
  await page.goto('/login')
  await login(page)
  await page.getByRole('link', { name: 'Чаты' }).click()
  await page.getByRole('link', { name: /Александр Иванов/ }).click()
  await expect(page.getByRole('main').getByText('Привет! Собираешься на хакатон?')).toBeVisible()

  const message = 'Да, увидимся на хакатоне!'
  await page.getByRole('textbox', { name: 'Сообщение' }).fill(message)
  await page.getByRole('button', { name: 'Отправить сообщение' }).click()
  await expect(page.getByRole('main').getByText(message, { exact: true })).toBeVisible()
})

test('returns a mock error for an API route without a handler', async ({ page }) => {
  await page.goto('/login')
  await expect(page.getByLabel('Демоаккаунт')).toBeVisible()

  const result = await page.evaluate(async () => {
    const response = await fetch('/api/v1/missing-mock-handler')
    return { status: response.status, body: await response.json() }
  })

  expect(result).toMatchObject({
    status: 501,
    body: { error: { code: 'MOCK_HANDLER_MISSING' } },
  })
})
