import { expect, it } from 'vitest'

import { apiClient } from '@/shared/api'
import type { components } from '@/shared/api'

import { mockEvents } from '../data/events'

const student = { headers: { 'X-Demo-Role': 'student' } }
const admin = { headers: { 'X-Demo-Role': 'admin' } }

it('separates tag types and binds a cursor to its filters and scope', async () => {
  const { data } = await apiClient.get<components['schemas']['TagPage']>('/tags', {
    ...student,
    params: { type: 'INTEREST', limit: 1 },
  })
  expect(data.items).toHaveLength(1)
  expect(data.items[0].type).toBe('INTEREST')
  expect(data.nextCursor).toBeTruthy()
  const next = await apiClient.get<components['schemas']['TagPage']>('/tags', {
    ...student,
    params: { type: 'INTEREST', limit: 1, cursor: data.nextCursor },
  })
  expect(next.data.items[0].id).not.toBe(data.items[0].id)
  await expect(
    apiClient.get('/tags', {
      ...student,
      params: { type: 'SKILL', limit: 1, cursor: data.nextCursor },
    }),
  ).rejects.toMatchObject({ status: 400 })

  const eventId = mockEvents.items[0].eventId
  await apiClient.post(
    '/tags',
    { title: 'На событии', scope: 'EVENT', type: 'SKILL', eventId },
    admin,
  )
  const global = await apiClient.get('/tags', { ...student, params: { q: 'На событии' } })
  expect(global.data.items).toEqual([])
  const event = await apiClient.get('/tags', { ...student, params: { q: 'На событии', eventId } })
  expect(event.data.items).toMatchObject([{ title: 'На событии', eventId, type: 'SKILL' }])
})

it('rejects student creation and deduplicates admin creation within one scope and type', async () => {
  const value = {
    title: 'Демо тег',
    scope: 'GLOBAL',
    type: 'SKILL',
  } satisfies components['schemas']['TagCreate']
  await expect(apiClient.post('/tags', value, student)).rejects.toMatchObject({ status: 403 })
  await expect(
    apiClient.post('/goals', { title: 'Цель', scope: 'GLOBAL' }, student),
  ).rejects.toMatchObject({ status: 403 })
  const created = await apiClient.post<components['schemas']['Tag']>('/tags', value, admin)
  const duplicate = await apiClient.post<components['schemas']['Tag']>(
    '/tags',
    { ...value, title: '  ДЕМО   тег  ' },
    admin,
  )
  const other = await apiClient.post<components['schemas']['Tag']>(
    '/tags',
    { ...value, type: 'INTEREST' },
    admin,
  )
  expect(created.status).toBe(201)
  expect(duplicate.status).toBe(200)
  expect(duplicate.data.id).toBe(created.data.id)
  expect(other.status).toBe(201)
  expect(other.data.id).not.toBe(created.data.id)
})

it('projects matched contacts only for the current participant', async () => {
  const { getPublicProfile } = await import('@/entities/profile')
  const { mockMatches } = await import('../data/swipes')
  const unmatched = await getPublicProfile(
    'c3c60240-64a8-56df-bedd-f255e8d95141',
    undefined,
    'student',
  )
  expect(unmatched).not.toHaveProperty('telegram')
  expect(unmatched).not.toHaveProperty('portfolioUrl')
  expect(unmatched).not.toHaveProperty('academicGroup')
  mockMatches.set('test', {
    matchId: 'test',
    participant: {
      userId: 'c3c60240-64a8-56df-bedd-f255e8d95141',
      displayName: unmatched.displayName,
    },
    status: 'CONFIRMED',
    chatStatus: 'PENDING',
    chatId: null,
    matchedAt: '2027-01-10T00:00:00Z',
  })
  const matched = await getPublicProfile(
    'c3c60240-64a8-56df-bedd-f255e8d95141',
    undefined,
    'student',
  )
  expect(matched).toMatchObject({
    telegram: '@c3c60240_64a8_56df_bedd_f255e8d95141',
    portfolioUrl: 'https://example.test/portfolio',
  })
  await expect(
    getPublicProfile('c3c60240-64a8-56df-bedd-f255e8d95141', undefined, 'admin'),
  ).rejects.toMatchObject({
    status: 404,
  })
  mockMatches.clear()
  const after = await getPublicProfile('c3c60240-64a8-56df-bedd-f255e8d95141', undefined, 'student')
  expect(after).not.toHaveProperty('telegram')
  expect(after).not.toHaveProperty('portfolioUrl')
})

it('applies profile privacy to the public wire response and protects university fields', async () => {
  const { getPublicProfile, ownProfileApi } = await import('@/entities/profile')
  const own = await ownProfileApi.getOwn(undefined, 'student')
  const publicView = await getPublicProfile(own.userId, undefined, 'teacher')
  expect(publicView.academicGroup).toBe(own.academicGroup)
  expect(publicView).not.toHaveProperty('telegram')
  expect(publicView).not.toHaveProperty('email')
  await expect(
    apiClient.patch('/me/profile', { firstName: 'Чужое имя' }, student),
  ).rejects.toMatchObject({ status: 403 })
  await ownProfileApi.updatePrivacy({ showAcademicGroup: false }, undefined, 'student')
  expect(await getPublicProfile(own.userId, undefined, 'teacher')).not.toHaveProperty(
    'academicGroup',
  )
  await ownProfileApi.updatePrivacy({ profileAccess: 'MATCHES_ONLY' }, undefined, 'student')
  await expect(getPublicProfile(own.userId, undefined, 'teacher')).rejects.toMatchObject({
    status: 404,
  })
})
