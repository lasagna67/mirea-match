import { http, HttpResponse } from 'msw'

import type { NotificationPage } from '@/entities/notification'

import { mockNotifications, mockNotificationReads } from '../data/notifications'
import { mockPage } from '../data/page'
import { mockDemoRole, mockProfileError } from './catalog'

export const notificationHandlers = [
  http.put('/api/v1/notifications/read-all', ({ request }) => {
    const role = mockDemoRole(request)
    if (!role) return mockProfileError(401, 'UNAUTHENTICATED', 'Необходимо войти в аккаунт')
    const reads = { ...mockNotificationReads.get(role) }
    const now = new Date().toISOString()
    for (const notification of mockNotifications) {
      reads[notification.notificationId] ??= notification.readAt ?? now
    }
    mockNotificationReads.set(role, reads)
    return new HttpResponse(null, { status: 204 })
  }),
  http.put('/api/v1/notifications/:notificationId/read', ({ request, params }) => {
    const role = mockDemoRole(request)
    if (!role) return mockProfileError(401, 'UNAUTHENTICATED', 'Необходимо войти в аккаунт')
    const notification = mockNotifications.find(
      (item) => item.notificationId === params.notificationId,
    )
    if (!notification) return mockProfileError(404, 'NOT_FOUND', 'Уведомление не найдено')
    const reads = { ...mockNotificationReads.get(role) }
    reads[notification.notificationId] ??= notification.readAt ?? new Date().toISOString()
    mockNotificationReads.set(role, reads)
    return new HttpResponse(null, { status: 204 })
  }),
  http.get('/api/v1/notifications', async ({ request }) => {
    const role = mockDemoRole(request)
    if (!role) return mockProfileError(401, 'UNAUTHENTICATED', 'Необходимо войти в аккаунт')
    const items = mockNotifications.map((notification) => ({
      ...notification,
      readAt: mockNotificationReads.get(role)?.[notification.notificationId] ?? notification.readAt,
    }))
    const url = new URL(request.url)
    const unread = url.searchParams.get('unread')
    if (unread !== null && unread !== 'true' && unread !== 'false') {
      return mockProfileError(400, 'BAD_REQUEST', 'Некорректный фильтр прочитанности')
    }
    const response = mockPage(
      items,
      url,
      role,
      (notification) => notification.notificationId,
      (notification) => unread !== 'true' || notification.readAt === null,
    )
    if (response.status !== 200) return response
    const page = (await response.json()) as Omit<NotificationPage, 'unreadCount'>
    return HttpResponse.json<NotificationPage>({
      ...page,
      unreadCount: items.filter((notification) => notification.readAt === null).length,
    })
  }),
]
