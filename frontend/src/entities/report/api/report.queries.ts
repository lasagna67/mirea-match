import { queryOptions } from '@tanstack/react-query'

import { reportApi } from './report.api'

import type { ReportStatus } from '../model/types'

export const reportKeys = {
  all: ['reports'] as const,

  lists: () => [...reportKeys.all, 'list'] as const,

  list: (status?: ReportStatus) => [...reportKeys.lists(), status ?? 'all'] as const,

  detail: (reportId: string) => [...reportKeys.all, 'detail', reportId] as const,
}

export const reportQueries = {
  list: (role: string | null, status?: ReportStatus) =>
    queryOptions({
      queryKey: reportKeys.list(status),

      queryFn: ({ signal }) => reportApi.getList(role ?? '', status, signal),

      enabled: role === 'admin',
    }),

  detail: (role: string | null, reportId: string) =>
    queryOptions({
      queryKey: reportKeys.detail(reportId),

      queryFn: ({ signal }) => reportApi.getById(role ?? '', reportId, signal),

      enabled: role === 'admin' && Boolean(reportId),
    }),
}
