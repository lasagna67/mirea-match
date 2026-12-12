import { apiClient } from '@/shared/api'

import type { operations, paths } from '@/shared/api'

import type { AdminReport, ReportView } from '../model/types'

const reportsPath = '/reports' satisfies keyof paths
const listPath = '/admin/reports' satisfies keyof paths
const detailPath = '/admin/reports/{reportId}' satisfies keyof paths

type ReportListParams = NonNullable<operations['listAdminReports']['parameters']['query']>

function demoHeaders(role: string | null) {
  return role ? { 'X-Demo-Role': role } : undefined
}

function toReportView(report: AdminReport): ReportView {
  const {
    reportId,
    reporterUserId,
    targetUserId,
    reasonCode,
    status,
    description,
    createdAt,
    updatedAt,
  } = report
  return {
    reportId,
    reporterUserId,
    targetUserId,
    reasonCode,
    status,
    description,
    createdAt,
    updatedAt,
  }
}

export const reportApi = {
  async create(
    role: string | null,
    {
      targetUserId,
      reasonCode,
      description,
    }: operations['createUserReport']['requestBody']['content']['application/json'],
    signal?: AbortSignal,
  ) {
    const { data } = await apiClient.post<
      operations['createUserReport']['responses'][201]['content']['application/json']
    >(
      reportsPath,
      { targetUserId, reasonCode, description },
      {
        signal,
        headers: demoHeaders(role),
      },
    )

    return data
  },

  async getList(role: string | null, params: ReportListParams, signal?: AbortSignal) {
    const { data } = await apiClient.get<
      operations['listAdminReports']['responses'][200]['content']['application/json']
    >(listPath, {
      params,
      signal,
      headers: demoHeaders(role),
    })

    return { items: data.items.map(toReportView), nextCursor: data.nextCursor }
  },

  async getById(
    role: string | null,
    reportId: operations['getAdminReport']['parameters']['path']['reportId'],
    signal?: AbortSignal,
  ) {
    const { data } = await apiClient.get<
      operations['getAdminReport']['responses'][200]['content']['application/json']
    >(detailPath.replace('{reportId}', encodeURIComponent(reportId)), {
      signal,
      headers: demoHeaders(role),
    })

    return toReportView(data)
  },

  async updateStatus(
    role: string | null,
    reportId: operations['updateAdminReportStatus']['parameters']['path']['reportId'],
    {
      status,
    }: Pick<
      operations['updateAdminReportStatus']['requestBody']['content']['application/json'],
      'status'
    >,
    signal?: AbortSignal,
  ) {
    const { data } = await apiClient.patch<
      operations['updateAdminReportStatus']['responses'][200]['content']['application/json']
    >(
      detailPath.replace('{reportId}', encodeURIComponent(reportId)),
      { status },
      {
        signal,
        headers: demoHeaders(role),
      },
    )

    return toReportView(data)
  },
}
