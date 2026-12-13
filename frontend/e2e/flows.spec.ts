import { expect, test } from '@playwright/test'
import type { Locator, Page } from '@playwright/test'

async function login(page: Page, role = 'student') {
  await page.getByLabel('Демоаккаунт').selectOption(role)
  await page.getByRole('button', { name: 'Войти через МИРЭА' }).click()
}

async function logout(page: Page) {
  await page.getByRole('link', { name: 'Профиль' }).click()
  await page.getByRole('link', { name: 'Настройки' }).click()
  page.once('dialog', (dialog) => dialog.accept())
  await page.getByRole('button', { name: 'Выйти из аккаунта' }).click()
  await expect(page).toHaveURL(/\/login$/)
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

const missingHandlerPath = '/api/v1/missing-mock-handler'

test.afterEach(async ({ page }) => {
  expect(await page.pageErrors()).toEqual([])
  const unexpectedErrors = (await page.consoleMessages()).filter((message) => {
    // The negative test intentionally produces a 501 in the browser.
    return message.type() === 'error' && !message.location().url.endsWith(missingHandlerPath)
  })
  expect(unexpectedErrors.map((message) => message.text())).toEqual([])

  const unexpectedApiResponses = (await page.requests()).flatMap((request) => {
    const path = new URL(request.url()).pathname
    const response = request.existingResponse()
    if (!path.startsWith('/api/') || !response) return []
    if (
      response.fromServiceWorker() &&
      (response.status() !== 501 || path === missingHandlerPath)
    ) {
      return []
    }
    return [`${request.method()} ${request.url()} (${response.status()})`]
  })
  expect(unexpectedApiResponses).toEqual([])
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

  await logout(page)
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
  await page.getByLabel('Загрузить фото').setInputFiles('public/Scream.jpg')
  await page.getByRole('button', { name: 'Загрузить фотографию' }).click()
  const photos = page.getByRole('region', { name: 'Фотографии', exact: true })
  await expect(photos.getByRole('img', { name: 'Предпросмотр фотографии' })).toHaveCount(0)
  await expect(photos.getByRole('img')).toHaveCount(1)
  await expect(photos.getByRole('img')).toBeVisible()
  await page.getByLabel('Пол', { exact: true }).selectOption('MALE')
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
        response.url().endsWith('/api/v1/me/swipes/e4425621-b0dd-52c5-a6af-cebe3d814be3') &&
        response.request().method() === 'PUT',
    ),
    swipeLeft(page, card, hasTouch ?? false),
  ])
  expect(response.ok()).toBe(true)
  expect(response.request().postDataJSON()).toEqual({ decision: 'DISLIKE' })
  await expect(page.getByRole('heading', { name: 'Анкет больше нет' })).toBeVisible()
})

