import { infiniteQueryOptions, queryOptions } from '@tanstack/react-query'

import { reportApi } from './report.api'

import type { ReportStatus } from '../model/types'

export const reportKeys = {
  all: ['reports'] as const,
  account: (accountId: string) => [...reportKeys.all, accountId] as const,
  lists: (accountId: string) => [...reportKeys.account(accountId), 'list'] as const,
  list: (accountId: string, status?: ReportStatus) =>
    [...reportKeys.lists(accountId), { status }] as const,
  detail: (accountId: string, reportId: string) =>
    [...reportKeys.account(accountId), 'detail', reportId] as const,
}

export const reportQueries = {
  list: (accountId: string, demoRole: string | null, status?: ReportStatus) =>
    infiniteQueryOptions({
      queryKey: reportKeys.list(accountId, status),
      queryFn: ({ pageParam, signal }) =>
        reportApi.getList(demoRole, { status, cursor: pageParam }, signal),
      initialPageParam: undefined as string | undefined,
      getNextPageParam: (page) => page.nextCursor ?? undefined,
      enabled: Boolean(accountId),
      retry: false,
    }),

  detail: (accountId: string, demoRole: string | null, reportId: string) =>
    queryOptions({
      queryKey: reportKeys.detail(accountId, reportId),
      queryFn: ({ signal }) => reportApi.getById(demoRole, reportId, signal),
      enabled: Boolean(accountId && reportId),
      retry: false,
    }),
}
