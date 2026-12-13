import { act, screen, within } from '@testing-library/react'
import { expect, it, vi } from 'vitest'

import { routes } from '@/app/router/routes'
import { renderWithProviders } from '@/app/testing/render-with-providers'
import { notificationApi } from '@/entities/notification'
import { useDemoSessionStore } from '@/entities/session'
import { apiClient } from '@/shared/api'

import { mockCandidates } from '../data/candidates'
import { createMockChat } from '../data/chats'
import { mockProfiles } from '../data/profiles'
import { mockIncomingLikes } from '../data/swipes'
import {
  getMockNotificationSettings,
  mockNotificationSettings,
  saveMockNotificationSetting,
} from '../data/settings'
import {
  listMockNotifications,
  listenMockNotifications,
  mockGeneratedNotifications,
  mockNotificationReads,
  notifyMockUser,
  setMockNotificationRead,
} from '../data/notifications'
import { saveMessage } from './chats'

const student = mockProfiles.student.userId
const teacher = mockProfiles.teacher.userId
const admin = mockProfiles.admin.userId
const headers = { 'X-Demo-Role': 'student' }
const generated = (userId: string) =>
  listMockNotifications(userId).filter((item) => !item.notificationId.startsWith('cbd8e3dc-'))

it('generates a like for its recipient, a match for both users and cancellation only for the peer', async () => {
  const peer = [...mockIncomingLikes][0]
  const swipe = () => apiClient.put(`/me/swipes/${peer}`, { decision: 'LIKE' }, { headers })
  const { data: result } = await swipe()
  await swipe()
  expect(
    generated(peer)
      .map((item) => item.categoryCode)
      .sort(),
  ).toEqual(['new_like', 'new_match'])
  expect(generated(student).map((item) => item.categoryCode)).toEqual(['new_match'])
  expect(generated(teacher)).toHaveLength(0)
  for (let attempt = 0; attempt < 2; attempt++) {
    await apiClient.patch(`/matches/${result.match.matchId}`, { status: 'CANCELED' }, { headers })
  }
  expect(generated(peer).filter((item) => item.categoryCode === 'match_cancelled')).toHaveLength(1)
  expect(generated(student).some((item) => item.categoryCode === 'match_cancelled')).toBe(false)
  expect((await notificationApi.getList({}, undefined, 'student')).unreadCount).toBe(2)
})

it('notifies only the recipient of a newly saved incoming message and deduplicates delivery', () => {
  const { chat } = createMockChat(
    'teacher',
    { userId: student, displayName: 'Студент' },
    { eventId: 'event' },
  )
  const message = {
    messageId: crypto.randomUUID(),
    clientMessageId: crypto.randomUUID(),
    chatId: chat.chatId,
    senderUserId: teacher,
    text: 'Встречаемся завтра',
    sentAt: new Date().toISOString(),
  }
  saveMessage(
    message,
    JSON.stringify({
      type: 'message.new',
      payload: { ...message, client_message_id: message.clientMessageId },
    }),
  )
  saveMessage(
    message,
    JSON.stringify({
      type: 'message.new',
      payload: { ...message, client_message_id: message.clientMessageId },
    }),
  )
  expect(generated(student)).toEqual([
    expect.objectContaining({
      categoryCode: 'new_message',
      content: message.text,
      payload: { chatId: chat.chatId, messageId: message.messageId, userId: teacher },
    }),
  ])
  expect(generated(teacher)).toHaveLength(0)
  expect(generated(admin)).toHaveLength(0)
})

it('notifies the other accounts on publication, honors settings and does not notify on edit or retry', async () => {
  vi.setSystemTime(new Date('2027-01-10T12:00:00Z'))
  mockNotificationSettings.admin.items.find((item) => item.categoryCode === 'new_event')!.enabled =
    false
  const body = {
    title: 'Новая встреча',
    description: 'Обсуждение проектов',
    date: '2027-01-26',
    isTag: false,
    tagIds: [],
  }
  const config = {
    headers: { 'X-Demo-Role': 'teacher', 'Idempotency-Key': 'notification-publication' },
  }
  const { data: event } = await apiClient.post('/events', body, config)
  await apiClient.post('/events', body, config)
  await apiClient.patch(`/events/${event.eventId}`, { title: 'Обновлённая встреча' }, config)
  expect(generated(student)).toHaveLength(1)
  expect(generated(student)[0]).toMatchObject({
    categoryCode: 'new_event',
    content: body.title,
    payload: { eventId: event.eventId, userId: teacher },
  })
  expect(generated(admin)).toHaveLength(0)
  expect(generated(teacher)).toHaveLength(0)
})

