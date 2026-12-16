import { test, expect } from './moderation.fixture.ts'
import type { components } from '../src/shared/api/generated/schema.d.ts'

type Report = components['schemas']['AdminReport']
const detail = (page: import('@playwright/test').Page) =>
  page.getByRole('region', { name: 'Информация о жалобе' })

test('reports from public profiles, validates input and enforces the real rate limit', async ({
  moderation: m,
}) => {
  const reporter = await m.actor('student1'),
    target = await m.actor('student2'),
    teacher = await m.actor('teacher')
  const page = reporter.page
  const ownProfile = page.waitForResponse(
    (r) => new URL(r.url()).pathname === `/api/v1/profiles/${reporter.userId}`,
  )
  await page.goto(`/search/${reporter.userId}`)
  const own = await ownProfile
  expect(own.status()).toBe(200)
  const { userId, displayName } = await own.json()
  expect(userId).toBe(reporter.userId)
  await expect(page.getByRole('heading', { name: 'Анкета пользователя' })).toBeVisible()
  await expect(page.getByRole('heading', { name: displayName, exact: true })).toBeVisible()
  await expect(page.getByRole('button', { name: 'Пожаловаться на пользователя' })).toHaveCount(0)
  for (const [body, field] of [
    [{ targetUserId: teacher.userId, reasonCode: 'spam' }, 'targetUserId'],
    [{ targetUserId: target.userId, reasonCode: 'unknown_reason' }, 'reasonCode'],
    [{ targetUserId: target.userId, reasonCode: '' }, 'reasonCode'],
    [
      { targetUserId: target.userId, reasonCode: 'spam', description: '😀'.repeat(1001) },
      'description',
    ],
  ] as const) {
    const response = await teacher.send('POST', '/reports', body)
    expect(response.status()).toBe(422)
    expect((await response.json()).error.fields).toEqual(
      expect.arrayContaining([expect.objectContaining({ field })]),
    )
  }
  const optional = await teacher.send('POST', '/reports', {
    targetUserId: target.userId,
    reasonCode: 'other',
  })
  expect(optional.status()).toBe(201)
  const admin = await m.actor('admin')
  const withoutDescription = await admin.send(
    'GET',
    `/admin/reports/${(await optional.json()).reportId}`,
  )
  expect(withoutDescription.status()).toBe(200)
  expect((await withoutDescription.json()).description ?? '').toBe('')
  await page.goto(`/search/${target.userId}`)
  await page.getByRole('button', { name: 'Пожаловаться на пользователя' }).click()
  const dialog = page.getByRole('dialog', { name: 'Жалоба на пользователя' })
  const submit = dialog.getByRole('button', { name: 'Отправить жалобу' })
  await expect(submit).toBeDisabled()
  await dialog.getByRole('radio', { name: 'Спам' }).check()
  await dialog.getByLabel('Дополнительное описание').fill(`${m.prefix} ${'😀'.repeat(1001)}`)
  await expect(submit).toBeDisabled()
  const description = `${m.prefix} ${'😀'.repeat(1000 - m.prefix.length - 1)}`
  await dialog.getByLabel('Дополнительное описание').fill(description)
  const submitted = page.waitForResponse(
    (r) => new URL(r.url()).pathname === '/api/v1/reports' && r.request().method() === 'POST',
  )
  await submit.click()
  const response = await submitted
  expect(response.status()).toBe(201)
  expect(response.request().postDataJSON()).toEqual({
    targetUserId: target.userId,
    reasonCode: 'spam',
    description,
  })
  expect(response.request().headers()['x-demo-role']).toBeUndefined()
  const receipt = await response.json()
  expect(receipt.status).toBe('OPEN')
  await expect(dialog.getByRole('heading', { name: 'Жалоба отправлена' })).toBeVisible()
  const saved = await admin.send('GET', `/admin/reports/${receipt.reportId}`)
  expect(saved.status()).toBe(200)
  expect(await saved.json()).toMatchObject({
    reporterUserId: reporter.userId,
    targetUserId: target.userId,
    reasonCode: 'spam',
    description,
    status: 'OPEN',
  })
  await dialog.getByRole('button', { name: 'Готово' }).click()
  for (let i = 0; i < 4; i++) await m.create(reporter, target.userId, `rate ${i}`)
  await page.getByRole('button', { name: 'Пожаловаться на пользователя' }).click()
  await dialog.getByRole('radio', { name: 'Спам' }).check()
  await dialog.getByLabel('Дополнительное описание').fill(`${m.prefix} rejected sixth`)
  const limited = page.waitForResponse(
    (r) => new URL(r.url()).pathname === '/api/v1/reports' && r.status() === 429,
  )
  await submit.click()
  const blocked = await limited
  expect(Number(blocked.headers()['retry-after'])).toBeGreaterThan(0)
  expect(Number(blocked.headers()['retry-after'])).toBeLessThanOrEqual(3600)
  await expect(dialog.getByRole('alert')).toContainText(
    'Лимит жалоб исчерпан. Повторите попытку через',
  )
  await expect(submit).toBeEnabled()
  const list = await admin.send('GET', '/admin/reports?limit=100')
  expect(list.status()).toBe(200)
  expect(
    (await list.json()).items.filter(
      (r: Report) => r.reporterUserId === reporter.userId && r.description?.startsWith(m.prefix),
    ),
  ).toHaveLength(5)
})

