import { delay, http, HttpResponse } from 'msw'

import {
  reportDescriptionLimit,
  reportReasons,
  reportStatusLabels,
  reportTransitions,
} from '@/entities/report'

import type { AdminReport, AdminReportPage, ReportReceipt, ReportStatus } from '@/entities/report'

import type { Role } from '@/entities/session'

import { env } from '@/shared/config/env'

import { mockProfiles } from '../data/profiles'
import { mockCandidates } from '../data/candidates'
import { mockReports } from '../data/reports'

const baseUrl = env.apiUrl

const mockConfig = {
  failCreate: false,
  failList: false,
  failDetail: false,
  failUpdate: false,
  delay: 500,
}

function getRole(request: Request): Role | null {
  const role = request.headers.get('X-Demo-Role')

  if (role === 'student' || role === 'teacher' || role === 'admin') {
    return role
  }

  return null
}

function reportError(status: number, code: string, message: string) {
  return HttpResponse.json({ error: { code, message } }, { status })
}

function forbidden() {
  return reportError(403, 'FORBIDDEN', 'Недостаточно прав')
}

function unauthorized() {
  return reportError(401, 'UNAUTHORIZED', 'Необходима авторизация')
}

function unavailable() {
  return reportError(503, 'SERVICE_UNAVAILABLE', 'Сервис модерации временно недоступен')
}

function notFound() {
  return reportError(404, 'NOT_FOUND', 'Жалоба не найдена')
}

function validationError() {
  return reportError(422, 'VALIDATION_ERROR', 'Некорректные данные жалобы')
}

function isReportStatus(value: unknown): value is ReportStatus {
  return typeof value === 'string' && Object.keys(reportStatusLabels).includes(value)
}

export const reportHandlers = [
  // Create report
  http.post(`${baseUrl}/reports`, async ({ request }) => {
    await delay(mockConfig.delay)

    const role = getRole(request)

    if (!role) return unauthorized()

    if (mockConfig.failCreate) {
      return unavailable()
    }

    const raw: unknown = await request.json().catch(() => null)

    if (!raw || typeof raw !== 'object') {
      return validationError()
    }

    const body = raw as Record<string, unknown>

    if (
      typeof body.targetUserId !== 'string' ||
      typeof body.reasonCode !== 'string' ||
      !reportReasons.some((reason) => reason.code === body.reasonCode)
    ) {
      return validationError()
    }

    if (
      body.description !== undefined &&
      (typeof body.description !== 'string' ||
        Array.from(body.description).length > reportDescriptionLimit)
    ) {
      return validationError()
    }

    const reporterUserId = mockProfiles[role].userId

    if (body.targetUserId === reporterUserId) {
      return reportError(422, 'VALIDATION_ERROR', 'Нельзя пожаловаться на себя')
    }

    const targetExists =
      mockCandidates.some(({ profile }) => profile.userId === body.targetUserId) ||
      Object.values(mockProfiles).some((profile) => profile.userId === body.targetUserId)

    if (!targetExists) {
      return reportError(404, 'NOT_FOUND', 'Пользователь не найден')
    }

    const now = new Date().toISOString()

    const report: AdminReport = {
      reportId: crypto.randomUUID(),

      reporterUserId,

      targetUserId: body.targetUserId,

      reasonCode: body.reasonCode,

      description: typeof body.description === 'string' ? body.description.trim() : '',

      status: 'OPEN',

      createdAt: now,

      updatedAt: now,
    }

    mockReports.set(report.reportId, report)

    return HttpResponse.json(
      {
        reportId: report.reportId,
        status: report.status,
        createdAt: report.createdAt,
      } satisfies ReportReceipt,

      { status: 201 },
    )
  }),

  // Admin: get reports
  http.get(`${baseUrl}/admin/reports`, async ({ request }) => {
    await delay(mockConfig.delay)

    const role = getRole(request)

    if (!role) return unauthorized()
    if (role !== 'admin') return forbidden()

    if (mockConfig.failList) {
      return unavailable()
    }

    const status = new URL(request.url).searchParams.get('status')

    if (status !== null && !isReportStatus(status)) {
      return reportError(400, 'BAD_REQUEST', 'Неизвестный статус')
    }

    const items = Array.from(mockReports.values())
      .filter((report) => !status || report.status === status)
      .sort((a, b) => Date.parse(b.createdAt) - Date.parse(a.createdAt))

    return HttpResponse.json({
      items,
      nextCursor: null,
    } satisfies AdminReportPage)
  }),

  // Admin: get report details
  http.get(`${baseUrl}/admin/reports/:reportId`, async ({ request, params }) => {
    await delay(mockConfig.delay)

    const role = getRole(request)

    if (!role) return unauthorized()
    if (role !== 'admin') return forbidden()

    if (mockConfig.failDetail) {
      return unavailable()
    }

    const report = mockReports.get(String(params.reportId))

    if (!report) return notFound()

    return HttpResponse.json(report)
  }),

  // Admin: update report status
  http.patch(`${baseUrl}/admin/reports/:reportId`, async ({ request, params }) => {
    await delay(mockConfig.delay)

    const role = getRole(request)

    if (!role) return unauthorized()
    if (role !== 'admin') return forbidden()

    if (mockConfig.failUpdate) {
      return unavailable()
    }

    const report = mockReports.get(String(params.reportId))

    if (!report) return notFound()

    const body = (await request.json().catch(() => null)) as {
      status?: unknown
    } | null

    if (!isReportStatus(body?.status)) {
      return validationError()
    }

    // Повторное сохранение того же статуса.
    if (report.status === body.status) {
      return HttpResponse.json(report)
    }

    const allowed = reportTransitions[report.status]

    if (!allowed.includes(body.status)) {
      return reportError(409, 'CONFLICT', 'Недопустимый переход статуса')
    }

    report.status = body.status

    report.updatedAt = new Date().toISOString()

    return HttpResponse.json(report)
  }),
]
