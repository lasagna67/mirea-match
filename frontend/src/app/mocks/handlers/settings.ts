import { delay, http, HttpResponse } from 'msw'

import type { Role } from '@/entities/session'

import { env } from '@/shared/config/env'

import { mockPrivacy, mockNotificationSettings } from '../data/settings'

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

    if (role !== 'student') {
      return settingsError(403, 'FORBIDDEN', 'Настройки анкеты недоступны')
    }

    if (mockConfig.failSave) {
      return unavailable()
    }

    const raw: unknown = await request.json().catch(() => null)

    if (!raw || typeof raw !== 'object') {
      return validationError()
    }

    const body = raw as Record<string, unknown>

    const keys = Object.keys(body)

    if (
      keys.length === 0 ||
      keys.some(
        (key) =>
          !['discoveryEnabled', 'showAcademicGroup'].includes(key) ||
          typeof body[key] !== 'boolean',
      )
    ) {
      return validationError()
    }

    const privacy = mockPrivacy[role]

    if (typeof body.discoveryEnabled === 'boolean') {
      privacy.discoveryEnabled = body.discoveryEnabled
    }

    if (typeof body.showAcademicGroup === 'boolean') {
      privacy.showAcademicGroup = body.showAcademicGroup
    }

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

    return HttpResponse.json(mockNotificationSettings[role])
  }),

  // Update notification category
  http.put(`${baseUrl}/me/notification-settings/:categoryCode`, async ({ request, params }) => {
    await delay(mockConfig.delay)

    const role = getRole(request)

    if (!role) return unauthorized()

    if (mockConfig.failSave) {
      return unavailable()
    }

    const setting = mockNotificationSettings[role].items.find(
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

    return HttpResponse.json(setting)
  }),
]
