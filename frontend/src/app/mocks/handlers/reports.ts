import { delay, http, HttpResponse } from 'msw'

import {
  reportDescriptionLimit,
  isReportReason,
  isReportStatus,
  reportTransitions,
} from '@/entities/report'

import type { AdminReport, AdminReportPage, ReportReceipt } from '@/entities/report'

import type { Role } from '@/entities/session'

import { env } from '@/shared/config/env'

import { mockProfiles } from '../data/profiles'
import { mockCandidates } from '../data/candidates'
import { mockReportAttempts, mockReports } from '../data/reports'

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
      !isReportReason(body.reasonCode)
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
    const nowTime = Date.now()
    const windowMs = 60 * 60 * 1000
    const attempts =
      mockReportAttempts.get(reporterUserId)?.filter((time) => time + windowMs > nowTime) ?? []
    const oldest = attempts[0]
    if (attempts.length >= 5 && oldest !== undefined) {
      return HttpResponse.json(
        { error: { code: 'RATE_LIMITED', message: 'Лимит жалоб исчерпан' } },
        {
          status: 429,
          headers: { 'Retry-After': String(Math.ceil((oldest + windowMs - nowTime) / 1000)) },
        },
      )
    }
    mockReportAttempts.set(reporterUserId, [...attempts, nowTime])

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

    const query = new URL(request.url).searchParams
    const status = query.get('status')
    const limit = Number(query.get('limit') ?? 20)
    const cursor = query.get('cursor')

    if (status !== null && !isReportStatus(status)) {
      return reportError(400, 'BAD_REQUEST', 'Неизвестный статус')
    }

    if (!Number.isInteger(limit) || limit < 1 || limit > 100) {
      return reportError(400, 'BAD_REQUEST', 'Некорректный размер страницы')
    }

    const ordered = Array.from(mockReports.values())
      .filter((report) => !status || report.status === status)
      .sort(
        (a, b) =>
          Date.parse(b.createdAt) - Date.parse(a.createdAt) || b.reportId.localeCompare(a.reportId),
      )

    const anchor = cursor && mockReports.get(cursor)
    if (cursor !== null && !anchor) {
      return reportError(400, 'BAD_REQUEST', 'Некорректный курсор')
    }

    const remaining = anchor
      ? ordered.filter(
          (report) =>
            report.createdAt < anchor.createdAt ||
            (report.createdAt === anchor.createdAt &&
              report.reportId.localeCompare(anchor.reportId) < 0),
        )
      : ordered
    const items = remaining.slice(0, limit)

    return HttpResponse.json({
      items,
      nextCursor: remaining.length > limit ? (items.at(-1)?.reportId ?? null) : null,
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

    const body: unknown = await request.json().catch(() => null)
    if (
      !body ||
      typeof body !== 'object' ||
      !('status' in body) ||
      Object.keys(body).some((key) => key !== 'status') ||
      !isReportStatus(body.status)
    ) {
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
