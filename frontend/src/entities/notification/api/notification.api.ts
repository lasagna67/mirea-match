import { apiClient } from '@/shared/api'

import type { operations } from '@/shared/api'

export const notificationApi = {
  async getSettings(role: string, signal?: AbortSignal) {
    const { data } = await apiClient.get<
      operations['listNotificationSettings']['responses'][200]['content']['application/json']
    >('/me/notification-settings', {
      signal,
      headers: { 'X-Demo-Role': role },
    })

    return data
  },

  async setEnabled(
    role: string,
    categoryCode: operations['setNotificationEnabled']['parameters']['path']['categoryCode'],
    input: operations['setNotificationEnabled']['requestBody']['content']['application/json'],
  ) {
    const { data } = await apiClient.put<
      operations['setNotificationEnabled']['responses'][200]['content']['application/json']
    >(`/me/notification-settings/${encodeURIComponent(categoryCode)}`, input, {
      headers: { 'X-Demo-Role': role },
    })

    return data
  },
}
