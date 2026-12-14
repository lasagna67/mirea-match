/// <reference lib="dom" />

import { devices } from '@playwright/test'
import { expect, test } from './fixtures/real-test.ts'
import type { Locator, Page } from '@playwright/test'

function realOrigin(browserName: string) {
  return browserName === 'webkit' ? 'https://localhost:4179' : 'http://localhost:4174'
}
const viewports = [
  { width: 320, height: 700 },
  { width: 375, height: 812 },
  { width: 390, height: 844 },
  { width: 768, height: 1024 },
  { width: 820, height: 1180 },
  { width: 1280, height: 720 },
  { width: 1366, height: 768 },
  { width: 1440, height: 900 },
  { width: 1920, height: 1080 },
]

async function demoLogin(page: Page, role = 'student') {
  await page.goto('/login')
  await page.getByLabel('Демоаккаунт').selectOption(role)
  await page.getByRole('button', { name: 'Войти через МИРЭА' }).click()
  await expect(page.getByRole('navigation', { name: 'Основная навигация' })).toBeVisible()
}

async function expectNoOverflow(page: Page) {
  expect(
    await page.evaluate(() => {
      const main = document.querySelector('#main-content')
      return Math.max(
        document.documentElement.scrollWidth - innerWidth,
        main ? main.scrollWidth - main.clientWidth : 0,
      )
    }),
  ).toBeLessThanOrEqual(1)
}

async function expectFieldSize(field: Locator) {
  await expect(field).toBeVisible()
  expect(
    await field.evaluate((node) => parseFloat(getComputedStyle(node).fontSize)),
  ).toBeGreaterThanOrEqual(16)
}

async function expectChatComposer(page: Page) {
  const field = page.getByRole('textbox', { name: 'Сообщение' })
  const send = page.getByRole('button', { name: 'Отправить сообщение' })
  await expectFieldSize(field)
  await expect(send).toBeInViewport({ ratio: 1 })
  const input = (await field.boundingBox())!
  const button = (await send.boundingBox())!
  expect(input.x + input.width).toBeLessThan(button.x)
  expect(button.x + button.width).toBeLessThanOrEqual(page.viewportSize()!.width)
  expect(button.width).toBeGreaterThanOrEqual(44)
}

for (const viewport of viewports) {
  test.describe(`${viewport.width}×${viewport.height}`, () => {
    const mobile = viewport.width < 768
    test.use({
      viewport,
      isMobile: mobile,
      hasTouch: mobile,
      userAgent: mobile ? devices['iPhone 14'].userAgent : undefined,
    })

    test('places navigation and chat controls inside the viewport in both themes', async ({
      page,
    }) => {
      await page.clock.setFixedTime(new Date('2027-01-10T12:00:00Z'))
      await demoLogin(page)
      await page.goto('/events')
      const nav = page.getByRole('navigation', { name: 'Основная навигация' })
      const main = page.getByRole('main')
      const header = page.locator('[data-desktop-header]')
      await expect(nav.getByRole('link', { name: 'События' })).toHaveAttribute(
        'aria-current',
        'page',
      )
      expect(
        await nav
          .getByRole('link')
          .evaluateAll((links) => links.map((link) => link.getAttribute('href'))),
      ).toEqual(['/matches', '/chats', '/search', '/events', '/profile'])
      const navBox = (await nav.boundingBox())!
      const mainBox = (await main.boundingBox())!
      if (mobile) {
        expect(navBox.y).toBeGreaterThanOrEqual(mainBox.y + mainBox.height - 1)
        const searchBox = (await nav
          .getByRole('link', { name: 'Поиск', exact: true })
          .boundingBox())!
        expect(
          Math.abs(searchBox.x + searchBox.width / 2 - viewport.width / 2),
        ).toBeLessThanOrEqual(1)
      } else {
        expect(navBox.y + navBox.height).toBeLessThanOrEqual(mainBox.y + 1)
        const logo = (await header.getByRole('link', { name: 'Matcher' }).boundingBox())!
        const theme = (await header.getByRole('button', { name: 'Тёмная тема' }).boundingBox())!
        expect(logo.x + logo.width).toBeLessThan(navBox.x)
        expect(navBox.x + navBox.width).toBeLessThan(theme.x)
        await expect(page.getByRole('heading', { name: 'Мероприятия', exact: true })).toHaveCSS(
          'font-size',
          viewport.width >= 1280 ? '30px' : '18px',
        )
      }
      await expectNoOverflow(page)

      await page.goto('/chats/88266dd2-db4f-5e07-9d29-1ecfaf5500fa')
      const history = page.getByRole('region', { name: 'История сообщений' })
      await expect(history.getByText('Привет! Собираешься на хакатон?')).toBeVisible()
      if (mobile) await expect(nav).toBeHidden()
      else
        await expect(nav.getByRole('link', { name: /Чаты/ })).toHaveAttribute(
          'aria-current',
          'page',
        )
      const field = page.getByRole('textbox', { name: 'Сообщение' })
      const longMessage = 'ОченьДлинноеСообщение'.repeat(20) + '\nстрока'.repeat(35)
      await field.fill(longMessage)
      await expectChatComposer(page)
      await expectNoOverflow(page)
      await page.getByRole('button', { name: 'Отправить сообщение' }).click()
      await expect(history.getByText(longMessage, { exact: true })).toBeVisible()
      if (mobile) {
        expect(
          await history.evaluate((node) => node.scrollHeight - node.clientHeight),
        ).toBeGreaterThan(0)
        await expectChatComposer(page)
      }

      if (mobile) {
        await page.evaluate(() => {
          localStorage.setItem(
            'matcher-theme',
            JSON.stringify({ state: { theme: 'dark' }, version: 0 }),
          )
        })
        await page.reload()
      } else {
        await header.getByRole('button', { name: 'Тёмная тема' }).click()
      }
      await expect(page.locator('html')).toHaveAttribute('data-theme', 'dark')
      await expectChatComposer(page)
      await expectNoOverflow(page)

      if (viewport.width === 375) {
        // Shrink the available viewport without assuming this emulates the native keyboard.
        await page.setViewportSize({ width: 375, height: 460 })
        await expectChatComposer(page)
        await page.setViewportSize(viewport)
        await expectChatComposer(page)
      }
    })
  })
}

