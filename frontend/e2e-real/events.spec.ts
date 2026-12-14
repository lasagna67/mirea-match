import { test, expect } from './events.fixture.ts'
import type { Response } from '@playwright/test'
const api = (path: string, method?: string) => (r: Response) =>
  new URL(r.url()).pathname === `/api/v1${path}` && (!method || r.request().method() === method)

for (const name of ['teacher', 'admin']) {
  test(`${name} creates, edits and deletes an event through the UI`, async ({ events }) => {
    const owner = await events.actor(name),
      page = owner.page
    await page.goto('/events/create')
    await expect(page.getByRole('switch', { name: 'Создать тег мероприятия' })).toHaveCount(0)
    await page.getByLabel('Название мероприятия').fill(`${events.prefix} ${name}`)
    await page.getByLabel('Дата мероприятия').fill(events.date)
    await page.getByLabel('Описание').fill('Создание мероприятия через реальный backend')
    const response = page.waitForResponse(api('/events', 'POST'))
    await page.getByRole('button', { name: 'Опубликовать мероприятие' }).click()
    const created = await response
    expect(created.status()).toBe(201)
    expect(created.request().postDataJSON()).not.toHaveProperty('isTag')
    const event = events.track(owner, await created.json())
    expect(event.organizer.userId).toBe(owner.userId)
    await expect(page).toHaveURL(new RegExp(`/events/${event.eventId}$`))
    await page.getByRole('link', { name: 'Редактировать мероприятие' }).click()
    await page.getByLabel('Название мероприятия').fill(`${events.prefix} ${name} edited`)
    const updated = page.waitForResponse(api(`/events/${event.eventId}`, 'PATCH'))
    await page.getByRole('button', { name: 'Сохранить изменения' }).click()
    expect((await updated).status()).toBe(200)
    await page.reload()
    await expect(
      page.getByRole('heading', { name: `${events.prefix} ${name} edited` }),
    ).toBeVisible()
    page.once('dialog', (dialog) => dialog.accept())
    const removed = page.waitForResponse(api(`/events/${event.eventId}`, 'DELETE'))
    await page.getByRole('button', { name: 'Удалить мероприятие' }).click()
    expect((await removed).status()).toBe(204)
    expect((await owner.send('GET', `/events/${event.eventId}`)).status()).toBe(404)
  })
}

test('lists, filters, paginates events and shows calendar details', async ({ events }) => {
  const owner = await events.actor('teacher'),
    other = await events.actor('admin')
  const ownItems = await Promise.all(
    Array.from({ length: 21 }, (_, index) => events.create(owner, `page ${index}`)),
  )
  const otherEvent = await events.create(other, 'other')
  const items = [ownItems[0], ownItems[1], otherEvent]
  let cursor: string | null = null
  const ids: string[] = []
  do {
    const response = await owner.send(
      'GET',
      `/events?relation=created&limit=1${cursor ? `&cursor=${encodeURIComponent(cursor)}` : ''}`,
    )
    expect(response.status()).toBe(200)
    const page = await response.json()
    expect(page.items.length).toBeLessThanOrEqual(1)
    ids.push(...page.items.map((e: { eventId: string }) => e.eventId))
    cursor = page.nextCursor
  } while (cursor)
  expect(new Set(ids).size).toBe(ids.length)
  expect(ids).toEqual(expect.arrayContaining(items.slice(0, 2).map((e) => e.eventId)))
  expect(ids).not.toContain(items[2].eventId)
  const page = owner.page
  await page.goto('/events?relation=created')
  const more = page.waitForResponse(
    (r) => api('/events')(r) && Boolean(new URL(r.url()).searchParams.get('cursor')),
  )
  await page.getByRole('button', { name: 'Загрузить ещё мероприятия' }).click()
  expect((await more).status()).toBe(200)
  await expect(page.getByRole('link', { name: new RegExp(items[0].title) })).toBeVisible()
  await expect(page.getByRole('link', { name: new RegExp(items[2].title) })).toHaveCount(0)
  await page.getByRole('button', { name: /^Календарь$/ }).click()
  await expect(page.getByRole('button', { name: /^Календарь$/ })).toHaveAttribute(
    'aria-pressed',
    'true',
  )
  await page.goto(
    `/events?view=calendar&month=${events.date.slice(0, 7)}&date=${events.date}&relation=created`,
  )
  await page.getByRole('button', { name: 'Загрузить ещё мероприятия' }).click()
  await page.getByRole('link', { name: new RegExp(items[0].title) }).click()
  await expect(page.getByRole('heading', { name: items[0].title })).toBeVisible()
})

