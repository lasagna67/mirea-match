import { apiClient } from '@/shared/api'

import type { operations } from '@/shared/api'

import type { NotificationListParams } from '../model/types'

export const notificationApi = {
  async markRead(
    notificationId:
      operations['markNotificationRead']['parameters']['path']['notificationId'] | undefined,
    signal?: AbortSignal,
    demoRole?: string,
  ) {
    await apiClient.put<void>(
      notificationId === undefined
        ? '/notifications/read-all'
        : `/notifications/${encodeURIComponent(notificationId)}/read`,
      undefined,
      { signal, headers: demoRole ? { 'X-Demo-Role': demoRole } : undefined },
    )
  },

  async getList(params: NotificationListParams = {}, signal?: AbortSignal, demoRole?: string) {
    const { data } = await apiClient.get<
      operations['listNotifications']['responses'][200]['content']['application/json']
    >('/notifications', {
      params,
      signal,
      headers: demoRole ? { 'X-Demo-Role': demoRole } : undefined,
    })
    return data
  },

  async getSettings(role: string, signal?: AbortSignal) {
    const { data } = await apiClient.get<
      operations['listNotificationSettings']['responses'][200]['content']['application/json']
    >('/me/notification-settings', {
      signal,
      headers: role ? { 'X-Demo-Role': role } : undefined,
    })

    return data
  },

  async setEnabled(
    role: string,
    categoryCode: operations['setNotificationEnabled']['parameters']['path']['categoryCode'],
    input: operations['setNotificationEnabled']['requestBody']['content']['application/json'],
    signal?: AbortSignal,
  ) {
    const { data } = await apiClient.put<
      operations['setNotificationEnabled']['responses'][200]['content']['application/json']
    >(`/me/notification-settings/${encodeURIComponent(categoryCode)}`, input, {
      signal,
      headers: role ? { 'X-Demo-Role': role } : undefined,
    })

    return data
  },
}
