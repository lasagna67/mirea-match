import { useState } from 'react'

import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'

import { Flag, X } from 'lucide-react'

import { Navigate } from 'react-router'

import {
  reportApi,
  reportKeys,
  reportQueries,
  reportStatusLabels,
  reportTransitions,
  getReportReasonLabel,
} from '@/entities/report'

import type { ReportStatus } from '@/entities/report'

import { useDemoSessionStore } from '@/entities/session'

import { Button } from '@/shared/ui/button'
import { Card } from '@/shared/ui/card'
import { PageHeader } from '@/shared/ui/page-header'

import { cn } from '@/shared/lib/cn'

const statuses = Object.keys(reportStatusLabels) as ReportStatus[]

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

export function ReportsPage() {
  const queryClient = useQueryClient()

  const role = useDemoSessionStore((state) => state.role)

  const [status, setStatus] = useState<ReportStatus | ''>('')

  const [selectedId, setSelectedId] = useState('')

  const reports = useQuery(reportQueries.list(role, status || undefined))

  const selectedReport = useQuery(reportQueries.detail(role, selectedId))

  const updateStatus = useMutation({
    mutationFn: ({ reportId, status }: { reportId: string; status: ReportStatus }) =>
      reportApi.updateStatus(role ?? '', reportId, { status }),

    retry: false,

    onSuccess: async (report) => {
      await queryClient.cancelQueries({
        queryKey: reportKeys.detail(report.reportId),
      })

      queryClient.setQueryData(reportKeys.detail(report.reportId), report)

      await queryClient.invalidateQueries({
        queryKey: reportKeys.lists(),
      })
    },
  })

  function selectReport(reportId: string) {
    if (updateStatus.isPending) return

    updateStatus.reset()
    setSelectedId(reportId)
  }

  if (role !== 'admin') {
    return <Navigate to="/events" replace />
  }

  const detail = selectedReport.data

  return (
    <section className="min-h-full md:bg-surface">
      <PageHeader title="Жалобы" className="md:bg-transparent md:px-8 md:py-6" />

      <div className="mx-auto max-w-[1200px] space-y-4 px-4 pb-8 md:px-8">
        <div className="flex flex-wrap items-center justify-between gap-3">
          <p className="text-sm text-muted">Модерация жалоб пользователей</p>

          <select
            aria-label="Фильтр по статусу"
            value={status}
            onChange={(event) => setStatus(event.target.value as ReportStatus | '')}
            className="rounded-button border border-border bg-background px-3 py-2 text-sm text-foreground"
          >
            <option value="">Все статусы</option>

            {statuses.map((item) => (
              <option key={item} value={item}>
                {reportStatusLabels[item]}
              </option>
            ))}
          </select>
        </div>

        <div className="grid items-start gap-4 lg:grid-cols-[minmax(0,1fr)_380px]">
          {/* Report list */}
          <div className="min-w-0 space-y-3">
            {reports.isPending ? (
              <div role="status" aria-label="Загрузка жалоб" className="space-y-3">
                {Array.from({ length: 3 }, (_, index) => (
                  <div key={index} className="h-24 animate-pulse rounded-card bg-tag" />
                ))}
              </div>
            ) : reports.isError && !reports.data ? (
              <Card className="space-y-3">
                <p className="text-sm text-error">{reports.error.message}</p>

                <Button onClick={() => void reports.refetch()}>Повторить</Button>
              </Card>
            ) : reports.data?.items.length ? (
              reports.data.items.map((report) => (
                <button
                  key={report.reportId}
                  type="button"
                  aria-pressed={selectedId === report.reportId}
                  disabled={updateStatus.isPending}
                  onClick={() => selectReport(report.reportId)}
                  className={cn(
                    'w-full space-y-3 rounded-card border border-border bg-background p-4 text-left transition-colors',

                    selectedId === report.reportId && 'border-primary bg-selected',
                  )}
                >
                  <div className="flex flex-wrap items-center justify-between gap-2">
                    <h2 className="font-extrabold">{getReportReasonLabel(report.reasonCode)}</h2>

                    <ReportStatusBadge status={report.status} />
                  </div>

                  <p className="line-clamp-2 text-sm text-secondary">
                    {report.description || 'Без дополнительного описания'}
                  </p>

                  <p className="text-xs text-muted">{formatDate(report.createdAt)}</p>
                </button>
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
          </div>

          {/* Selected report */}
          <Card className="min-w-0 space-y-4">
            {!selectedId ? (
              <p className="py-8 text-center text-sm text-muted">Выбери жалобу для рассмотрения.</p>
            ) : (
              <>
                <div className="flex items-center justify-between gap-3">
                  <h2 className="font-extrabold">Информация о жалобе</h2>

                  <button
                    type="button"
                    aria-label="Закрыть жалобу"
                    disabled={updateStatus.isPending}
                    onClick={() => selectReport('')}
                    className="text-muted"
                  >
                    <X size={20} />
                  </button>
                </div>

                {selectedReport.isPending ? (
                  <div
                    role="status"
                    aria-label="Загрузка жалобы"
                    className="h-48 animate-pulse rounded-xl bg-tag"
                  />
                ) : selectedReport.isError && !detail ? (
                  <div className="space-y-3">
                    <p className="text-sm text-error">{selectedReport.error.message}</p>

                    <Button onClick={() => void selectedReport.refetch()}>Повторить</Button>
                  </div>
                ) : detail ? (
                  <>
                    <ReportStatusBadge status={detail.status} />

                    <h3 className="text-xl font-extrabold">
                      {getReportReasonLabel(detail.reasonCode)}
                    </h3>

                    <div className="space-y-3 text-sm">
                      <div>
                        <p className="text-xs text-muted">ID жалобы</p>

                        <p className="font-medium wrap-break-word">{detail.reportId}</p>
                      </div>

                      <div>
                        <p className="text-xs text-muted">Автор жалобы</p>

                        <p className="font-medium wrap-break-word">{detail.reporterUserId}</p>
                      </div>

                      <div>
                        <p className="text-xs text-muted">На кого пожаловались</p>

                        <p className="font-medium wrap-break-word">{detail.targetUserId}</p>
                      </div>

                      <div>
                        <p className="text-xs text-muted">Дата создания</p>

                        <p>{formatDate(detail.createdAt)}</p>
                      </div>
                    </div>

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
                          disabled={updateStatus.isPending}
                          loading={
                            updateStatus.isPending && updateStatus.variables?.status === nextStatus
                          }
                          onClick={() =>
                            updateStatus.mutate({
                              reportId: detail.reportId,
                              status: nextStatus,
                            })
                          }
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

                      {updateStatus.isError && (
                        <p role="alert" className="text-sm text-error">
                          {updateStatus.error.message}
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
