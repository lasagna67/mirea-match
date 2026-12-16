import { test, expect } from './match.fixture.ts'
import type { Response } from '@playwright/test'
const api = (path: string) => (r: Response) => new URL(r.url()).pathname === `/api/v1${path}`

test('excludes self, incomplete and discovery-hidden profiles', async ({ match, events }) => {
  const [a, b, c] = match.actors
  await expect((await match.discovery(a)).items.map((p) => p.userId)).not.toContain(a.userId)
  const incomplete = await events.actor('student5')
  expect((await incomplete.send('GET', '/discovery?mode=FRIENDS')).status()).toBe(403)
  await match.patch(2, { bio: '' })
  expect((await match.own(c)).state).toBe('INCOMPLETE')
  expect((await b.send('PATCH', '/me/profile/privacy', { discoveryEnabled: false })).status()).toBe(
    200,
  )
  const result = await match.discovery(a)
  const ids = result.items.map((p) => p.userId)
  expect(ids).not.toContain(b.userId)
  expect(ids).not.toContain(c.userId)
  expect(ids).not.toContain(incomplete.userId)
})

test('ranks FRIENDS and applies TEAM and shared filters with stable cursor pages', async ({
  match,
}) => {
  const [a, b, c, d] = match.actors,
    [pa, pb, pc, pd] = match.originals
  await match.patch(3, { tagIds: [...new Set([...(pd.tagIds ?? []), ...(pa.tagIds ?? [])])] })
  await match.patch(1, { tagIds: [...new Set([...(pb.tagIds ?? []), pa.tagIds![0]])] })
  await match.patch(2, { goalIds: pa.goalIds })
  const all = await match.discovery(a)
  const ours = all.items.filter((p) => [b.userId, c.userId, d.userId].includes(p.userId))
  expect(ours.map((p) => p.userId)).toEqual([d.userId, b.userId, c.userId])
  let cursor: string | null = null
  const seen: string[] = []
  do {
    const page = await match.discovery(
      a,
      `mode=FRIENDS&limit=1${cursor ? `&cursor=${encodeURIComponent(cursor)}` : ''}`,
    )
    expect(page.items.length).toBeLessThanOrEqual(1)
    seen.push(...page.items.map((p) => p.userId))
    cursor = page.nextCursor
  } while (cursor)
  expect(seen).toEqual(all.items.map((p) => p.userId))
  expect(new Set(seen).size).toBe(seen.length)
  const skill = pa.tagIds![1]
  const team = await match.discovery(a, `mode=TEAM&tagId=${skill}`)
  expect(team.items.some((p) => p.userId === d.userId)).toBe(true)
  expect(team.items.some((p) => p.userId === b.userId || p.userId === c.userId)).toBe(false)
  expect(
    team.items.find((p) => p.userId === d.userId)?.tags.find((tag) => tag.id === skill),
  ).toMatchObject({ type: 'SKILL' })
  const filtered = await match.discovery(
    a,
    `mode=FRIENDS&goalId=${pa.goalIds![0]}&course=${pc.course}&institute=${encodeURIComponent(pc.institute!)}`,
  )
  expect(filtered.items.some((p) => p.userId === c.userId)).toBe(true)
  expect(filtered.items.some((p) => p.userId === b.userId)).toBe(false)
  expect((await match.discovery(a, 'mode=TEAM&institute=does-not-exist')).items).toEqual([])
  // Go is shared with other accounts in the running stack. Scope the UI search to the seeded goal.
  const teamSearch = new URLSearchParams({ mode: 'TEAM', goalId: pd.goalIds![0] })
  await a.page.goto(`/search?${teamSearch}`)
  await expect(a.page.getByRole('button', { name: /^Команда$/ })).toHaveAttribute(
    'aria-pressed',
    'true',
  )
  await a.page.reload()
  await expect(a.page.getByRole('button', { name: /^Команда$/ })).toHaveAttribute(
    'aria-pressed',
    'true',
  )
  await a.page.getByRole('link', { name: /^Фильтры:/ }).click()
  const lookup = a.page.waitForResponse(
    (r) => api('/tags')(r) && new URL(r.url()).searchParams.get('q') === 'Go',
  )
  await a.page.getByLabel('Поиск · Теги').fill('Go')
  const lookedUp = await lookup
  expect(new URL(lookedUp.url()).searchParams.get('type')).toBe('SKILL')
  await a.page
    .getByRole('group', { name: /^Теги$/ })
    .getByRole('button', { name: /^Go$/ })
    .click()
  const applied = a.page.waitForResponse(
    (r) => api('/discovery')(r) && new URL(r.url()).searchParams.get('tagId') === skill,
  )
  await a.page.getByRole('button', { name: 'Применить' }).click()
  await expect(a.page).toHaveURL(new RegExp(`tagId=${skill}`))
  const result = await applied
  expect(result.status()).toBe(200)
  const query = new URL(result.url()).searchParams
  expect(query.get('mode')).toBe('TEAM')
  expect(query.get('goalId')).toBe(pd.goalIds![0])
  expect(query.has('cursor')).toBe(false)
  expect((await result.json()).items.map((item: { userId: string }) => item.userId)).toEqual([
    d.userId,
  ])
  await expect(a.page.getByRole('heading', { name: 'Дмитрий Волков' })).toBeVisible()
})