it('persists notifications, deduplication, read state and category settings across storage reloads', async () => {
  vi.stubEnv('MODE', 'development')
  try {
    const notice = {
      categoryCode: 'new_like' as const,
      title: 'Новый лайк',
      payload: { userId: mockCandidates[0].profile.userId },
    }
    notifyMockUser(student, 'persistent-like', notice)
    const item = generated(student)[0]
    setMockNotificationRead(student, item.notificationId)
    saveMockNotificationSetting('student', 'new_like', false)
    mockGeneratedNotifications.clear()
    mockNotificationReads.clear()
    expect(generated(student)).toEqual([
      expect.objectContaining({ notificationId: item.notificationId, readAt: expect.any(String) }),
    ])
    expect(
      getMockNotificationSettings('student').items.find((item) => item.categoryCode === 'new_like')
        ?.enabled,
    ).toBe(false)
    notifyMockUser(student, 'persistent-like', notice)
    notifyMockUser(student, 'disabled-like', notice)
    expect(generated(student)).toHaveLength(1)
    saveMockNotificationSetting('student', 'new_like', true)
    notifyMockUser(student, 'disabled-like', notice)
    expect(generated(student)).toHaveLength(1)
    expect(generated(teacher)).toHaveLength(0)
    expect((await notificationApi.getList({}, undefined, 'student')).unreadCount).toBe(1)
  } finally {
    vi.unstubAllEnvs()
  }
})

it('refreshes the mounted Bell and feed after business notifications and isolates the other account', async () => {
  useDemoSessionStore.getState().login('student')
  const { user } = renderWithProviders(null, { routes, path: '/search' })
  const bell = await screen.findByRole('link', { name: 'Уведомления' })
  expect(await within(bell).findByText('1')).toBeVisible()
  act(() =>
    notifyMockUser(student, 'live-like', {
      categoryCode: 'new_like',
      title: 'Входящий лайк',
      payload: {},
    }),
  )
  expect(await within(bell).findByText('2')).toBeVisible()
  act(() =>
    notifyMockUser(teacher, 'other-like', {
      categoryCode: 'new_like',
      title: 'Чужой лайк',
      payload: {},
    }),
  )
  expect(within(bell).getByText('2')).toBeVisible()
  await user.click(bell)
  expect(await screen.findByRole('heading', { name: 'Входящий лайк' })).toBeVisible()
  act(() =>
    notifyMockUser(student, 'live-event', {
      categoryCode: 'new_event',
      title: 'Новое событие в ленте',
      payload: {},
    }),
  )
  expect(await screen.findByRole('heading', { name: 'Новое событие в ленте' })).toBeVisible()
  expect(screen.queryByRole('heading', { name: 'Чужой лайк' })).not.toBeInTheDocument()
})

it('delivers cross-tab notifications and removes BroadcastChannel listeners on cleanup', async () => {
  class Channel extends EventTarget {
    static instances: Channel[] = []
    close = vi.fn()
    postMessage = vi.fn()
    name: string
    constructor(name: string) {
      super()
      this.name = name
      Channel.instances.push(this)
    }
  }
  vi.stubEnv('MODE', 'development')
  vi.stubGlobal('BroadcastChannel', Channel)
  try {
    const listener = vi.fn()
    const dispose = listenMockNotifications(listener)
    const channel = Channel.instances[0]
    localStorage.setItem(
      `mirea-mock-notifications:${teacher}/remote`,
      JSON.stringify({
        notificationId: crypto.randomUUID(),
        categoryCode: 'new_message',
        title: 'Сообщение из другой вкладки',
        payload: {},
        createdAt: new Date().toISOString(),
        readAt: null,
      }),
    )
    channel.dispatchEvent(new MessageEvent('message', { data: teacher }))
    expect(generated(teacher)[0].title).toBe('Сообщение из другой вкладки')
    expect(generated(student)).toHaveLength(0)
    expect(listener).toHaveBeenCalledExactlyOnceWith(teacher)
    dispose()
    expect(channel.close).toHaveBeenCalledTimes(1)
    channel.dispatchEvent(new MessageEvent('message', { data: teacher }))
    act(() => setMockNotificationRead(student))
    expect(listener).toHaveBeenCalledTimes(1)
  } finally {
    vi.unstubAllGlobals()
    vi.unstubAllEnvs()
  }
})
