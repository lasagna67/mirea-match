import type { ProfilePrivacy } from '@/entities/profile'

import type { NotificationSettings } from '@/entities/notification'

import type { Role } from '@/entities/session'

function createPrivacy(): ProfilePrivacy {
  return {
    discoveryEnabled: true,
    showAcademicGroup: true,
    profileAccess: 'LINKS',
  }
}

function createNotificationSettings(): NotificationSettings {
  return {
    items: [
      { categoryCode: 'new_like', title: 'Новые лайки', enabled: true, defaultEnabled: true },
      {
        categoryCode: 'match_cancelled',
        title: 'Отмена мэтча',
        enabled: true,
        defaultEnabled: true,
      },
      {
        categoryCode: 'new_match',
        title: 'Новые мэтчи',
        enabled: true,
        defaultEnabled: true,
      },
      {
        categoryCode: 'new_message',
        title: 'Новые сообщения',
        enabled: true,
        defaultEnabled: true,
      },
      {
        categoryCode: 'new_event',
        title: 'Новые мероприятия',
        enabled: true,
        defaultEnabled: true,
      },
    ],
  }
}

export const mockPrivacy: Record<Role, ProfilePrivacy> = {
  student: createPrivacy(),
  teacher: createPrivacy(),
  admin: createPrivacy(),
}

export const mockNotificationSettings: Record<Role, NotificationSettings> = {
  student: createNotificationSettings(),
  teacher: createNotificationSettings(),
  admin: createNotificationSettings(),
}

export function getMockNotificationSettings(role: Role) {
  if (import.meta.env.MODE !== 'test' && typeof localStorage !== 'undefined') {
    for (const setting of mockNotificationSettings[role].items) {
      const stored = localStorage.getItem(
        `mirea-mock-notification-setting:${role}/${setting.categoryCode}`,
      )
      if (stored === 'true' || stored === 'false') setting.enabled = stored === 'true'
    }
  }
  return mockNotificationSettings[role]
}

export function saveMockNotificationSetting(role: Role, category: string, enabled: boolean) {
  if (import.meta.env.MODE !== 'test' && typeof localStorage !== 'undefined') {
    localStorage.setItem(`mirea-mock-notification-setting:${role}/${category}`, String(enabled))
  }
}