for (const viewport of viewports.filter(({ width }) => width !== 1366)) {
  test.describe(`Auth layout ${viewport.width}×${viewport.height}`, () => {
    const mobile = viewport.width < 768
    test.use({ viewport, isMobile: mobile, hasTouch: mobile })

    test('fits login and onboarding in both themes and keeps draft progress local', async ({
      page,
      browserName,
    }) => {
      await page.goto(realOrigin(browserName) + '/login')
      const email = page.getByLabel('Университетская почта')
      const password = page.getByLabel('Пароль', { exact: true })
      const nav = page.getByRole('navigation', { name: 'Основная навигация' })
      await expect(nav).toHaveCount(0)
      await expectFieldSize(email)
      await expectFieldSize(password)
      await expectNoOverflow(page)
      if (viewport.width === 1920) expect((await email.boundingBox())!.width).toBe(460)

      await page.evaluate(() => {
        localStorage.setItem(
          'matcher-theme',
          JSON.stringify({ state: { theme: 'dark' }, version: 0 }),
        )
      })
      await page.reload()
      await expect(page.locator('html')).toHaveAttribute('data-theme', 'dark')
      await expectNoOverflow(page)
      await email.fill(`onboarding-layout-${viewport.width}@example.test`)
      await password.fill('browser-test-password')
      const show = page.getByRole('button', { name: 'Показать пароль' })
      await show.focus()
      await page.keyboard.press('Enter')
      await expect(password).toHaveAttribute('type', 'text')
      await page.keyboard.press('Space')
      await expect(password).toHaveAttribute('type', 'password')
      await page.getByRole('button', { name: 'Войти через МИРЭА' }).click()

      await expect(page.getByRole('heading', { name: 'Расскажи о себе' })).toBeVisible()
      await expect(nav).toHaveCount(0)
      const progress = page.getByRole('progressbar', { name: 'Заполнение профиля' })
      await expect(progress).toHaveAttribute('aria-valuenow', '0')
      await page.getByLabel('О себе').fill('Ищу команду.')
      await expect(progress).toHaveAttribute('aria-valuenow', '25')
      await expectFieldSize(page.getByLabel('Поиск · Интересы'))
      await page.getByRole('button', { name: 'Тёмная тема' }).click()
      await expect(page.locator('html')).toHaveAttribute('data-theme', 'light')
      await expectNoOverflow(page)
      const submit = page.getByRole('button', { name: 'Завершить заполнение' })
      await submit.scrollIntoViewIfNeeded()
      await expect(submit).toBeInViewport({ ratio: 1 })
      await expect(page).toHaveURL(/\/onboarding$/)
    })
  })
}