test('enforces organizer ownership and student restrictions', async ({ events }) => {
  const owner = await events.actor('teacher'),
    other = await events.actor('admin'),
    student = await events.actor('student1')
  const event = await events.create(owner)
  for (const actor of [other, student]) {
    expect(
      (
        await actor.send('PATCH', `/events/${event.eventId}`, { title: 'Forbidden change' })
      ).status(),
    ).toBe(403)
    expect((await actor.send('DELETE', `/events/${event.eventId}`)).status()).toBe(403)
    await actor.page.goto(`/events/${event.eventId}`)
    await expect(actor.page.getByRole('link', { name: 'Редактировать мероприятие' })).toHaveCount(0)
    await expect(actor.page.getByRole('button', { name: 'Удалить мероприятие' })).toHaveCount(0)
    await actor.page.goto(`/events/${event.eventId}/edit`)
    await expect(
      actor.page.getByRole('heading', {
        name: actor === student ? 'Доступ запрещён' : 'Недостаточно прав',
      }),
    ).toBeVisible()
  }
  expect(
    (
      await student.send('POST', '/events', {
        title: 'Forbidden create',
        description: 'Not permitted',
        date: events.date,
      })
    ).status(),
  ).toBe(403)
})

test('joins, lists participants, finds company, reloads and leaves', async ({ events }) => {
  const owner = await events.actor('teacher'),
    student = await events.actor('student1'),
    peer = await events.actor('student2')
  const event = await events.create(owner)
  expect((await peer.send('PUT', `/events/${event.eventId}/members/me`)).status()).toBe(204)
  const page = student.page
  await page.goto(`/events/${event.eventId}`)
  const joined = page.waitForResponse(api(`/events/${event.eventId}/members/me`, 'PUT'))
  await page.getByRole('button', { name: /^Участвую$/ }).click()
  expect((await joined).status()).toBe(204)
  await page.reload()
  await expect(page.getByRole('button', { name: 'Снять отметку' })).toBeVisible()
  await page.goto('/events')
  await page.getByLabel('Показывать мероприятия').selectOption('joined')
  await expect(page.getByRole('link', { name: new RegExp(event.title) })).toBeVisible()
  await page.reload()
  await expect(page.getByLabel('Показывать мероприятия')).toHaveValue('joined')
  await page.getByRole('link', { name: new RegExp(event.title) }).click()
  const members = await owner.send('GET', `/events/${event.eventId}/members?limit=1`)
  expect(members.status()).toBe(200)
  const first = await members.json()
  expect(first.items).toHaveLength(1)
  expect(first.nextCursor).toEqual(expect.any(String))
  const next = await owner.send(
    'GET',
    `/events/${event.eventId}/members?limit=1&cursor=${encodeURIComponent(first.nextCursor)}`,
  )
  expect(next.status()).toBe(200)
  expect((await next.json()).items[0].user.userId).not.toBe(first.items[0].user.userId)
  await page.getByRole('button', { name: 'Найти участников' }).click()
  await expect(page).toHaveURL(new RegExp(`eventId=${event.eventId}`))
  await expect(page.getByRole('heading', { name: 'Мария Соколова' })).toBeVisible()
  await page.goto(`/events/${event.eventId}`)
  const left = page.waitForResponse(api(`/events/${event.eventId}/members/me`, 'DELETE'))
  await page.getByRole('button', { name: 'Снять отметку' }).click()
  expect((await left).status()).toBe(204)
  await page.reload()
  await expect(page.getByRole('button', { name: /^Участвую$/ })).toBeVisible()
})

