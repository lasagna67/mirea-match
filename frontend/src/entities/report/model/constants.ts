import type { ReportReasonCode, ReportStatus } from './types'

export const reportDescriptionLimit = 1000

export const reportReasons = [
  { code: 'spam', label: 'Спам' },
  { code: 'insult', label: 'Оскорбления' },
  { code: 'fake_profile', label: 'Поддельный профиль' },
  {
    code: 'inappropriate_content',
    label: 'Неприемлемый контент',
  },
  { code: 'other', label: 'Другое' },
] as const satisfies readonly { code: ReportReasonCode; label: string }[]

export const reportStatusLabels: Record<ReportStatus, string> = {
  OPEN: 'Новая',
  IN_REVIEW: 'На рассмотрении',
  RESOLVED: 'Рассмотрена',
  DISMISSED: 'Отклонена',
}

export const reportTransitions: Record<ReportStatus, ReportStatus[]> = {
  OPEN: ['IN_REVIEW', 'RESOLVED', 'DISMISSED'],

  IN_REVIEW: ['RESOLVED', 'DISMISSED'],

  RESOLVED: [],

  DISMISSED: [],
}

export function getReportReasonLabel(code: string) {
  return reportReasons.find((reason) => reason.code === code)?.label ?? code
}

export function isReportReason(value: string): value is ReportReasonCode {
  return reportReasons.some(({ code }) => code === value)
}

export const reportStatuses = [
  'OPEN',
  'IN_REVIEW',
  'RESOLVED',
  'DISMISSED',
] as const satisfies readonly ReportStatus[]

export function isReportStatus(value: unknown): value is ReportStatus {
  return reportStatuses.some((status) => status === value)
}
