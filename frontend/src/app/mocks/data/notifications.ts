import type { Role } from '@/entities/session'
import { mockProfiles } from './profiles'
import { getMockNotificationSettings } from './settings'
import type { Notification } from '@/entities/notification'

export const mockNotifications: Notification[] = [
  {
    notificationId: 'cbd8e3dc-22a3-4f48-a0b5-d35b8b8dfc95',
    categoryCode: 'new_event',
    title: 'Открыта регистрация на мероприятие',
    content: 'Присоединяйтесь к университетским мероприятиям.',
    payload: {},
    createdAt: '2026-12-09T10:00:00Z',
    readAt: null,
  },
  {
    notificationId: 'cbd8e3dc-22a3-4f48-a0b5-d35b8b8dfc94',
    categoryCode: 'new_message',
    title: 'Вам пришло сообщение',
    content: 'Откройте переписку, чтобы прочитать сообщение.',
    payload: {},
    createdAt: '2026-12-08T10:00:00Z',
    readAt: '2026-12-08T11:00:00Z',
  },
]

export const mockNotificationReads = new Map<string, Record<string, string>>()

export const mockGeneratedNotifications = new Map<string, Notification | null>()
const prefix = 'mirea-mock-notifications:'
const listeners = new Set<(userId: string) => void>()
const storageEnabled = () => import.meta.env.MODE !== 'test' && typeof localStorage !== 'undefined'

function readStored<T>(key: string, fallback: T): T {
  if (!storageEnabled()) return fallback
  try {
    return JSON.parse(localStorage.getItem(key) ?? 'null') ?? fallback
  } catch {
    return fallback
  }
}

function changed(userId: string) {
  for (const listener of listeners) listener(userId)
  if (storageEnabled() && typeof BroadcastChannel !== 'undefined') {
    const channel = new BroadcastChannel(prefix)
    channel.postMessage(userId)
    channel.close()
  }
}

export function listenMockNotifications(listener: (userId: string) => void) {
  listeners.add(listener)
  const channel =
    storageEnabled() && typeof BroadcastChannel !== 'undefined'
      ? new BroadcastChannel(prefix)
      : undefined
  const onMessage = ({ data }: MessageEvent<unknown>) => {
    if (typeof data === 'string') listener(data)
  }
  channel?.addEventListener('message', onMessage)
  return () => {
    listeners.delete(listener)
    channel?.removeEventListener('message', onMessage)
    channel?.close()
  }
}

// Read storage on each access so another tab can append entries without losing local events.
export function listMockNotifications(userId: string) {
  const generated = new Map(mockGeneratedNotifications)
  if (storageEnabled()) {
    for (let index = 0; index < localStorage.length; index++) {
      const key = localStorage.key(index)
      if (key?.startsWith(`${prefix}${userId}/`)) {
        const item = readStored<Notification | null>(key, null)
        if (item) generated.set(key, item)
      }
    }
  }
  const role = (Object.keys(mockProfiles) as Role[]).find(
    (role) => mockProfiles[role].userId === userId,
  )
  return [
    ...mockNotifications,
    ...[...generated]
      .filter(([key]) => key.startsWith(`${prefix}${userId}/`))
      .flatMap(([, item]) => (item ? [item] : [])),
  ]
    .map((item) => ({
      ...item,
      readAt: readStored<string | null>(
        `${prefix}read:${userId}/${item.notificationId}`,
        mockNotificationReads.get(role ?? userId)?.[item.notificationId] ?? item.readAt,
      ),
    }))
    .sort(
      (a, b) =>
        b.createdAt.localeCompare(a.createdAt) || b.notificationId.localeCompare(a.notificationId),
    )
}

export function setMockNotificationRead(userId: string, id?: string) {
  const role = (Object.keys(mockProfiles) as Role[]).find(
    (role) => mockProfiles[role].userId === userId,
  )
  const reads = { ...mockNotificationReads.get(role ?? userId) }
  for (const item of listMockNotifications(userId)) {
    if (id !== undefined && item.notificationId !== id) continue
    reads[item.notificationId] = item.readAt ?? new Date().toISOString()
    if (storageEnabled())
      localStorage.setItem(
        `${prefix}read:${userId}/${item.notificationId}`,
        JSON.stringify(reads[item.notificationId]),
      )
  }
  mockNotificationReads.set(role ?? userId, reads)
  changed(userId)
}

export function notifyMockUser(
  userId: string,
  eventKey: string,
  input: Pick<Notification, 'categoryCode' | 'title' | 'content' | 'payload'>,
) {
  const key = `${prefix}${userId}/${eventKey}`
  if (
    mockGeneratedNotifications.has(key) ||
    (storageEnabled() && localStorage.getItem(key) !== null)
  )
    return
  const role = (Object.keys(mockProfiles) as Role[]).find(
    (role) => mockProfiles[role].userId === userId,
  )
  const enabled =
    !role ||
    getMockNotificationSettings(role).items.find((item) => item.categoryCode === input.categoryCode)
      ?.enabled
  // Remember disabled events as well: retrying later must not deliver historical notifications.
  const item: Notification | null = !enabled
    ? null
    : {
        ...input,
        notificationId: crypto.randomUUID(),
        createdAt: new Date().toISOString(),
        readAt: null,
      }
  mockGeneratedNotifications.set(key, item)
  if (storageEnabled()) localStorage.setItem(key, JSON.stringify(item))
  if (item) changed(userId)
}
