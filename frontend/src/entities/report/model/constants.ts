import type { ReportStatus } from './types'

export const reportReasons = [
  { code: 'spam', label: 'Спам' },
  { code: 'harassment', label: 'Оскорбления' },
  {
    code: 'inappropriate_content',
    label: 'Неприемлемый контент',
  },
  { code: 'other', label: 'Другое' },
] as const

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
