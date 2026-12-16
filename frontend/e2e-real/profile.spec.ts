import { readFile } from 'node:fs/promises'
import { test, expect } from './profile.fixture.ts'
import type { Page, Locator } from '@playwright/test'

const photo = {
  name: 'profile.png',
  mimeType: 'image/png',
  buffer: await readFile('public/icons/icon-192.png'),
}
const replacement = {
  name: 'replacement.jpg',
  mimeType: 'image/jpeg',
  buffer: await readFile('public/Scream.jpg'),
}
const pdf = {
  name: 'resume.pdf',
  mimeType: 'application/pdf',
  buffer: Buffer.from(
    '%PDF-1.4\n1 0 obj\n<< /Type /Catalog >>\nendobj\ntrailer\n<< /Root 1 0 R >>\n%%EOF\n',
  ),
}
const api = (path: string, method?: string) => (r: import('@playwright/test').Response) =>
  new URL(r.url()).pathname === `/api/v1${path}` && (!method || r.request().method() === method)

async function select(page: Page, group: string, title: string) {
  const area = page.getByRole('group', { name: new RegExp(`^${group} \\(`) })
  await area.getByRole('textbox').fill(title)
  await area.getByRole('button', { name: /^Найти$/ }).click()
  await area.getByRole('button', { name: new RegExp(`^${title}$`) }).click()
}
async function uploadPhoto(page: Page, replace = false, index = 0) {
  const chooser = page.waitForEvent('filechooser')
  await page
    .getByLabel(replace ? 'Заменить фотографию' : 'Загрузить фото')
    .nth(index)
    .click()
  await (await chooser).setFiles(replace ? replacement : photo)
  const confirmed = page.waitForResponse(
    (r) =>
      r.request().method() === 'PUT' &&
      /\/api\/v1\/me\/profile\/(avatar|photos\/[123])$/.test(new URL(r.url()).pathname),
  )
  await page.getByRole('button', { name: 'Загрузить фотографию' }).click()
  expect((await confirmed).status()).toBe(204)
  await expect(page.getByAltText('Предпросмотр фотографии')).toHaveCount(0)
}
async function remove(page: Page, button: Locator, title: string) {
  await button.click()
  const dialog = page.getByRole('dialog', { name: title })
  await expect(dialog).toBeVisible()
  const response = page.waitForResponse(
    (r) =>
      r.request().method() === 'DELETE' &&
      new URL(r.url()).pathname.startsWith('/api/v1/me/profile/'),
  )
  await dialog.getByRole('button', { name: /^Удалить$/ }).click()
  expect((await response).status()).toBe(204)
  await expect(dialog).toHaveCount(0)
}

test('edits own profile, contacts, interests, skills and goals and persists after reload', async ({
  page,
  profile,
}) => {
  await page.goto('/profile/edit')
  for (const label of ['Имя', 'Фамилия', 'Институт', 'Учебная группа', 'Курс'])
    await expect(page.getByRole('textbox', { name: new RegExp(`^${label}$`) })).toHaveAttribute(
      'readonly',
      '',
    )
  const original = await profile.own()
  expect(
    (await profile.send('PATCH', '/me/profile', { firstName: 'Forbidden overwrite' })).status(),
  ).toBe(400)
  expect((await profile.own()).firstName).toBe(original.firstName)
  await page.getByLabel('О себе').fill('Real E2E: изучаю Go и веб-разработку.')
  await page.getByLabel('Telegram').fill('@real_profile_test')
  await page.getByLabel('Портфолио').fill('https://github.com/real-profile-test')
  await select(page, 'Интересы', 'Веб-разработка')
  await select(page, 'Hard skills', 'Go')
  await select(page, 'Цели', 'Найти новых друзей')
  const saved = page.waitForResponse(api('/me/profile', 'PATCH'))
  await page.getByRole('button', { name: 'Сохранить изменения' }).click()
  expect((await saved).status()).toBe(200)
  await expect(page).toHaveURL(/\/profile$/)
  await page.reload()
  const current = await profile.own()
  expect(current).toMatchObject({
    bio: 'Real E2E: изучаю Go и веб-разработку.',
    telegram: '@real_profile_test',
    portfolioUrl: 'https://github.com/real-profile-test',
    state: 'COMPLETE',
  })
  expect(current.tagIds).toHaveLength((original.tagIds?.length ?? 0) + 2)
  expect(current.goalIds).toHaveLength((original.goalIds?.length ?? 0) + 1)
  await page.goto('/profile/edit')
  await page.getByLabel('Telegram').fill('@badbot')
  await page.getByLabel('Портфолио').fill('https://example.com/disallowed')
  await page.getByRole('button', { name: 'Сохранить изменения' }).click()
  await expect(page.getByLabel('Telegram')).toHaveAttribute('aria-invalid', 'true')
  await expect(page.getByLabel('Портфолио')).toHaveAttribute('aria-invalid', 'true')
  await page.getByLabel('Telegram').fill('')
  await page.getByLabel('Портфолио').fill('')
  for (const title of ['Веб-разработка', 'Go', 'Найти новых друзей']) {
    await page.getByRole('button', { name: new RegExp(`^Убрать ${title}$`) }).click()
  }
  const cleared = page.waitForResponse(api('/me/profile', 'PATCH'))
  await page.getByRole('button', { name: 'Сохранить изменения' }).click()
  expect((await cleared).status()).toBe(200)
  await page.reload()
  const afterClear = await profile.own()
  expect(afterClear.telegram).toBeNull()
  expect(afterClear.portfolioUrl).toBeNull()
  expect(afterClear.tagIds).toEqual(original.tagIds)
  expect(afterClear.goalIds).toEqual(original.goalIds)
})

