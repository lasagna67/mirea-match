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
