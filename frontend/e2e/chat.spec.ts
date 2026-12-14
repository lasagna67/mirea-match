import { expect, test } from '@playwright/test'
import type { Page } from '@playwright/test'

async function login(page: Page, role: 'student' | 'teacher' | 'admin') {
  await page.goto('/login')
  await page.getByLabel('Демоаккаунт').selectOption(role)
  await page.getByRole('button', { name: 'Войти через МИРЭА' }).click()
  await expect(page.getByRole('navigation', { name: 'Основная навигация' })).toBeVisible()
}

test('two Mock sessions exchange messages, replies, typing and read receipts without exposing the chat after an account switch', async ({
  page: teacher,
  context,
}) => {
  const student = await context.newPage()
  await login(teacher, 'teacher')
  await login(student, 'student')
  const chatId: string = await teacher.evaluate(async (moduleUrl) => {
    const { createMockChat } = await import(moduleUrl)
    const result = createMockChat(
      'teacher',
      {
        userId: 'd48b72dd-f191-4d2a-abb8-13213955e996',
        displayName: 'Алексей Смирнов',
      },
      { eventId: '692eb923-518b-4b6a-9c44-71ac6727497e' },
    )
    return result.chat.chatId
  }, '/src/app/mocks/data/chats.ts')

  const path = `/chats/${chatId}`
  await Promise.all([teacher.goto(path), student.goto(path)])
  // BroadcastChannel only delivers typing events to tabs already listening.
  await Promise.all(
    [teacher, student].map(async (page) => {
      await expect(page.getByRole('textbox', { name: 'Сообщение' })).toBeVisible()
      await expect(page.getByText('Восстанавливаем соединение…')).toBeHidden()
    }),
  )
  const composer = teacher.getByRole('textbox', { name: 'Сообщение' })
  const send = teacher.getByRole('button', { name: 'Отправить сообщение' })
  await composer.fill('Уточним время встречи?')
  await expect(student.getByText('Собеседник печатает…')).toBeVisible()
  await send.click()
  await expect(
    student
      .getByRole('region', { name: 'История сообщений' })
      .getByText('Уточним время встречи?', { exact: true }),
  ).toBeVisible()
  await expect(teacher.getByLabel('Прочитано')).toBeVisible()
  await expect(student.getByText('Собеседник печатает…')).toHaveCount(0)

  await student.getByRole('button', { name: 'Ответить на сообщение' }).click()
  await student.getByRole('textbox', { name: 'Сообщение' }).fill('Подойдёт 15:00.')
  await student.getByRole('button', { name: 'Отправить сообщение' }).click()
  await expect(
    teacher
      .getByRole('region', { name: 'История сообщений' })
      .getByText('Подойдёт 15:00.', { exact: true }),
  ).toBeVisible()
  await expect(
    teacher
      .getByRole('region', { name: 'История сообщений' })
      .getByText('Уточним время встречи?', { exact: true }),
  ).toHaveCount(2)

  const back = student.getByRole('button', { name: 'Назад', exact: true })

  if (student.viewportSize()!.width < 768) {
    await expect(back).toBeVisible()
    await back.click()
    await expect(student).toHaveURL(/\/chats$/)
  } else {
    await expect(back).toBeHidden()
  }

  await student.getByRole('link', { name: 'Профиль' }).click()
  await student.getByRole('link', { name: 'Настройки' }).click()
  student.once('dialog', (dialog) => dialog.accept())
  await student.getByRole('button', { name: 'Выйти из аккаунта' }).click()
  await expect(student).toHaveURL(/\/login$/)
  await student.getByLabel('Демоаккаунт').selectOption('admin')
  await student.getByRole('button', { name: 'Войти через МИРЭА' }).click()
  await expect(student.getByRole('navigation', { name: 'Основная навигация' })).toBeVisible()
  await student.evaluate(async (location) => {
    const routerModule = performance
      .getEntriesByType('resource')
      .find(({ name }) => new URL(name).pathname === '/src/app/router/router.tsx')
    if (!routerModule) throw new Error('Missing SPA router module')
    const { router } = await import(routerModule.name)
    await router.navigate(location)
  }, path)
  await expect(student.getByRole('heading', { name: 'Диалог недоступен' })).toBeVisible()
  await expect(student.getByText('Подойдёт 15:00.')).toHaveCount(0)
})

test('opens the profile and existing chat of a match without exposing removed cancellation controls', async ({
  page,
  context,
}) => {
  const receiver = await context.newPage()
  await login(page, 'student')
  await login(receiver, 'student')
  await page.goto('/matches')
  const match = page.getByRole('link', { name: 'Открыть профиль Александр Иванов', exact: true })
  const chat = match
    .locator('..')
    .getByRole('link', { name: 'Открыть переписку', exact: true })
    .filter({ hasText: 'Открыть переписку' })
  await expect(chat).toBeVisible()
  const chatPath = await chat.getAttribute('href')
  if (!chatPath) throw new Error('Missing chat URL')
  await expect(page.getByRole('button', { name: 'Отменить мэтч' })).toHaveCount(0)
  await receiver.goto(chatPath)
  await expect(receiver.getByRole('textbox', { name: 'Сообщение' })).toBeVisible()
  await match.click()
  await expect(page.getByRole('heading', { name: 'Александр Иванов' })).toBeVisible()
  await expect(page.getByRole('heading', { name: 'Контакты' })).toBeVisible()
  await page.goBack()
  await expect(match).toBeVisible()
  await expect(receiver).toHaveURL(new RegExp(`${chatPath}$`))
  await expect(receiver.getByRole('textbox', { name: 'Сообщение' })).toBeVisible()
})