test('EVENTS ranks members by common goals and excludes nonmembers', async ({ match, events }) => {
  const [a, b, c, d] = match.actors
  const owner = await events.actor('teacher'),
    event = await events.create(owner, 'discovery')
  for (const actor of [a, b, c])
    expect((await actor.send('PUT', `/events/${event.eventId}/members/me`)).status()).toBe(204)
  await match.patch(2, { goalIds: match.originals[0].goalIds })
  const query = `mode=EVENTS&eventId=${event.eventId}`
  const result = await match.discovery(a, query)
  expect(result.items.map((p) => p.userId)).toEqual([c.userId, b.userId])
  expect((await d.send('GET', `/discovery?${query}`)).status()).toBe(403)
  const filtered = await match.discovery(a, `${query}&goalId=${match.originals[0].goalIds![0]}`)
  expect(filtered.items.map((p) => p.userId)).toEqual([c.userId])
  await a.page.goto(`/search?${query}`)
  await expect(a.page.getByRole('heading', { name: 'Иван Петров' })).toBeVisible()
  await a.page.reload()
  await expect(a.page.getByRole('heading', { name: 'Иван Петров' })).toBeVisible()
})

test('LIKE and DISLIKE exclude seen candidates and incoming likes can be declined', async ({
  match,
}) => {
  const [a, b, c] = match.actors
  await a.page.goto('/search?mode=FRIENDS')
  // Filter to the seeded peer using its unique goal, then use the real keyboard swipe.
  await a.page.goto(`/search?mode=FRIENDS&goalId=${match.originals[1].goalIds![0]}`)
  const swipe = a.page.waitForResponse(api(`/me/swipes/${b.userId}`))
  await a.page.getByRole('button', { name: /^Анкета Мария Соколова/ }).press('ArrowRight')
  expect((await swipe).status()).toBe(200)
  expect((await match.swipe(0, 2, 'DISLIKE')).match).toBeNull()
  const ids = (await match.discovery(a)).items.map((p) => p.userId)
  expect(ids).not.toContain(b.userId)
  expect(ids).not.toContain(c.userId)
  await a.page.reload()
  await expect(a.page.getByRole('heading', { name: 'Мария Соколова' })).toHaveCount(0)
  await b.page.goto('/matches')
  await expect(b.page.getByRole('heading', { name: 'Анна Смирнова' })).toBeVisible()
  const rejected = b.page.waitForResponse(api(`/me/swipes/${a.userId}`))
  const incomingCard = b.page.locator(`a[href^="/search/${a.userId}"]`).locator('..')
  await incomingCard.getByRole('button', { name: 'Отклонить' }).click()
  expect((await rejected).status()).toBe(200)
  const reloaded = b.page.waitForResponse(api('/me/incoming-likes'))
  await b.page.reload()
  const incoming = await reloaded
  expect(incoming.status()).toBe(200)
  expect(
    (await incoming.json()).items.map((like: { sender: { userId: string } }) => like.sender.userId),
  ).not.toContain(a.userId)
  await expect(b.page.getByRole('heading', { name: 'Анна Смирнова' })).toHaveCount(0)
  expect((await match.swipe(1, 0, 'DISLIKE')).match).toBeNull()
})