test('joins an event from the list, finds company, then leaves the event', async ({ page }) => {
  await page.goto('/login')
  await login(page)
  await page.getByRole('link', { name: 'События' }).click()
  await page.getByRole('link', { name: /Хакатон МИРЭА/ }).click()
  await expect(page.getByRole('heading', { name: 'Хакатон МИРЭА', exact: true })).toBeVisible()
  await expect(page.getByRole('heading', { name: 'О мероприятии' })).toBeVisible()
  await page.getByRole('button', { name: 'Участвую', exact: true }).click()
  await page.getByRole('button', { name: 'Найти участников' }).click()
  await expect(page.getByRole('button', { name: /^Анкета Мария Соколова/ })).toBeVisible()
  await page.goBack()
  await page.getByRole('button', { name: 'Снять отметку' }).click()
  await expect(page.getByRole('button', { name: 'Участвую', exact: true })).toBeVisible()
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

test('accepts an incoming invitation and starts a chat from the match', async ({ page }) => {
  await page.goto('/login')
  await login(page)
  await page.getByRole('link', { name: 'Мэтчи' }).click()
  await expect(page).toHaveURL(/\/matches$/)
  await page
    .getByRole('link', { name: /Анна Петрова.*Хочет познакомиться/ })
    .locator('..')
    .getByRole('button', { name: 'Принять', exact: true })
    .click()
  const match = page.getByRole('link', { name: 'Открыть профиль Анна Петрова', exact: true })
  await expect(match).toBeVisible()
  await match
    .locator('..')
    .getByRole('link', { name: 'Открыть переписку', exact: true })
    .filter({ hasText: 'Открыть переписку' })
    .click()
  await expect(page).toHaveURL(/\/chats\/[^/]+$/)
  await expect(page.getByRole('textbox', { name: 'Сообщение' })).toBeVisible()
})

test('saves notification preferences through MSW', async ({ page }) => {
  await page.goto('/login')
  await login(page)
  await page.getByRole('link', { name: 'Профиль' }).click()
  await page.getByRole('link', { name: 'Настройки' }).click()
  const setting = page.getByRole('switch', { name: 'Новые сообщения' })
  await expect(setting).toHaveAttribute('aria-checked', 'true')

  const [response] = await Promise.all([
    page.waitForResponse(
      (response) =>
        response.url().includes('/api/v1/me/notification-settings/') &&
        response.request().method() === 'PUT',
    ),
    setting.click(),
  ])
  expect(response.fromServiceWorker()).toBe(true)
  expect(response.ok()).toBe(true)
  await expect(setting).toHaveAttribute('aria-checked', 'false')
})

test('submits a student report and resolves it as a demo administrator', async ({ page }) => {
  await page.goto('/login')
  await login(page)
  await expect(page).toHaveURL(/\/search$/)
  await page.goto('/search/267c3894-75c8-5bb3-bda8-3b6f4d519f1b')
  await page.getByRole('button', { name: 'Пожаловаться на пользователя' }).click()
  await page.getByRole('radio', { name: 'Спам' }).check()
  await page.getByLabel('Дополнительное описание').fill('Жалоба из деморежима')
  await page.getByRole('button', { name: 'Отправить жалобу' }).click()
  await expect(page.getByRole('heading', { name: 'Жалоба отправлена' })).toBeVisible()
  await page.getByRole('button', { name: 'Готово' }).click()

  await logout(page)
  await login(page, 'admin')
  await page.getByRole('link', { name: 'Жалобы' }).click()
  await page.getByRole('link', { name: /Жалоба из деморежима/ }).click()
  await page.getByRole('button', { name: 'Взять в работу' }).click()
  page.once('dialog', (dialog) => dialog.accept())
  await page.getByRole('button', { name: 'Завершить рассмотрение' }).click()
  await expect(page.getByText('Рассмотрение завершено.')).toBeVisible()
})

test('creates and edits an event as a demo administrator', async ({ page }) => {
  await page.goto('/login')
  await login(page, 'admin')
  await page.getByRole('link', { name: 'Создать мероприятие' }).click()
  await page.getByLabel('Название мероприятия').fill('Демо-встреча')
  await page.getByLabel('Описание', { exact: true }).fill('Встреча для проверки деморежима')
  await page.getByLabel('Дата мероприятия').fill('2027-01-26')
  await page.getByRole('button', { name: 'Опубликовать мероприятие' }).click()
  await expect(page.getByRole('heading', { name: 'Демо-встреча', exact: true })).toBeVisible()

  await page.getByRole('link', { name: 'Редактировать мероприятие' }).click()
  await page.getByLabel('Название мероприятия').fill('Обновлённая демо-встреча')
  await page.getByRole('button', { name: 'Сохранить изменения' }).click()
  await expect(page.getByRole('heading', { name: 'Обновлённая демо-встреча' })).toBeVisible()
})

test('returns a mock error for an API route without a handler', async ({ page }) => {
  await page.goto('/login')
  await expect(page.getByLabel('Демоаккаунт')).toBeVisible()

  const result = await page.evaluate(async (path) => {
    const response = await fetch(path)
    return { status: response.status, body: await response.json() }
  }, missingHandlerPath)

  expect(result).toMatchObject({
    status: 501,
    body: { error: { code: 'MOCK_HANDLER_MISSING' } },
  })
})

test('never proxies API calls that bypass the mock service worker', async ({ request }) => {
  const response = await request.get('/api/v1/me', { headers: { Accept: 'application/json' } })
  expect(response.status()).toBe(404)
})

test('admin creates typed catalog entries and a goal from the profile form', async ({ page }) => {
  await page.goto('/login')
  await login(page, 'admin')
  await page.getByRole('link', { name: 'Профиль' }).click()
  await page.getByRole('link', { name: 'Редактировать' }).click()
  for (const [label, title, pathname, type] of [
    ['Интересы', 'Робототехника', 'tags', 'INTEREST'],
    ['Hard skills', 'Rust', 'tags', 'SKILL'],
    ['Цели', 'Найти наставника', 'goals', undefined],
  ] as const) {
    const group = page.getByRole('group', { name: new RegExp(`^${label}`) })
    await group.getByLabel(`Поиск · ${label}`).fill(title)
    const [response] = await Promise.all([
      page.waitForResponse(
        (response) =>
          response.url().endsWith(`/api/v1/${pathname}`) && response.request().method() === 'POST',
      ),
      group.getByRole('button', { name: 'Создать и выбрать' }).click(),
    ])
    expect(response.status()).toBe(201)
    expect(response.request().postDataJSON()).toEqual({
      title,
      scope: 'GLOBAL',
      ...(type ? { type } : {}),
    })
    await expect(group.getByRole('button', { name: `Убрать ${title}` })).toBeVisible()
  }
})

test('uploads three photos, promotes the next avatar and attaches a resume', async ({ page }) => {
  await page.goto('/login')
  await login(page)
  await page.getByRole('link', { name: 'Профиль' }).click()
  await page.getByRole('link', { name: 'Редактировать профиль' }).click()
  const photos = page.getByRole('region', { name: 'Фотографии', exact: true })
  for (const position of [2, 3]) {
    await photos.getByLabel('Загрузить фото').setInputFiles('public/Scream.jpg')
    await photos.getByRole('button', { name: 'Загрузить фотографию' }).click()
    await expect(photos.getByRole('img', { name: `Фото ${position}` })).toBeVisible()
  }
  await expect(photos.getByLabel('Загрузить фото')).toHaveCount(0)
  const promoted = await photos.getByRole('img', { name: 'Фото 2' }).getAttribute('src')
  const avatarTile = photos.getByRole('region', { name: 'Фотография профиля', exact: true }).first()
  await avatarTile.getByRole('button', { name: 'Удалить фотографию' }).click()
  await page
    .getByRole('dialog', { name: 'Удалить фотографию?' })
    .getByRole('button', { name: 'Удалить', exact: true })
    .click()
  await expect(avatarTile.getByRole('img')).toHaveAttribute('src', promoted ?? '')
  await expect(photos.getByRole('img', { name: 'Фото 3' })).toHaveCount(0)

  const resume = page.getByRole('region', { name: 'Резюме' })
  const fileChooser = page.waitForEvent('filechooser')
  await resume.getByRole('button', { name: 'Загрузить резюме' }).click()
  await (
    await fileChooser
  ).setFiles({
    name: 'resume.pdf',
    mimeType: 'application/pdf',
    buffer: Buffer.from('%PDF-1.4'),
  })
  await expect(resume.getByRole('link', { name: 'Резюме', exact: true })).toBeVisible()
  await resume.getByRole('button', { name: 'Удалить резюме' }).click()
  await page
    .getByRole('dialog', { name: 'Удалить резюме?' })
    .getByRole('button', { name: 'Удалить', exact: true })
    .click()
  await expect(resume.getByRole('link', { name: 'Резюме', exact: true })).toHaveCount(0)
})

test('canceling an active match revokes contacts and removes it from the list', async ({
  page,
}) => {
  await page.goto('/login')
  await login(page)
  await page.getByRole('link', { name: 'Мэтчи' }).click()
  const incoming = page.getByRole('link', { name: /Анна Петрова.*Хочет познакомиться/ })
  await incoming.click()
  await expect(page.getByRole('heading', { name: 'Анна Петрова' })).toBeVisible()
  await expect(page.getByRole('heading', { name: 'Контакты' })).toHaveCount(0)
  await page.getByRole('link', { name: 'Мэтчи' }).click()
  await expect(page).toHaveURL(/\/matches$/)
  await page
    .getByRole('link', { name: /Анна Петрова.*Хочет познакомиться/ })
    .locator('..')
    .getByRole('button', { name: 'Принять', exact: true })
    .click()
  const match = page.getByRole('link', { name: 'Открыть профиль Анна Петрова', exact: true })
  await expect(match).toBeVisible()
  await match.click()
  await expect(page.getByRole('heading', { name: 'Контакты' })).toBeVisible()
  await page.getByRole('link', { name: 'Мэтчи' }).click()
  page.once('dialog', (dialog) => dialog.accept())
  const canceled = page.waitForResponse(
    (response) =>
      response.request().method() === 'PATCH' && /\/matches\/[^/]+$/.test(response.url()),
  )
  await match.locator('../..').getByRole('button', { name: 'Отменить мэтч' }).click()
  const response = await canceled
  expect(response.request().postDataJSON()).toEqual({ status: 'CANCELED' })
  expect(response.status()).toBe(200)
  await expect(match).toHaveCount(0)
  await page.goBack()
  await expect(page.getByRole('heading', { name: 'Анна Петрова' })).toBeVisible()
  await expect(page.getByRole('heading', { name: 'Контакты' })).toHaveCount(0)
})