test('creates a participant chat once and reopens the same chat', async ({ events }) => {
  const owner = await events.actor('teacher'),
    outsider = await events.actor('admin')
  const candidates = await Promise.all(
    ['student4', 'student3', 'student2', 'student1'].map(events.actor),
  )
  const student = candidates.find((candidate) => !owner.initialPeers.has(candidate.userId))
  if (!student)
    throw new Error(
      'Need an unpaired dev student to verify chat creation without changing existing chats',
    )
  const event = await events.create(owner)
  expect((await student.send('PUT', `/events/${event.eventId}/members/me`)).status()).toBe(204)
  expect(
    (
      await outsider.send('POST', `/events/${event.eventId}/members/${student.userId}/chat`)
    ).status(),
  ).toBe(403)
  expect(
    (
      await student.send('POST', `/events/${event.eventId}/members/${student.userId}/chat`)
    ).status(),
  ).toBe(403)
  const page = owner.page
  await page.goto(`/events/${event.eventId}`)
  const endpoint = `/events/${event.eventId}/members/${student.userId}/chat`
  const created = page.waitForResponse(api(endpoint, 'POST'))
  await page.getByRole('button', { name: /^Написать$/ }).click()
  const response = await created
  expect(response.status()).toBe(201)
  const chat = await response.json()
  await expect(page).toHaveURL(new RegExp(`/chats/${chat.chatId}$`))
  await page.goto(`/events/${event.eventId}`)
  const reopened = page.waitForResponse(api(endpoint, 'POST'))
  await page.getByRole('button', { name: /^Написать$/ }).click()
  const existing = await reopened
  expect(existing.status()).toBe(200)
  expect((await existing.json()).chatId).toBe(chat.chatId)
  const list = await owner.send('GET', '/chats?limit=100')
  expect(
    (await list.json()).items.filter((c: { chatId: string }) => c.chatId === chat.chatId),
  ).toHaveLength(1)
})

test('keeps linked catalog tags in details, list and editing after reload', async ({ events }) => {
  const owner = await events.actor('teacher')
  const catalog = await owner.send('GET', '/tags?limit=1&type=SKILL')
  expect(catalog.status()).toBe(200)
  const tag = (await catalog.json()).items[0]
  const event = await events.create(owner, 'tagged', { tagIds: [tag.id] })
  // These capabilities are absent in the current backend, not silently persisted.
  expect((await owner.send('PATCH', `/events/${event.eventId}`, { goalIds: [] })).status()).toBe(
    400,
  )
  expect((await owner.send('GET', `/goals?eventId=${event.eventId}`)).status()).toBe(400)
  const untagged = await events.create(owner, 'untagged')
  const filtered = await owner.send('GET', `/events?relation=created&limit=100&tagId=${tag.id}`)
  expect(filtered.status()).toBe(200)
  const filteredIds = (await filtered.json()).items.map((item: { eventId: string }) => item.eventId)
  expect(filteredIds).toContain(event.eventId)
  expect(filteredIds).not.toContain(untagged.eventId)
  const detail = await owner.send('GET', `/events/${event.eventId}`)
  expect(detail.status()).toBe(200)
  expect((await detail.json()).tags).toEqual(
    expect.arrayContaining([expect.objectContaining({ id: tag.id, title: tag.title })]),
  )
  const list = await owner.send('GET', '/events?relation=created&limit=100')
  expect(
    (await list.json()).items.find((e: { eventId: string }) => e.eventId === event.eventId).tags,
  ).toEqual(expect.arrayContaining([expect.objectContaining({ id: tag.id })]))
  await owner.page.goto(`/events/${event.eventId}/edit`)
  await expect(
    owner.page.getByRole('button', {
      name: new RegExp(`^${tag.title.replace(/[.*+?^${}()|[\]\\]/g, '\\$&')}$`),
    }),
  ).toHaveAttribute('aria-pressed', 'true')
  await owner.page.reload()
  await expect(
    owner.page.getByRole('button', {
      name: new RegExp(`^${tag.title.replace(/[.*+?^${}()|[\]\\]/g, '\\$&')}$`),
    }),
  ).toHaveAttribute('aria-pressed', 'true')
  await owner.page.getByLabel('Название мероприятия').fill(`${events.prefix} tag retained`)
  const saved = owner.page.waitForResponse(api(`/events/${event.eventId}`, 'PATCH'))
  await owner.page.getByRole('button', { name: 'Сохранить изменения' }).click()
  expect((await saved).status()).toBe(200)
  const updated = await owner.send('GET', `/events/${event.eventId}`)
  expect((await updated.json()).tags).toEqual(
    expect.arrayContaining([expect.objectContaining({ id: tag.id })]),
  )
})
