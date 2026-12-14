import { test, expect, commands } from './chat.fixture.ts'
import type { EventActor } from './events.fixture.ts'
import type { components } from '../src/shared/api/generated/schema.d.ts'

type MessagePage = components['schemas']['MessagePage']
async function history(actor: EventActor, chatId: string, query = ''): Promise<MessagePage> {
  const response = await actor.send('GET', `/chats/${chatId}/messages${query}`)
  expect(response.status()).toBe(200)
  return response.json()
}
const region = (actor: EventActor) => actor.page.getByRole('region', { name: 'История сообщений' })
async function send(actor: EventActor, text: string) {
  await actor.page.getByRole('textbox', { name: 'Сообщение' }).fill(text)
  await actor.page.getByRole('button', { name: 'Отправить сообщение' }).click()
  await expect(actor.page.getByRole('textbox', { name: 'Сообщение' })).toHaveValue('')
}

test('match chat: real frames, ACK, replies, typing, unread and cursor history', async ({
  match,
  chat,
}) => {
  const [a, b, outsider] = match.actors
  const ta = await chat.watch(a),
    tb = await chat.watch(b)
  await match.swipe(0, 1, 'LIKE')
  const mutual = await match.swipe(1, 0, 'LIKE')
  const matchId = mutual.match!.matchId
  let chatId = ''
  await expect
    .poll(async () => {
      const response = await a.send('GET', `/matches/${matchId}`)
      expect(response.status()).toBe(200)
      const item = await response.json()
      chatId = item?.chatId ?? ''
      return item?.chatStatus
    })
    .toBe('READY')
  await chat.track(a, chatId)
  await a.page.goto(`/chats/${chatId}`)
  await b.page.goto('/chats')
  await expect.poll(() => ta.upgrades).toContain(101)
  await expect.poll(() => tb.upgrades).toContain(101)
  expect((await outsider.send('GET', `/chats/${chatId}`)).status()).toBe(404)
  expect((await outsider.send('GET', `/chats/${chatId}/messages`)).status()).toBe(404)
  await expect(region(a).getByRole('heading', { name: 'Начни разговор' })).toBeVisible()
  const text = `${chat.prefix} hello`
  await send(a, text)
  await expect(region(a).getByText(text)).toHaveCount(1)
  await expect.poll(() => ta.received.filter((f) => f.type === 'message.ack')).toHaveLength(1)
  const command = ta.sent.find((f) => f.type === 'message.send')!
  const ack = ta.received.find((f) => f.type === 'message.ack')!
  expect(ack.request_id).toBe(command.request_id)
  if (ack.type !== 'message.ack' || command.type !== 'message.send') throw new Error('Missing ACK')
  expect(ack.payload.client_message_id).toBe(command.payload.client_message_id)
  expect(ack.payload.senderUserId).toBe(a.userId)
  const list = b.page.getByRole('region', { name: 'Список переписок' })
  // The list is a labelled section, represented as a region in the browser accessibility tree.
  const link = list.getByRole('link', { name: new RegExp(text) })
  await expect(link).toBeVisible()
  await expect
    .poll(async () => (await (await b.send('GET', `/chats/${chatId}`)).json()).unreadCount)
    .toBe(1)
  await expect(link.getByLabel('Непрочитанных сообщений: 1')).toBeVisible()
  const duplicate = await commands(a.page, [command, command])
  expect(duplicate).toEqual([ack, ack])
  await expect(
    commands(a.page, [
      {
        ...command,
        request_id: crypto.randomUUID(),
        payload: { ...command.payload, text: `${chat.prefix} conflicting reuse` },
      },
    ]),
  ).rejects.toThrow('CONFLICT')
  expect((await history(a, chatId)).items).toHaveLength(1)
  await link.click()
  await expect(region(b).getByText(text)).toHaveCount(1)
  await expect
    .poll(async () => (await (await b.send('GET', `/chats/${chatId}`)).json()).unreadCount)
    .toBe(0)
  await expect(region(a).getByLabel('Прочитано')).toHaveCount(1)
  await expect
    .poll(() =>
      tb.sent.some(
        (f) => f.type === 'message.read' && f.payload.lastReadMessageId === ack.payload.messageId,
      ),
    )
    .toBe(true)
  await b.page.getByRole('textbox', { name: 'Сообщение' }).fill(`${chat.prefix} typing`)
  await expect(a.page.getByText('Собеседник печатает…')).toBeVisible()
  await b.page.getByRole('textbox', { name: 'Сообщение' }).fill('')
  await expect(a.page.getByText('Собеседник печатает…')).toBeHidden()
  await region(b).getByRole('button', { name: 'Ответить на сообщение' }).click()
  const reply = `${chat.prefix} reply`
  await send(b, reply)
  await expect(region(a).getByText(reply)).toHaveCount(1)
  const saved = (await history(a, chatId)).items
  expect(saved).toHaveLength(2)
  expect(saved[1]).toMatchObject({
    replyToId: saved[0].messageId,
    senderUserId: b.userId,
    text: reply,
  })
  await expect(region(a).getByText(text)).toHaveCount(2)
  const frames = Array.from({ length: 23 }, (_, i) => chat.frame(chatId, `history #${i}#`))
  await commands(a.page, frames)
  await a.page.reload()
  await expect(region(a).getByText(frames.at(-1)!.payload.text)).toBeVisible()
  await expect(region(a).getByText(text)).toHaveCount(0)
  await region(a).getByRole('button', { name: 'Загрузить предыдущие сообщения' }).click()
  await expect(region(a).getByText(text)).toHaveCount(2)
  const latest = await history(a, chatId, '?limit=3')
  expect(latest.items).toHaveLength(3)
  expect(latest.nextCursor).toBeTruthy()
  const older = await history(
    a,
    chatId,
    `?limit=3&before=${encodeURIComponent(latest.nextCursor!)}`,
  )
  expect(older.items).toHaveLength(3)
  expect(older.items.some((m) => latest.items.some((n) => n.messageId === m.messageId))).toBe(false)
  expect(older.syncCursor).toBe(latest.syncCursor)
  const delta = chat.frame(chatId, 'after cursor')
  await commands(b.page, [delta])
  const after = await history(a, chatId, `?after=${encodeURIComponent(latest.syncCursor)}`)
  expect(after.items.map((m) => m.clientMessageId)).toEqual([delta.payload.client_message_id])
  const first = await a.send('GET', '/chats?limit=1')
  expect(first.status()).toBe(200)
  expect((await first.json()).items[0]).toMatchObject({
    chatId,
    lastMessage: { text: delta.payload.text },
  })
})

