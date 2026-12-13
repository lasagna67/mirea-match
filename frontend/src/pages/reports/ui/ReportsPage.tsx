import { useEffect, useRef, useState } from 'react'

import { useInfiniteQuery, useMutation, useQuery, useQueryClient } from '@tanstack/react-query'

import { Flag, X } from 'lucide-react'

import { Link, Navigate, useParams } from 'react-router'

import {
  reportApi,
  reportKeys,
  reportQueries,
  reportStatusLabels,
  reportTransitions,
  getReportReasonLabel,
  getReportErrorMessage,
  isReportStatus,
  reportStatuses,
} from '@/entities/report'

import type { ReportView, ReportStatus } from '@/entities/report'

import { realSessionRecovery, useDemoSessionStore, useSessionStore } from '@/entities/session'

import { normalizeApiError } from '@/shared/api'

import { Button } from '@/shared/ui/button'
import { Card } from '@/shared/ui/card'
import { PageHeader } from '@/shared/ui/page-header'

import { cn } from '@/shared/lib/cn'

const statusClasses: Record<ReportStatus, string> = {
  OPEN: 'bg-selected text-primary',

  IN_REVIEW: 'bg-tag text-secondary',

  RESOLVED: 'bg-surface text-success',

  DISMISSED: 'bg-error-background text-error',
}

function ReportStatusBadge({ status }: { status: ReportStatus }) {
  return (
    <span
      className={cn(
        'inline-flex rounded-full px-2.5 py-1 text-xs font-bold',
        statusClasses[status],
      )}
    >
      {reportStatusLabels[status]}
    </span>
  )
}

function formatDate(value: string) {
  return new Intl.DateTimeFormat('ru-RU', {
    dateStyle: 'medium',
    timeStyle: 'short',
  }).format(new Date(value))
}

export function ReportsPage({ real = false }: { real?: boolean }) {
  const account = useSessionStore((state) => state.account)
  const loggingOut = useSessionStore((state) => state.loggingOut)
  const role = useDemoSessionStore((state) => state.role)

  if (!real) {
    return role === 'admin' ? (
      <ReportsDashboard accountId="d48b72dd-f191-4d2a-abb8-13213955e998" demoRole={role} />
    ) : (
      <Navigate to="/events" replace />
    )
  }
  if (account?.role !== 'ADMIN' || loggingOut) return null
  return <ReportsDashboard key={account.userId} accountId={account.userId} demoRole={null} />
}