test('searches catalogs and loads cursor pages through the UI and Gateway', async ({
  page,
  profile,
}) => {
  for (const kind of ['tags', 'goals']) {
    const first = await profile.send('GET', `/${kind}?limit=2`)
    expect(first.status()).toBe(200)
    const one = await first.json()
    expect(one.items).toHaveLength(2)
    expect(one.nextCursor).toEqual(expect.any(String))
    const next = await profile.send(
      'GET',
      `/${kind}?limit=2&cursor=${encodeURIComponent(one.nextCursor)}`,
    )
    expect(next.status()).toBe(200)
    const two = await next.json()
    expect(two.items).toHaveLength(2)
    expect(
      two.items.some((item: { id: string }) =>
        one.items.some((old: { id: string }) => old.id === item.id),
      ),
    ).toBe(false)
  }
  const selectedIds = (await profile.own()).tagIds ?? []
  function isInterestPage(response: import('@playwright/test').Response, hasCursor: boolean) {
    const params = new URL(response.url()).searchParams
    return (
      api('/tags')(response) &&
      params.get('type') === 'INTEREST' &&
      params.has('cursor') === hasCursor &&
      params.get('limit') === '20'
    )
  }
  const first = page.waitForResponse((response) => isInterestPage(response, false))
  const more = page.waitForResponse((response) => isInterestPage(response, true))
  await page.goto('/profile/edit')
  const area = page.getByRole('group', { name: /^Интересы \(/ })
  const results = area.locator('[data-catalog-results]').getByRole('button')
  await expect(results).toHaveCount(10)
  const initialPage: { items: { id: string }[] } = await (await first).json()
  const refresh = area.getByRole('button', { name: 'Следующие варианты' })
  const initial = await results.allTextContents()
  await refresh.click()
  await expect.poll(() => results.allTextContents()).not.toEqual(initial)
  if (initialPage.items.every(({ id }) => !selectedIds.includes(id))) await refresh.click()
  expect((await more).status()).toBe(200)
  await select(page, 'Hard skills', 'Go')
  await expect(page.getByRole('button', { name: 'Убрать Go' })).toBeVisible()
})

test.describe('onboarding', () => {
  test.use({ seedAccount: 'student5' })
  test('completes student5 via UI and keeps COMPLETE after reload', async ({ page, profile }) => {
    expect((await profile.own()).state).toBe('INCOMPLETE')
    await expect(page).toHaveURL(/\/onboarding$/)
    await page.getByLabel('О себе').fill('Real E2E onboarding: ищу команду для разработки.')
    await select(page, 'Интересы', 'Программирование')
    await select(page, 'Hard skills', 'Go')
    await select(page, 'Цели', 'Найти новых друзей')
    await uploadPhoto(page)
    await expect(page.getByRole('button', { name: 'Завершить заполнение' })).toBeEnabled()
    const saved = page.waitForResponse(api('/me/profile', 'PUT'))
    await page.getByRole('button', { name: 'Завершить заполнение' }).click()
    expect((await saved).status()).toBe(200)
    await expect(page).toHaveURL(/\/search$/)
    await page.reload()
    await expect(page).toHaveURL(/\/search$/)
    expect((await profile.own()).state).toBe('COMPLETE')
  })
})

test('uploads, replaces and removes three photos and changes the first-photo avatar', async ({
  page,
  profile,
}) => {
  await page.goto('/profile/edit')
  await uploadPhoto(page)
  await uploadPhoto(page)
  await expect(page.getByRole('button', { name: 'Удалить фотографию' })).toHaveCount(3)
  await expect(page.getByText('Загрузить фото', { exact: true })).toHaveCount(0)
  expect(
    (
      await profile.send('POST', '/me/profile/photos/upload-url', {
        position: 4,
        sizeBytes: photo.buffer.length,
      })
    ).status(),
  ).toBe(422)
  const before = await profile.own()
  await uploadPhoto(page, true)
  const replaced = await profile.own()
  expect(new URL(replaced.avatarUrl!).pathname).not.toBe(new URL(before.avatarUrl!).pathname)
  expect(await (await profile.context.request.get(replaced.avatarUrl!)).body()).toEqual(
    replacement.buffer,
  )
  await page.reload()
  expect((await profile.own()).photos).toHaveLength(3)
  await remove(
    page,
    page.getByRole('button', { name: 'Удалить фотографию' }).first(),
    'Удалить фотографию?',
  )
  await expect(page.getByRole('button', { name: 'Удалить фотографию' })).toHaveCount(2)
  const shifted = await profile.own()
  expect(new URL(shifted.avatarUrl!).pathname).toBe(new URL(shifted.photos[0].url).pathname)
  for (let count = 2; count > 0; count--) {
    await remove(
      page,
      page.getByRole('button', { name: 'Удалить фотографию' }).last(),
      'Удалить фотографию?',
    )
    await expect(page.getByRole('button', { name: 'Удалить фотографию' })).toHaveCount(count - 1)
  }
  expect((await profile.own()).state).toBe('INCOMPLETE')
})

test('uploads, downloads and removes a resume through MinIO', async ({ page, profile }) => {
  await page.goto('/profile/edit')
  const chooser = page.waitForEvent('filechooser')
  const signed = page.waitForResponse(api('/me/profile/resume/upload-url', 'POST'))
  await page.getByRole('button', { name: 'Загрузить резюме' }).click()
  await (await chooser).setFiles(pdf)
  const uploadURL = await signed
  expect(uploadURL.status()).toBe(200)
  const { objectKey } = await uploadURL.json()
  const document = page.getByRole('link', { name: /^Резюме$/ })
  await expect(document).toBeVisible()
  await expect
    .poll(async () => {
      const href = await document.getAttribute('href')
      return href ? decodeURIComponent(new URL(href).pathname).endsWith(`/${objectKey}`) : false
    })
    .toBe(true)
  const response = await profile.context.request.get((await document.getAttribute('href'))!)
  expect(response.status()).toBe(200)
  expect(response.headers()['content-type']).toBe('application/pdf')
  expect(response.headers()['content-disposition']).toBe('attachment; filename="resume.pdf"')
  expect(await response.body()).toEqual(pdf.buffer)
  await page.reload()
  await expect(document).toBeVisible()
  await remove(page, page.getByRole('button', { name: 'Удалить резюме' }), 'Удалить резюме?')
  await expect(document).toHaveCount(0)
  expect((await profile.own()).resumeUrl).toBeNull()
})

test('shows public profiles and enforces privacy after reload', async ({
  page,
  profile,
  browser,
}) => {
  const own = await profile.own()
  const viewer = await browser.newContext({ baseURL: 'http://localhost:5173' })
  try {
    expect(
      (
        await viewer.request.post('/api/v1/auth/login', {
          data: { email: 'student2@dev.mirea.test', password: 'DevMatch2026!' },
          headers: { Origin: 'http://localhost:5173' },
        })
      ).status(),
    ).toBe(200)
    const publicPage = await viewer.newPage()
    await publicPage.goto(`/search/${own.userId}`)
    await expect(publicPage.getByRole('heading', { name: 'Иван Петров' })).toBeVisible()
    await page.goto('/profile/settings')
    for (const name of ['Показывать анкету в поиске', 'Показывать учебную группу']) {
      const saved = page.waitForResponse(api('/me/profile/privacy', 'PATCH'))
      await page.getByRole('switch', { name }).click()
      expect((await saved).status()).toBe(200)
    }
    const saved = page.waitForResponse(api('/me/profile/privacy', 'PATCH'))
    await page.getByLabel('Доступ к анкете').selectOption('MATCHES_ONLY')
    expect((await saved).status()).toBe(200)
    await page.reload()
    await expect(page.getByLabel('Доступ к анкете')).toHaveValue('MATCHES_ONLY')
    await expect(page.getByRole('switch', { name: 'Показывать анкету в поиске' })).toHaveAttribute(
      'aria-checked',
      String(!own.privacy.discoveryEnabled),
    )
    await expect(page.getByRole('switch', { name: 'Показывать учебную группу' })).toHaveAttribute(
      'aria-checked',
      String(!own.privacy.showAcademicGroup),
    )
    expect((await viewer.request.get(`/api/v1/profiles/${own.userId}`)).status()).toBe(404)
    await publicPage.reload()
    await expect(publicPage.getByRole('alert')).toHaveText('Анкета недоступна.')
    await expect(publicPage.getByRole('heading', { name: 'Иван Петров' })).toHaveCount(0)
  } finally {
    await viewer.request.post('/api/v1/auth/logout', {
      headers: { Origin: 'http://localhost:5173' },
    })
    await viewer.close()
  }
})
