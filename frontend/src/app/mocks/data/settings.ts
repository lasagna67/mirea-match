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
