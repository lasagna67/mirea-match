import type { components } from '@/shared/api'

export type ReportStatus = components['schemas']['ReportStatus']

export type CreateReport = components['schemas']['CreateReport']

export type ReportReceipt = components['schemas']['ReportReceipt']

export type AdminReport = components['schemas']['AdminReport']

export type ReportView = Omit<AdminReport, 'resolutionNote'>

export type AdminReportPage = components['schemas']['AdminReportPage']

export type UpdateReportStatus = components['schemas']['UpdateReportStatus']
