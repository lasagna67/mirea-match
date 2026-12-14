import { expect, test } from '@playwright/test'

// Real Gateway only: never fabricate NEW_LIKE or NEW_MESSAGE events.
test('notification settings persist, feed supports read-all and rejects access after logout', async ({
  page,
}) => {
  const login = await page.request.post('/api/v1/auth/login', {
    data: { email: 'student1@dev.mirea.test', password: 'DevMatch2026!' },
    headers: { Origin: 'http://localhost:5173' },
  })
  expect(login.status()).toBe(200)
  const session = await login.json()
  const headers = { Origin: 'http://localhost:5173', 'X-CSRF-Token': session.csrfToken }
  const settings = await page.request.get('/api/v1/me/notification-settings')
  expect(settings.status()).toBe(200)
  const original = (await settings.json()).items.find(
    (item: { categoryCode: string }) => item.categoryCode === 'new_event',
  )
  expect(original).toBeTruthy()
  try {
    await page.goto('/profile/settings')
    const toggle = page.getByRole('switch', { name: original.title, exact: true })
    await expect(toggle).toBeVisible()
    const saved = page.waitForResponse(
      (response) =>
        response.url().endsWith('/me/notification-settings/new_event') &&
        response.request().method() === 'PUT',
    )
    await toggle.click()
    expect((await saved).status()).toBe(200)
    await page.reload()
    await expect(toggle).toHaveAttribute('aria-checked', String(!original.enabled))
    await page.goto('/notifications')
    await expect(page.getByRole('heading', { name: 'Уведомления', exact: true })).toBeVisible()
    const feed = await page.request.get('/api/v1/notifications?limit=1')
    expect(feed.status()).toBe(200)
    const first = await feed.json()
    if (first.nextCursor) {
      const next = await page.request.get(
        `/api/v1/notifications?limit=1&cursor=${encodeURIComponent(first.nextCursor)}`,
      )
      expect(next.status()).toBe(200)
      expect((await next.json()).items[0]?.notificationId).not.toBe(first.items[0]?.notificationId)
    }
    if (first.items[0]) {
      const path = `/api/v1/notifications/${first.items[0].notificationId}/read`
      expect((await page.request.put(path, { headers })).status()).toBe(204)
      expect((await page.request.put(path, { headers })).status()).toBe(204)
    }
    expect((await page.request.put('/api/v1/notifications/read-all', { headers })).status()).toBe(
      204,
    )
    expect(
      (await (await page.request.get('/api/v1/notifications?limit=1')).json()).unreadCount,
    ).toBe(0)
  } finally {
    expect(
      (
        await page.request.put('/api/v1/me/notification-settings/new_event', {
          headers,
          data: { enabled: original.enabled },
        })
      ).status(),
    ).toBe(200)
    expect((await page.request.post('/api/v1/auth/logout', { headers })).status()).toBe(204)
  }
  expect((await page.request.get('/api/v1/notifications')).status()).toBe(401)
})