test('accepts a mutual match once, delivers its Kafka chat and unlocks contacts', async ({
  match,
}, testInfo) => {
  const [a, b] = match.actors
  await match.patch(1, {
    telegram: '@real_match_contact',
    portfolioUrl: 'https://github.com/real-match-contact',
  })
  const before = await a.send('GET', `/profiles/${b.userId}`)
  expect(before.status()).toBe(200)
  expect(await before.json()).not.toHaveProperty('telegram')
  expect((await match.swipe(0, 1, 'LIKE')).match).toBeNull()
  await b.page.goto('/matches')
  await expect(b.page.getByRole('heading', { name: 'Анна Смирнова' })).toBeVisible()
  const accepted = b.page.waitForResponse(api(`/me/swipes/${a.userId}`))
  await b.page
    .locator(`a[href^="/search/${a.userId}"]`)
    .locator('..')
    .getByRole('button', { name: 'Принять' })
    .click()
  const response = await accepted
  expect(response.status()).toBe(200)
  const initial = (await response.json()).match
  expect(initial.status).toBe('CONFIRMED')
  expect(['PENDING', 'READY']).toContain(initial.chatStatus)
  const repeat = await Promise.all([match.swipe(0, 1, 'LIKE'), match.swipe(1, 0, 'LIKE')])
  expect(repeat.map((r) => r.match!.matchId)).toEqual([initial.matchId, initial.matchId])
  await expect
    .poll(async () => {
      const result = await a.send('GET', `/matches/${initial.matchId}`)
      expect(result.status()).toBe(200)
      return (await result.json()).chatStatus
    })
    .toBe('READY')
  const ready = await (await a.send('GET', `/matches/${initial.matchId}`)).json()
  expect(ready.chatId).toEqual(expect.stringMatching(/^[\da-f-]{36}$/))
  const chatLink = (page: typeof a.page) =>
    page.locator(`a[href="/chats/${ready.chatId}"]`).filter({ hasText: /^Открыть переписку$/ })
  await expect(chatLink(b.page)).toBeVisible()
  await testInfo.attach('kafka-transition', {
    body: JSON.stringify({ initial: initial.chatStatus, final: ready.chatStatus }),
    contentType: 'application/json',
  })
  expect(
    (
      await b.send('PATCH', '/me/profile/privacy', {
        profileAccess: 'MATCHES_ONLY',
        discoveryEnabled: false,
      })
    ).status(),
  ).toBe(200)
  expect((await match.actors[2].send('GET', `/profiles/${b.userId}`)).status()).toBe(404)
  const contacts = await a.send('GET', `/profiles/${b.userId}`)
  expect(await contacts.json()).toMatchObject({
    telegram: '@real_match_contact',
    portfolioUrl: 'https://github.com/real-match-contact',
  })
  await a.page.goto(`/search/${b.userId}`)
  await expect(a.page.getByText('Telegram: @real_match_contact')).toBeVisible()
  await a.page.reload()
  await expect(a.page.getByText('Telegram: @real_match_contact')).toBeVisible()
  await expect(a.page.getByRole('link', { name: 'Портфолио' })).toHaveAttribute(
    'href',
    'https://github.com/real-match-contact',
  )
  await a.page.goto('/matches')
  await a.page.reload()
  await expect(a.page.getByRole('heading', { name: 'Мария Соколова' })).toHaveCount(1)
  const list = await a.send('GET', '/matches')
  expect(
    (await list.json()).items.filter((m: { matchId: string }) => m.matchId === initial.matchId),
  ).toHaveLength(1)
  const chats = await a.send('GET', '/chats?limit=100')
  expect(
    (await chats.json()).items.filter((c: { matchId: string }) => c.matchId === initial.matchId),
  ).toHaveLength(1)
  await chatLink(a.page).click()
  await expect(a.page).toHaveURL(new RegExp(`/chats/${ready.chatId}$`))
})