test.describe('mobile fields and account', () => {
  test.use({ viewport: { width: 375, height: 812 }, hasTouch: true })

  test('keeps Mock select, search, date and report fields at least 16px', async ({ page }) => {
    await page.goto('/login')
    await expectFieldSize(page.getByLabel('Демоаккаунт'))
    await demoLogin(page, 'admin')
    await page.goto('/events/create')
    await expectFieldSize(page.getByLabel('Дата мероприятия'))
    await expectFieldSize(page.getByRole('textbox', { name: 'Описание' }))
    await expectNoOverflow(page)
    await page.goto('/reports')
    const navigation = page.getByRole('navigation', { name: 'Основная навигация' })
    await expect(navigation.getByRole('link', { name: 'Жалобы' })).toHaveAttribute(
      'aria-current',
      'page',
    )
    await expect(navigation.getByRole('link', { name: 'Мэтчи' })).toHaveCount(0)

    await page.evaluate(() => sessionStorage.clear())
    await demoLogin(page)
    await page.goto('/chats')
    await expectFieldSize(page.getByRole('searchbox', { name: 'Поиск по чатам' }))
    await page.goto('/search/267c3894-75c8-5bb3-bda8-3b6f4d519f1b')
    await page.getByRole('button', { name: 'Пожаловаться на пользователя' }).click()
    await expectFieldSize(page.getByRole('dialog').getByRole('textbox'))
    await expectNoOverflow(page)
  })

  test('keeps Real fields readable and logout accessible with an incomplete profile', async ({
    page,
    browserName,
  }, testInfo) => {
    await page.goto(realOrigin(browserName) + '/login')
    await expectFieldSize(page.getByLabel('Университетская почта'))
    await expectFieldSize(page.getByLabel('Пароль', { exact: true }))
    await page
      .getByLabel('Университетская почта')
      .fill(`onboarding-responsive-${testInfo.workerIndex}@example.test`)
    await page.getByLabel('Пароль', { exact: true }).fill('browser-test-password')
    await page.getByRole('button', { name: 'Войти через МИРЭА' }).click()
    await expect(page).toHaveURL(/\/onboarding$/)
    await expectFieldSize(page.getByLabel('О себе'))
    await expectFieldSize(page.getByLabel('Поиск · Интересы'))
    await expectFieldSize(page.getByLabel('Поиск · Цели'))
    const logout = page.getByRole('button', { name: 'Выйти из аккаунта' })
    await expect(logout).toBeHidden()
    await expect(page.getByLabel('Меню аккаунта')).toHaveCount(0)
    await page.getByRole('link', { name: /^Профиль$/ }).click()
    await page.getByRole('link', { name: /^Настройки$/ }).click()
    await expect(logout).toBeVisible()
    await expectNoOverflow(page)
    await logout.click()
    await expect(page).toHaveURL(/\/login$/)
  })

  test('offers logout when session bootstrap fails', async ({ page, browserName }) => {
    await page.route('**/api/v1/me', (route) => route.abort(), { times: 1 })
    await page.goto(realOrigin(browserName) + '/profile')
    await expect(page.getByRole('heading', { name: 'Сервис временно недоступен' })).toBeVisible()
    await expect(page.getByRole('button', { name: 'Выйти из аккаунта' })).toBeVisible()
  })
})

for (const viewport of [
  { width: 1920, height: 1080 },
  { width: 820, height: 1180 },
  { width: 390, height: 844 },
]) {
  test.describe(`Real chat layout ${viewport.width}×${viewport.height}`, () => {
    const mobile = viewport.width < 768
    test.use({ viewport, isMobile: mobile, hasTouch: mobile })

    test('keeps the composer visible and restores navigation after leaving a conversation in both themes', async ({
      page,
      browserName,
    }) => {
      const chatId = '88266dd2-db4f-5e07-9d29-1ecfaf5500fa'
      const chat = {
        chatId,
        matchId: '3fbb0a72-0a4d-5d1a-8c8e-4bdad34cb4ef',
        participant: {
          userId: '267c3894-75c8-5bb3-bda8-3b6f4d519f1b',
          displayName: 'Александр Иванов',
          avatarUrl: null,
        },
        createdAt: '2026-12-01T10:00:00Z',
        unreadCount: 0,
        lastMessage: null,
        peerLastReadMessageId: null,
      }
      // Contract fixtures exercise the real route tree without creating backend chat data.
      await page.route(/\/api\/v1\/chats(?:\/|\?|$)/, (route) => {
        const path = new URL(route.request().url()).pathname
        return route.fulfill({
          json: path.endsWith('/messages')
            ? { items: [], nextCursor: null }
            : path.endsWith(`/${chatId}`)
              ? chat
              : { items: [chat], nextCursor: null },
        })
      })
      await page.goto(realOrigin(browserName) + '/login')
      await page.getByLabel('Университетская почта').fill('browser-auth@example.test')
      await page.getByLabel('Пароль', { exact: true }).fill('browser-test-password')
      await page.getByRole('button', { name: 'Войти через МИРЭА' }).click()
      await expect(page).toHaveURL(/\/search$/)
      await page.goto(realOrigin(browserName) + `/chats/${chatId}`)
      const nav = page.getByRole('navigation', { name: 'Основная навигация' })
      for (const theme of ['light', 'dark']) {
        await page.evaluate(
          (theme) =>
            localStorage.setItem('matcher-theme', JSON.stringify({ state: { theme }, version: 0 })),
          theme,
        )
        await page.reload()
        await expect(page.locator('html')).toHaveAttribute('data-theme', theme)
        await expectChatComposer(page)
        await expectNoOverflow(page)
        if (mobile) {
          await expect(nav).toBeHidden()
          await page.setViewportSize({ width: viewport.width, height: 460 })
          await expectChatComposer(page)
          await page.setViewportSize(viewport)
        } else {
          await expect(nav).toBeVisible()
        }
      }
      if (mobile) {
        await page.getByRole('button', { name: 'Назад', exact: true }).click()
        await expect(page).toHaveURL(/\/chats$/)
        await expect(nav).toBeVisible()
      }
    })
  })
}
