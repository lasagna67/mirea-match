import { apiClient } from '@/shared/api'
import { env } from '@/shared/config/env'

import type {
  AdminReport,
  AdminReportPage,
  CreateReport,
  ReportReceipt,
  ReportStatus,
  UpdateReportStatus,
} from '../model/types'

function getDemoHeaders(role: string) {
  return env.enableMocks ? { 'X-Demo-Role': role } : undefined
}

export const reportApi = {
  async create(role: string, input: CreateReport): Promise<ReportReceipt> {
    const { data } = await apiClient.post<ReportReceipt>('/reports', input, {
      headers: getDemoHeaders(role),
    })

    return data
  },

  async getList(
    role: string,
    status?: ReportStatus,
    signal?: AbortSignal,
  ): Promise<AdminReportPage> {
    const { data } = await apiClient.get<AdminReportPage>('/admin/reports', {
      params: status ? { status } : {},
      signal,
      headers: getDemoHeaders(role),
    })

    return data
  },

  async getById(role: string, reportId: string, signal?: AbortSignal): Promise<AdminReport> {
    const { data } = await apiClient.get<AdminReport>(
      `/admin/reports/${encodeURIComponent(reportId)}`,
      {
        signal,
        headers: getDemoHeaders(role),
      },
    )

    return data
  },

  async updateStatus(
    role: string,
    reportId: string,
    input: UpdateReportStatus,
  ): Promise<AdminReport> {
    const { data } = await apiClient.patch<AdminReport>(
      `/admin/reports/${encodeURIComponent(reportId)}`,
      input,
      {
        headers: getDemoHeaders(role),
      },
    )

    return data
  },
}