test('event chat: reconnect catches missed messages, reload and account isolation', async ({
  match,
  events,
  chat,
}) => {
  const owner = await events.actor('teacher'),
    student = match.actors[2],
    outsider = match.actors[0]
  await match.swipe(2, 3, 'LIKE')
  const mutual = await match.swipe(3, 2, 'LIKE')
  let otherChatId = ''
  await expect
    .poll(async () => {
      const response = await student.send('GET', `/matches/${mutual.match!.matchId}`)
      expect(response.status()).toBe(200)
      const detail = await response.json()
      otherChatId = detail.chatId ?? ''
      return detail.chatStatus
    })
    .toBe('READY')
  expect(owner.initialPeers.has(student.userId)).toBe(false)
  const to = await chat.watch(owner),
    ts = await chat.watch(student)
  const event = await events.create(owner, 'Chat integration')
  expect((await student.send('PUT', `/events/${event.eventId}/members/me`)).status()).toBe(204)
  await owner.page.goto(`/events/${event.eventId}`)
  const endpoint = `/api/v1/events/${event.eventId}/members/${student.userId}/chat`
  const created = owner.page.waitForResponse(
    (r) => new URL(r.url()).pathname === endpoint && r.request().method() === 'POST',
  )
  await owner.page.getByRole('button', { name: /^Написать$/ }).click()
  const response = await created
  expect(response.status()).toBe(201)
  const { chatId } = await response.json()
  await chat.track(owner, chatId)
  await expect(owner.page).toHaveURL(new RegExp(`/chats/${chatId}$`))
  await student.page.goto(`/chats/${chatId}`)
  await expect.poll(() => to.upgrades).toContain(101)
  await expect.poll(() => ts.upgrades).toContain(101)
  const start = `${chat.prefix} before disconnect`
  await send(owner, start)
  await expect(region(student).getByText(start)).toHaveCount(1)
  const upgrades = ts.upgrades.length
  await chat.disconnect(student)
  await expect(student.page.getByText('Восстанавливаем соединение…')).toBeVisible()
  const missed = Array.from({ length: 23 }, (_, i) => chat.frame(chatId, `offline #${i}#`))
  await commands(owner.page, missed)
  const recovery = student.page.waitForResponse((r) => {
    const url = new URL(r.url())
    return url.pathname === `/api/v1/chats/${chatId}/messages` && url.searchParams.has('after')
  })
  await student.context.setOffline(false)
  expect((await recovery).status()).toBe(200)
  await expect.poll(() => ts.upgrades.length).toBeGreaterThan(upgrades)
  for (const frame of missed)
    await expect(region(student).getByText(frame.payload.text)).toHaveCount(1)
  await expect(region(student).getByText(start)).toHaveCount(1)
  await expect(student.page.getByText('Восстанавливаем соединение…')).toBeHidden()
  const reply = `${chat.prefix} after reconnect`
  await send(student, reply)
  await expect(region(owner).getByText(reply)).toHaveCount(1)
  await student.page.reload()
  await expect(region(student).getByText(reply)).toHaveCount(1)
  // A repeated event action resolves to the same conversation, even with messages.
  expect((await owner.send('POST', endpoint.slice('/api/v1'.length))).status()).toBe(200)
  expect((await (await owner.send('POST', endpoint.slice('/api/v1'.length))).json()).chatId).toBe(
    chatId,
  )
  const firstPage = await student.send('GET', '/chats?limit=1')
  expect(firstPage.status()).toBe(200)
  const first = await firstPage.json()
  expect(first.items).toHaveLength(1)
  expect(first.items[0].chatId).toBe(chatId)
  expect(first.nextCursor).toBeTruthy()
  const nextPage = await student.send(
    'GET',
    `/chats?limit=1&cursor=${encodeURIComponent(first.nextCursor)}`,
  )
  expect(nextPage.status()).toBe(200)
  expect((await nextPage.json()).items.map((c: { chatId: string }) => c.chatId)).toEqual([
    otherChatId,
  ])
  await expect(student.page.locator(`a[href="/chats/${chatId}"]`)).toHaveCount(1)
  await expect(student.page.locator(`a[href="/chats/${otherChatId}"]`)).toHaveCount(1)
  const page = student.page
  try {
    const closed = ts.closes
    await page
      .getByRole('navigation', { name: 'Основная навигация' })
      .getByRole('link', { name: 'Профиль' })
      .click()
    await page.getByRole('link', { name: 'Настройки' }).click()
    await page.getByRole('button', { name: 'Выйти из аккаунта' }).click()
    await expect(page).toHaveURL(/\/login$/)
    await expect.poll(() => ts.closes).toBeGreaterThan(closed)
    const received = ts.received.length
    await send(owner, `${chat.prefix} after logout`)
    await page.getByLabel('Университетская почта').fill('student1@dev.mirea.test')
    await page.getByLabel(/^Пароль$/).fill('DevMatch2026!')
    await page.getByRole('button', { name: 'Войти через МИРЭА' }).click()
    await expect(page).toHaveURL(/\/search$/)
    const reloadedList = page.waitForResponse(
      (r) => new URL(r.url()).pathname === '/api/v1/chats' && r.status() === 200,
    )
    await page
      .getByRole('navigation', { name: 'Основная навигация' })
      .getByRole('link', { name: 'Чаты' })
      .click()
    expect(
      (await (await reloadedList).json()).items.some(
        (c: { chatId: string }) => c.chatId === chatId,
      ),
    ).toBe(false)
    await expect(page.getByRole('heading', { name: 'Сообщения' })).toBeVisible()
    await expect(page.locator(`a[href="/chats/${chatId}"]`)).toHaveCount(0)
    await page.goto(`/chats/${chatId}`)
    await expect(page.getByRole('heading', { name: 'Диалог недоступен' })).toBeVisible()
    await expect(page.getByRole('textbox', { name: 'Сообщение' })).toHaveCount(0)
    await expect(page.getByText(reply)).toHaveCount(0)
    expect((await outsider.send('GET', `/chats/${chatId}`)).status()).toBe(404)
    expect(
      ts.received.slice(received).some((f) => 'chatId' in f.payload && f.payload.chatId === chatId),
    ).toBe(false)
  } finally {
    await page.goto('about:blank')
    const restored = await student.context.request.post('/api/v1/auth/login', {
      data: { email: 'student3@dev.mirea.test', password: 'DevMatch2026!' },
      headers: { Origin: 'http://localhost:5173' },
    })
    expect(restored.status()).toBe(200)
    expect((await restored.json()).account.userId).toBe(student.userId)
  }
})