test('admin paginates, filters and reviews reports; guards and account changes isolate data', async ({
  moderation: m,
}) => {
  const admin = await m.actor('admin'),
    student = await m.actor('student2'),
    teacher = await m.actor('teacher')
  const created: string[] = []
  for (const name of ['student2', 'student3', 'student4', 'admin']) {
    const reporter = await m.actor(name)
    for (let i = 0; i < 5; i++)
      created.push(
        (await m.create(reporter, 'de000000-0000-4000-8000-000000000001', `${name} ${i}`)).reportId,
      )
  }
  created.push((await m.create(teacher, student.userId, 'teacher')).reportId)
  const page = admin.page
  await page.goto('/reports')
  await expect(page.getByRole('heading', { name: 'Модерация жалоб' })).toBeVisible()
  await expect(page.locator(`a[href="/reports/${created.at(-1)}"]`)).toBeVisible()
  await expect(page.locator(`a[href="/reports/${created[0]}"]`)).toHaveCount(0)
  const next = page.waitForResponse((r) => {
    const url = new URL(r.url())
    return url.pathname === '/api/v1/admin/reports' && url.searchParams.has('cursor')
  })
  await page.getByRole('button', { name: 'Загрузить ещё жалобы' }).click()
  const nextPage = await next
  expect(nextPage.status()).toBe(200)
  const cursor = new URL(nextPage.url()).searchParams.get('cursor')!
  expect(cursor.length).toBeGreaterThan(0)
  const older = await nextPage.json()
  expect(older.items.some((r: Report) => r.reportId === created[0])).toBe(true)
  await page.locator(`a[href="/reports/${created[0]}"]`).click()
  const region = detail(page)
  await expect(region.getByText('Новая')).toBeVisible()
  await expect(region.getByText(`${m.prefix} student2 0`)).toBeVisible()
  await expect(region.getByText(student.userId)).toBeVisible()
  await region.getByRole('button', { name: 'Взять в работу' }).click()
  await expect(region.getByText('На рассмотрении')).toBeVisible()
  const reversed = await admin.send('PATCH', `/admin/reports/${created[0]}`, { status: 'OPEN' })
  expect(reversed.status()).toBe(409)
  expect((await (await admin.send('GET', `/admin/reports/${created[0]}`)).json()).status).toBe(
    'IN_REVIEW',
  )
  page.once('dialog', (dialog) => dialog.accept())
  await region.getByRole('button', { name: 'Завершить рассмотрение' }).click()
  await expect(region.getByText('Рассмотрена')).toBeVisible()
  await expect(region.getByText('Рассмотрение завершено.')).toBeVisible()
  await page.reload()
  await expect(detail(page).getByText('Рассмотрена')).toBeVisible()
  await expect(detail(page).getByRole('button')).toHaveCount(0)
  const dismissed = created[1]
  await page.goto(`/reports/${dismissed}`)
  await detail(page).getByRole('button', { name: 'Взять в работу' }).click()
  await expect(detail(page).getByText('На рассмотрении')).toBeVisible()
  page.once('dialog', (dialog) => dialog.accept())
  await detail(page).getByRole('button', { name: 'Отклонить жалобу' }).click()
  await expect(detail(page).getByText('Отклонена')).toBeVisible()
  for (const id of [created[0], dismissed]) {
    const before = await (await admin.send('GET', `/admin/reports/${id}`)).json()
    for (const status of [
      'OPEN',
      'IN_REVIEW',
      before.status === 'RESOLVED' ? 'DISMISSED' : 'RESOLVED',
    ]) {
      expect((await admin.send('PATCH', `/admin/reports/${id}`, { status })).status()).toBe(409)
    }
    const same = await admin.send('PATCH', `/admin/reports/${id}`, { status: before.status })
    expect(same.status()).toBe(200)
    expect(await same.json()).toEqual(before)
  }
  await page.getByRole('link', { name: 'К списку жалоб' }).click()
  for (const [status, id] of [
    ['RESOLVED', created[0]],
    ['DISMISSED', dismissed],
    ['IN_REVIEW', created[2]],
    ['OPEN', created[3]],
  ] as const) {
    if (status === 'IN_REVIEW')
      expect((await admin.send('PATCH', `/admin/reports/${id}`, { status })).status()).toBe(200)
    const filtered = page.waitForResponse((r) => {
      const url = new URL(r.url())
      return url.pathname === '/api/v1/admin/reports' && url.searchParams.get('status') === status
    })
    await page.getByLabel('Фильтр по статусу').selectOption(status)
    const response = await filtered
    expect(response.status()).toBe(200)
    const data = await response.json()
    expect(data.items.length).toBeGreaterThan(0)
    expect(data.items.every((r: Report) => r.status === status)).toBe(true)
    await expect(page.locator(`a[href="/reports/${id}"]`)).toBeVisible()
  }
  for (const actor of [student, teacher]) {
    expect((await actor.send('GET', '/admin/reports')).status()).toBe(403)
    expect((await actor.send('GET', `/admin/reports/${created[0]}`)).status()).toBe(403)
    expect(
      (await actor.send('PATCH', `/admin/reports/${created[0]}`, { status: 'OPEN' })).status(),
    ).toBe(403)
    await actor.page.goto(`/reports/${created[0]}`)
    await expect(actor.page.getByRole('heading', { name: 'Доступ запрещён' })).toBeVisible()
    await expect(actor.page.getByText(m.prefix)).toHaveCount(0)
  }
  await page.goto(`/reports/${created[0]}`)
  await expect(detail(page).getByText(`${m.prefix} student2 0`)).toBeVisible()
  await page
    .getByRole('navigation', { name: 'Основная навигация' })
    .getByRole('link', { name: 'Профиль' })
    .click()
  await page.getByRole('link', { name: 'Настройки' }).click()
  await page.getByRole('button', { name: 'Выйти из аккаунта' }).click()
  await expect(page).toHaveURL(/\/login$/)
  await page.getByLabel('Университетская почта').fill('student1@dev.mirea.test')
  await page.getByLabel(/^Пароль$/).fill('DevMatch2026!')
  await page.getByRole('button', { name: 'Войти через МИРЭА' }).click()
  await expect(page).toHaveURL(/\/search$/)
  // Use browser history to revisit the cached admin route in the same document.
  await page.goBack()
  await expect(page.getByRole('heading', { name: 'Мой профиль' })).toBeVisible()
  await page.goBack()
  await expect(page.getByRole('heading', { name: 'Доступ запрещён' })).toBeVisible()
  await expect(page.getByText(`${m.prefix} student2 0`)).toHaveCount(0)
  await expect(page.getByRole('region', { name: 'Информация о жалобе' })).toHaveCount(0)
})
