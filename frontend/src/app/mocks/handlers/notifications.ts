import { http, HttpResponse } from 'msw'

import type { NotificationPage } from '@/entities/notification'

import { mockNotifications } from '../data/notifications'
import { mockPage } from '../data/page'
import { mockDemoRole, mockProfileError } from './catalog'

export const notificationHandlers = [
  http.get('/api/v1/notifications', async ({ request }) => {
    const role = mockDemoRole(request)
    if (!role) return mockProfileError(401, 'UNAUTHENTICATED', 'Необходимо войти в аккаунт')
    const url = new URL(request.url)
    const unread = url.searchParams.get('unread')
    if (unread !== null && unread !== 'true' && unread !== 'false') {
      return mockProfileError(400, 'BAD_REQUEST', 'Некорректный фильтр прочитанности')
    }
    const response = mockPage(
      mockNotifications,
      url,
      role,
      (notification) => notification.notificationId,
      (notification) => unread !== 'true' || notification.readAt === null,
    )
    if (response.status !== 200) return response
    const page = (await response.json()) as Omit<NotificationPage, 'unreadCount'>
    return HttpResponse.json<NotificationPage>({
      ...page,
      unreadCount: mockNotifications.filter((notification) => notification.readAt === null).length,
    })
  }),
]
