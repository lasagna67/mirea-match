import { apiClient } from '@/shared/api'

import type { operations } from '@/shared/api'

export const reportApi = {
  async create(
    role: string,
    input: operations['createUserReport']['requestBody']['content']['application/json'],
  ) {
    const { data } = await apiClient.post<
      operations['createUserReport']['responses'][201]['content']['application/json']
    >('/reports', input, {
      headers: { 'X-Demo-Role': role },
    })

    return data
  },

  async getList(
    role: string,
    status?: NonNullable<operations['listAdminReports']['parameters']['query']>['status'],
    signal?: AbortSignal,
  ) {
    const { data } = await apiClient.get<
      operations['listAdminReports']['responses'][200]['content']['application/json']
    >('/admin/reports', {
      params: status ? { status } : {},
      signal,
      headers: { 'X-Demo-Role': role },
    })

    return data
  },

  async getById(
    role: string,
    reportId: operations['getAdminReport']['parameters']['path']['reportId'],
    signal?: AbortSignal,
  ) {
    const { data } = await apiClient.get<
      operations['getAdminReport']['responses'][200]['content']['application/json']
    >(`/admin/reports/${encodeURIComponent(reportId)}`, {
      signal,
      headers: { 'X-Demo-Role': role },
    })

    return data
  },

  async updateStatus(
    role: string,
    reportId: operations['updateAdminReportStatus']['parameters']['path']['reportId'],
    input: operations['updateAdminReportStatus']['requestBody']['content']['application/json'],
  ) {
    const { data } = await apiClient.patch<
      operations['updateAdminReportStatus']['responses'][200]['content']['application/json']
    >(`/admin/reports/${encodeURIComponent(reportId)}`, input, {
      headers: { 'X-Demo-Role': role },
    })

    return data
  },
}