function ReportsDashboard({ accountId, demoRole }: { accountId: string; demoRole: string | null }) {
  const queryClient = useQueryClient()
  const { reportId: selectedId = '' } = useParams()
  const [status, setStatus] = useState<ReportStatus>()
  const locked = useRef(false)
  const detailTitle = useRef<HTMLHeadingElement>(null)
  const reports = useInfiniteQuery(reportQueries.list(accountId, demoRole, status))
  const selectedReport = useQuery(reportQueries.detail(accountId, demoRole, selectedId))
  const listErrorStatus = reports.isError ? normalizeApiError(reports.error).status : undefined
  const listData = listErrorStatus === 401 || listErrorStatus === 403 ? undefined : reports.data
  const items = listData?.pages.flatMap((page) => page.items) ?? []

  useEffect(() => {
    if (selectedId) detailTitle.current?.focus()
  }, [selectedId])

  function sessionIsCurrent(signal?: AbortSignal) {
    if (demoRole) return useDemoSessionStore.getState().role === demoRole
    const account = useSessionStore.getState().account
    return !signal?.aborted && account?.userId === accountId && account.role === 'ADMIN'
  }

  const updateStatus = useMutation({
    mutationFn: ({
      reportId,
      status,
      signal,
    }: {
      reportId: string
      status: ReportStatus
      signal?: AbortSignal
    }) => reportApi.updateStatus(demoRole, reportId, { status }, signal),
    retry: false,

    onSuccess: async (report, { signal }) => {
      if (!sessionIsCurrent(signal)) return
      const detailKey = reportKeys.detail(accountId, report.reportId)
      await queryClient.cancelQueries({ queryKey: detailKey })
      if (!sessionIsCurrent(signal)) return
      queryClient.setQueryData<ReportView>(detailKey, (current) =>
        current &&
        current.status !== report.status &&
        !reportTransitions[current.status].includes(report.status)
          ? current
          : report,
      )
      await refreshReports(report.reportId)
    },

    onError: async (error, { reportId, signal }) => {
      const status = normalizeApiError(error).status
      if (
        sessionIsCurrent(signal) &&
        (status === 409 || status === 404 || status === undefined || status >= 500)
      ) {
        await refreshReports(reportId)
      }
    },
    onSettled: () => {
      locked.current = false
    },
  })

  async function refreshReports(reportId: string) {
    await Promise.all([
      queryClient.invalidateQueries({ queryKey: reportKeys.detail(accountId, reportId) }),
      queryClient.invalidateQueries({ queryKey: reportKeys.lists(accountId) }),
    ])
  }

  function changeStatus(reportId: string, status: ReportStatus) {
    if (locked.current) return
    const session = demoRole ? undefined : realSessionRecovery.current()
    if (!demoRole && !session) return
    if (
      status !== 'IN_REVIEW' &&
      !window.confirm(
        status === 'RESOLVED' ? 'Завершить рассмотрение жалобы?' : 'Отклонить жалобу?',
      )
    )
      return

    locked.current = true
    updateStatus.mutate({ reportId, status, signal: session?.signal })
  }

  const detail = selectedReport.data

  return (
    <section className="min-h-full md:bg-surface">
      <PageHeader
        title="Модерация жалоб"
        className="md:mx-auto md:w-full md:max-w-content md:bg-transparent md:px-8 md:py-6"
      />

      <div className="mx-auto max-w-content space-y-4 px-4 pb-8 md:px-8">
        <div className={cn('flex flex-wrap items-center gap-3', selectedId && 'hidden lg:flex')}>
          <select
            aria-label="Фильтр по статусу"
            value={status ?? ''}
            onChange={(event) => {
              const value = event.target.value
              const nextStatus = isReportStatus(value) ? value : undefined
              if (nextStatus === status) return
              queryClient.removeQueries({
                queryKey: reportKeys.list(accountId, nextStatus),
                exact: true,
              })
              setStatus(nextStatus)
            }}
            className="rounded-button border border-border bg-background px-3 py-2 text-sm text-foreground"
          >
            <option value="">Все статусы</option>

            {reportStatuses.map((item) => (
              <option key={item} value={item}>
                {reportStatusLabels[item]}
              </option>
            ))}
          </select>
        </div>

        <div className="grid items-start gap-4 lg:grid-cols-[minmax(0,1fr)_380px]">
          {/* Report list */}
          <div className={cn('min-w-0 space-y-3', selectedId && 'hidden lg:block')}>
            {reports.isPending ? (
              <div role="status" aria-label="Загрузка жалоб" className="space-y-3">
                {Array.from({ length: 3 }, (_, index) => (
                  <div key={index} className="h-24 animate-pulse rounded-card bg-tag" />
                ))}
              </div>
            ) : reports.isError && !listData ? (
              <Card className="space-y-3">
                <p role="alert" className="text-sm text-error">
                  {getReportErrorMessage(reports.error, 'read')}
                </p>

                <Button onClick={() => void reports.refetch()}>Повторить</Button>
              </Card>
            ) : items.length ? (
              items.map((report) => (
                <Link
                  key={report.reportId}
                  to={`/reports/${encodeURIComponent(report.reportId)}`}
                  aria-current={selectedId === report.reportId ? 'page' : undefined}
                  className={cn(
                    'block w-full space-y-3 rounded-card border border-border bg-background p-4 text-left transition-colors',

                    selectedId === report.reportId && 'border-primary bg-selected',
                  )}
                >
                  <div className="flex flex-wrap items-center justify-between gap-2">
                    <h2 className="font-extrabold">{getReportReasonLabel(report.reasonCode)}</h2>

                    <ReportStatusBadge status={report.status} />
                  </div>

                  <p className="line-clamp-2 text-sm wrap-anywhere text-secondary">
                    {report.description || 'Без дополнительного описания'}
                  </p>

                  <ReportMetadata report={report} />
                </Link>
              ))
            ) : (
              <Card className="space-y-3 py-12 text-center">
                <Flag size={36} className="mx-auto text-muted" />

                <h2 className="font-extrabold">Жалоб нет</h2>

                <p className="text-sm text-muted">
                  {status ? 'Нет жалоб с выбранным статусом.' : 'Новые жалобы появятся здесь.'}
                </p>
              </Card>
            )}
            {reports.isError && listData && (
              <div className="space-y-2">
                <p role="alert" className="text-sm text-error">
                  {getReportErrorMessage(reports.error, 'read')}
                </p>
                {!reports.isFetchNextPageError && (
                  <Button onClick={() => void reports.refetch()}>Повторить</Button>
                )}
              </div>
            )}
            {listData && reports.hasNextPage && (
              <Button
                variant="secondary"
                disabled={reports.isFetching}
                loading={reports.isFetchingNextPage}
                onClick={() => void reports.fetchNextPage({ cancelRefetch: false })}
              >
                {reports.isFetchNextPageError ? 'Повторить загрузку' : 'Загрузить ещё жалобы'}
              </Button>
            )}
          </div>

          {/* Selected report */}
          <Card
            role={selectedId ? 'region' : undefined}
            aria-labelledby={selectedId ? 'report-detail-title' : undefined}
            className={cn('min-w-0 space-y-4', !selectedId && 'hidden lg:block')}
          >
            {!selectedId ? (
              <p className="py-8 text-center text-sm text-muted">Выбери жалобу для рассмотрения.</p>
            ) : (
              <>
                <div className="flex items-center justify-between gap-3">
                  <h2
                    ref={detailTitle}
                    id="report-detail-title"
                    tabIndex={-1}
                    className="font-extrabold"
                  >
                    Информация о жалобе
                  </h2>

                  <Link
                    to="/reports"
                    aria-label="К списку жалоб"
                    className="grid size-10 shrink-0 place-items-center text-muted"
                  >
                    <X size={20} />
                  </Link>
                </div>

                {selectedReport.isPending ? (
                  <div
                    role="status"
                    aria-label="Загрузка жалобы"
                    className="h-48 animate-pulse rounded-xl bg-tag"
                  />
                ) : selectedReport.isError ? (
                  <div className="space-y-3">
                    <p role="alert" className="text-sm text-error">
                      {getReportErrorMessage(selectedReport.error, 'read')}
                    </p>

                    {normalizeApiError(selectedReport.error).status !== 404 && (
                      <Button onClick={() => void selectedReport.refetch()}>Повторить</Button>
                    )}
                  </div>
                ) : detail ? (
                  <>
                    <ReportStatusBadge status={detail.status} />

                    <h3 className="text-xl font-extrabold">
                      {getReportReasonLabel(detail.reasonCode)}
                    </h3>

                    <ReportMetadata report={detail} />

                    <div className="h-px bg-border" />

                    <p className="text-sm wrap-break-word whitespace-pre-wrap text-secondary">
                      {detail.description || 'Описание отсутствует'}
                    </p>

                    <div className="space-y-2">
                      {reportTransitions[detail.status].map((nextStatus) => (
                        <Button
                          key={nextStatus}
                          variant={nextStatus === 'DISMISSED' ? 'secondary' : 'primary'}
                          className="w-full"
                          disabled={updateStatus.isPending || selectedReport.isFetching}
                          loading={
                            updateStatus.isPending && updateStatus.variables?.status === nextStatus
                          }
                          onClick={() => changeStatus(detail.reportId, nextStatus)}
                        >
                          {nextStatus === 'IN_REVIEW'
                            ? 'Взять в работу'
                            : nextStatus === 'RESOLVED'
                              ? 'Завершить рассмотрение'
                              : 'Отклонить жалобу'}
                        </Button>
                      ))}

                      {reportTransitions[detail.status].length === 0 && (
                        <p className="text-sm text-muted">Рассмотрение завершено.</p>
                      )}

                      {updateStatus.isError && updateStatus.variables?.reportId === selectedId && (
                        <p role="alert" className="text-sm text-error">
                          {getReportErrorMessage(updateStatus.error, 'update')}
                        </p>
                      )}
                    </div>
                  </>
                ) : null}
              </>
            )}
          </Card>
        </div>
      </div>
    </section>
  )
}

function ReportMetadata({ report }: { report: ReportView }) {
  return (
    <dl className="space-y-2 text-xs wrap-anywhere text-secondary">
      <div>
        <dt className="font-bold">ID жалобы</dt>
        <dd>{report.reportId}</dd>
      </div>
      <div>
        <dt className="font-bold">Автор жалобы</dt>
        <dd>{report.reporterUserId}</dd>
      </div>
      <div>
        <dt className="font-bold">На кого пожаловались</dt>
        <dd>{report.targetUserId}</dd>
      </div>
      <div>
        <dt className="font-bold">Дата создания</dt>
        <dd>
          <time dateTime={report.createdAt}>{formatDate(report.createdAt)}</time>
        </dd>
      </div>
      {report.updatedAt && (
        <div>
          <dt className="font-bold">Дата обновления</dt>
          <dd>
            <time dateTime={report.updatedAt}>{formatDate(report.updatedAt)}</time>
          </dd>
        </div>
      )}
    </dl>
  )
}
