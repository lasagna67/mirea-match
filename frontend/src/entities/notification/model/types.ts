import type { components, operations } from '@/shared/api'

export type NotificationCategoryCode = components['schemas']['NotificationCategoryCode']

export type NotificationSetting = components['schemas']['NotificationSetting']

export type NotificationSettings = components['schemas']['NotificationSettings']

export type SetNotificationEnabled = components['schemas']['SetNotificationEnabled']

export type Notification = components['schemas']['Notification']
export type NotificationPage = components['schemas']['NotificationPage']
export type NotificationListParams = NonNullable<
  operations['listNotifications']['parameters']['query']
>
