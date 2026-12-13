import { delay, http, HttpResponse } from 'msw'

import type { Role } from '@/entities/session'

import { env } from '@/shared/config/env'

import {
  mockPrivacy,
  getMockNotificationSettings,
  saveMockNotificationSetting,
} from '../data/settings'

const baseUrl = env.apiUrl

const mockConfig = {
  failLoad: false,
  failSave: false,
  delay: 500,
}

function getRole(request: Request): Role | null {
  const role = request.headers.get('X-Demo-Role')

  if (role === 'student' || role === 'teacher' || role === 'admin') {
    return role
  }

  return null
}

function settingsError(status: number, code: string, message: string) {
  return HttpResponse.json(
    {
      error: {
        code,
        message,
      },
    },
    { status },
  )
}

function unauthorized() {
  return settingsError(401, 'UNAUTHORIZED', 'Необходима авторизация')
}

function unavailable() {
  return settingsError(503, 'SERVICE_UNAVAILABLE', 'Сервис настроек временно недоступен')
}

function validationError() {
  return settingsError(422, 'VALIDATION_ERROR', 'Некорректное значение настройки')
}

export const settingsHandlers = [
  // Profile privacy
  http.patch(`${baseUrl}/me/profile/privacy`, async ({ request }) => {
    await delay(mockConfig.delay)

    const role = getRole(request)

    if (!role) return unauthorized()

    if (mockConfig.failSave) {
      return unavailable()
    }

    const raw: unknown = await request.json().catch(() => null)

    if (!raw || typeof raw !== 'object') {
      return validationError()
    }

    const keys = Object.keys(raw)
    if (
      !keys.length ||
      keys.some((key) => !['discoveryEnabled', 'showAcademicGroup', 'profileAccess'].includes(key))
    )
      return validationError()
    const privacy = { ...mockPrivacy[role] }
    if ('discoveryEnabled' in raw) {
      if (typeof raw.discoveryEnabled !== 'boolean') return validationError()
      privacy.discoveryEnabled = raw.discoveryEnabled
    }
    if ('showAcademicGroup' in raw) {
      if (typeof raw.showAcademicGroup !== 'boolean') return validationError()
      privacy.showAcademicGroup = raw.showAcademicGroup
    }
    if ('profileAccess' in raw) {
      if (raw.profileAccess !== 'LINKS' && raw.profileAccess !== 'MATCHES_ONLY')
        return validationError()
      privacy.profileAccess = raw.profileAccess
    }
    mockPrivacy[role] = privacy

    return HttpResponse.json(privacy)
  }),

  // Notification settings
  http.get(`${baseUrl}/me/notification-settings`, async ({ request }) => {
    await delay(mockConfig.delay)

    const role = getRole(request)

    if (!role) return unauthorized()

    if (mockConfig.failLoad) {
      return unavailable()
    }

    return HttpResponse.json(getMockNotificationSettings(role))
  }),

  // Update notification category
  http.put(`${baseUrl}/me/notification-settings/:categoryCode`, async ({ request, params }) => {
    await delay(mockConfig.delay)

    const role = getRole(request)

    if (!role) return unauthorized()

    if (mockConfig.failSave) {
      return unavailable()
    }

    const setting = getMockNotificationSettings(role).items.find(
      (item) => item.categoryCode === String(params.categoryCode),
    )

    if (!setting) {
      return settingsError(404, 'NOT_FOUND', 'Категория не найдена')
    }

    const body = (await request.json().catch(() => null)) as {
      enabled?: unknown
    } | null

    if (typeof body?.enabled !== 'boolean') {
      return validationError()
    }

    setting.enabled = body.enabled
    saveMockNotificationSetting(role, setting.categoryCode, body.enabled)

    return HttpResponse.json(setting)
  }),
]
