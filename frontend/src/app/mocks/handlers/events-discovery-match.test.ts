import { afterEach, beforeEach, expect, it, vi } from 'vitest'

import { discoveryApi } from '@/entities/discovery/api/discovery.api'
import { getDefaultFilters } from '@/entities/discovery'
import { eventApi } from '@/entities/event'
import { matchApi } from '@/entities/match'
import { getPublicProfile } from '@/entities/profile'
import { useDemoSessionStore } from '@/entities/session'
import { apiClient } from '@/shared/api'

import { mockCatalog } from '../data/catalog'
import { mockCandidates } from '../data/candidates'

const student = 'd48b72dd-f191-4d2a-abb8-13213955e996'
const anna = 'c3c60240-64a8-56df-bedd-f255e8d95141'
const maria = '4cad705e-9abf-57f2-adc5-01b7d97d0a9e'

beforeEach(() => {
  vi.setSystemTime(new Date('2027-01-10T12:00:00Z'))
  useDemoSessionStore.getState().login('student')
})

afterEach(() => {
  mockCandidates.forEach((candidate) => {
    delete candidate.complete
    delete candidate.discoveryEnabled
  })
})

it('shares membership between Events and Discovery, checks ownership and keeps an event chat after deletion', async () => {
  useDemoSessionStore.getState().login('teacher')
  const tag = mockCatalog.tags[0]
  const input = {
    title: 'Встреча',
    description: 'Описание',
    date: '2027-01-23',
    isTag: true,
    tagIds: [tag.id],
  }
  const created = await eventApi.create(input, 'teacher', 'test-key')
  expect(created).toMatchObject({ isTag: true, tags: [tag], updatedAt: '2027-01-10T12:00:00.000Z' })
  expect((await eventApi.create(input, 'teacher', 'test-key')).eventId).toBe(created.eventId)
  await expect(
    eventApi.create({ ...input, title: 'Другая встреча' }, 'teacher', 'test-key'),
  ).rejects.toMatchObject({ status: 409 })
  await expect(eventApi.join(created.eventId)).rejects.toMatchObject({ status: 403 })
  useDemoSessionStore.getState().login('admin')
  await expect(eventApi.remove(created.eventId)).rejects.toMatchObject({ status: 403 })
  useDemoSessionStore.getState().login('student')
  const filters = { ...getDefaultFilters('EVENTS'), eventId: created.eventId }
  await expect(discoveryApi.getList(filters)).rejects.toMatchObject({ status: 403 })
  await eventApi.join(created.eventId)
  await eventApi.join(created.eventId)
  expect(await eventApi.getById(created.eventId)).toMatchObject({ joined: true, memberCount: 1 })
  expect(await discoveryApi.getList(filters)).toMatchObject({ items: [] })
  useDemoSessionStore.getState().login('teacher')
  const first = await eventApi.openMemberChat(created.eventId, student)
  expect(first).toMatchObject({ eventId: created.eventId, matchId: null })
  expect((await eventApi.openMemberChat(created.eventId, student)).chatId).toBe(first.chatId)
  await eventApi.remove(created.eventId)
  await expect(eventApi.getById(created.eventId)).rejects.toMatchObject({ status: 404 })
  await expect(
    apiClient.get(`/chats/${first.chatId}`, { headers: { 'X-Demo-Role': 'teacher' } }),
  ).resolves.toMatchObject({ status: 200 })
})

it('combines different filters, pages through swipe removals and excludes hidden/incomplete candidates', async () => {
  const interestIds = mockCatalog.tags
    .filter(({ title }) => ['Музыка', 'Дизайн'].includes(title))
    .map(({ id }) => id)
  const filters = { ...getDefaultFilters(), interests: interestIds, institutes: ['ИИТ'] }
  expect((await discoveryApi.getList(filters)).items.map(({ userId }) => userId)).toEqual([
    maria,
    anna,
  ])
  const first = await apiClient.get('/discovery', {
    headers: { 'X-Demo-Role': 'student' },
    params: { mode: 'FRIENDS', tagId: interestIds, institute: ['ИИТ'], limit: 1 },
  })
  expect(first.data.items).toMatchObject([{ userId: maria }])
  await matchApi.swipe(maria, { decision: 'DISLIKE' })
  const next = await apiClient.get('/discovery', {
    headers: { 'X-Demo-Role': 'student' },
    params: {
      mode: 'FRIENDS',
      tagId: interestIds,
      institute: ['ИИТ'],
      limit: 1,
      cursor: first.data.nextCursor,
    },
  })
  expect(next.data.items).toMatchObject([{ userId: anna }])
  const candidate = mockCandidates.find(({ profile }) => profile.userId === anna)
  if (!candidate) throw new Error('Missing fixture')
  candidate.complete = false
  expect((await discoveryApi.getList(filters)).items).toEqual([])
})

it('expires only dislikes, creates one match, advances chat readiness and revokes contacts on cancellation', async () => {
  await matchApi.swipe(maria, { decision: 'DISLIKE' })
  vi.setSystemTime(new Date('2027-01-16T12:00:00Z'))
  await matchApi.swipe(maria, { decision: 'DISLIKE' })
  await expect(matchApi.swipe(maria, { decision: 'LIKE' })).rejects.toMatchObject({ status: 409 })
  vi.setSystemTime(new Date('2027-01-17T12:00:00Z'))
  const [first, repeat] = await Promise.all([
    matchApi.swipe(maria, { decision: 'LIKE' }),
    matchApi.swipe(maria, { decision: 'LIKE' }),
  ])
  expect(first.match).toMatchObject({ status: 'CONFIRMED', chatStatus: 'PENDING', chatId: null })
  expect(repeat.match).toEqual(first.match)
  if (!first.match) throw new Error('Expected mutual match')
  const ready = await matchApi.getById(first.match.matchId)
  expect(ready).toMatchObject({
    chatStatus: 'READY',
    chatId: expect.stringMatching(/^[\da-f-]{36}$/),
  })
  expect(await getPublicProfile(maria, undefined, 'student')).toHaveProperty('telegram')
  expect(await matchApi.cancel(ready.matchId)).toMatchObject({
    status: 'CANCELED',
    chatStatus: null,
    chatId: null,
  })
  expect(await matchApi.cancel(ready.matchId)).toMatchObject({ status: 'CANCELED' })
  expect(await getPublicProfile(maria, undefined, 'student')).not.toHaveProperty('telegram')
  await expect(matchApi.swipe(maria, { decision: 'LIKE' })).rejects.toMatchObject({ status: 409 })
})
