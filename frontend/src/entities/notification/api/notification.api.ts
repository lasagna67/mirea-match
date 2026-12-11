import { apiClient } from '@/shared/api'
import { env } from '@/shared/config/env'

import type {
  NotificationSetting,
  NotificationSettings,
  SetNotificationEnabled,
} from '../model/types'

function getDemoHeaders(role: string) {
  return env.enableMocks ? { 'X-Demo-Role': role } : undefined
}

export const notificationApi = {
  async getSettings(role: string, signal?: AbortSignal): Promise<NotificationSettings> {
    const { data } = await apiClient.get<NotificationSettings>('/me/notification-settings', {
      signal,
      headers: getDemoHeaders(role),
    })

    return data
  },

  async setEnabled(
    role: string,
    categoryCode: string,
    input: SetNotificationEnabled,
  ): Promise<NotificationSetting> {
    const { data } = await apiClient.put<NotificationSetting>(
      `/me/notification-settings/${encodeURIComponent(categoryCode)}`,
      input,
      {
        headers: getDemoHeaders(role),
      },
    )

    return data
  },
}
