import { afterEach, expect, it, vi } from 'vitest'
import { useSessionStore } from '@/entities/session'
import { notificationKeys, notificationPollingInterval } from './notification.queries'

afterEach(() => vi.restoreAllMocks())

it('isolates settings, feed and unread count between accounts', () => {
  expect(notificationKeys.settings(null, 'a')).not.toEqual(notificationKeys.settings(null, 'b'))
  expect(notificationKeys.list('a')).not.toEqual(notificationKeys.list('b'))
  expect(notificationKeys.unreadCount('a')).not.toEqual(notificationKeys.unreadCount('b'))
})

it('polls only the visible authenticated account and stops during logout', () => {
  const account = {
    userId: 'a',
    email: 'a@example.test',
    role: 'STUDENT',
    profileState: 'COMPLETE',
  } as const
  useSessionStore.setState({ status: 'authenticated', account, loggingOut: false })
  vi.spyOn(document, 'visibilityState', 'get').mockReturnValue('visible')
  expect(notificationPollingInterval('a')).toBe(15000)
  expect(notificationPollingInterval('b')).toBe(false)
  useSessionStore.setState({ loggingOut: true })
  expect(notificationPollingInterval('a')).toBe(false)
  useSessionStore.setState({ loggingOut: false })
  vi.spyOn(document, 'visibilityState', 'get').mockReturnValue('hidden')
  expect(notificationPollingInterval('a')).toBe(false)
  useSessionStore.setState({ status: 'unauthenticated', account: null })
  expect(notificationPollingInterval('a')).toBe(false)
})
