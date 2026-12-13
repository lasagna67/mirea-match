import { http, HttpResponse } from 'msw'

import type { NotificationPage } from '@/entities/notification'

import { listMockNotifications, setMockNotificationRead } from '../data/notifications'
import { mockProfiles } from '../data/profiles'
import { mockPage } from '../data/page'
import { mockDemoRole, mockProfileError } from './catalog'

export const notificationHandlers = [
  http.put('/api/v1/notifications/read-all', ({ request }) => {
    const role = mockDemoRole(request)
    if (!role) return mockProfileError(401, 'UNAUTHENTICATED', 'Необходимо войти в аккаунт')
    setMockNotificationRead(mockProfiles[role].userId)
    return new HttpResponse(null, { status: 204 })
  }),
  http.put('/api/v1/notifications/:notificationId/read', ({ request, params }) => {
    const role = mockDemoRole(request)
    if (!role) return mockProfileError(401, 'UNAUTHENTICATED', 'Необходимо войти в аккаунт')
    const notification = listMockNotifications(mockProfiles[role].userId).find(
      (item) => item.notificationId === params.notificationId,
    )
    if (!notification) return mockProfileError(404, 'NOT_FOUND', 'Уведомление не найдено')
    setMockNotificationRead(mockProfiles[role].userId, notification.notificationId)
    return new HttpResponse(null, { status: 204 })
  }),
  http.get('/api/v1/notifications', async ({ request }) => {
    const role = mockDemoRole(request)
    if (!role) return mockProfileError(401, 'UNAUTHENTICATED', 'Необходимо войти в аккаунт')
    const items = listMockNotifications(mockProfiles[role].userId)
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
