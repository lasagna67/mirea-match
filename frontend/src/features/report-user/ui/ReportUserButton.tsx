import { useId, useRef, useState } from 'react'

import type { FormEvent } from 'react'

import { CheckCircle2, Flag, X } from 'lucide-react'

import { useMutation, useQueryClient } from '@tanstack/react-query'

import {
  getReportErrorMessage,
  isReportReason,
  reportApi,
  reportKeys,
  reportReasons,
  reportDescriptionLimit,
} from '@/entities/report'

import type { CreateReport } from '@/entities/report'

import { realSessionRecovery, useDemoSessionStore, useSessionStore } from '@/entities/session'

import { Button } from '@/shared/ui/button'

type ReportUserButtonProps = {
  targetUserId: string
  real?: boolean
}

const uuid = /^[0-9a-f]{8}-(?:[0-9a-f]{4}-){3}[0-9a-f]{12}$/i

export function ReportUserButton({ targetUserId, real = false }: ReportUserButtonProps) {
  const account = useSessionStore((state) => state.account)
  const loggingOut = useSessionStore((state) => state.loggingOut)
  const role = useDemoSessionStore((state) => state.role)
  const accountId = real ? account?.userId : role
  const allowed = real
    ? account &&
      !loggingOut &&
      uuid.test(targetUserId) &&
      account.userId.toLowerCase() !== targetUserId.toLowerCase()
    : role === 'student' || role === 'teacher'

  return allowed && accountId && targetUserId ? (
    <ReportUserForm
      key={JSON.stringify([accountId, targetUserId])}
      accountId={accountId}
      role={real ? null : role}
      targetUserId={targetUserId}
    />
  ) : null
}

function ReportUserForm({
  targetUserId,
  role,
  accountId,
}: {
  targetUserId: string
  role: string | null
  accountId: string
}) {
  const descriptionId = useId()
  const dialogRef = useRef<HTMLDialogElement>(null)

  const locked = useRef(false)

  const queryClient = useQueryClient()

  const [reasonCode, setReasonCode] = useState('')

  const [description, setDescription] = useState('')

  const report = useMutation({
    mutationFn: ({ input, signal }: { input: CreateReport; signal?: AbortSignal }) =>
      reportApi.create(role, input, signal),

    retry: false,

    onSuccess: (_, { signal }) => {
      if (signal?.aborted || (role && useDemoSessionStore.getState().role !== role)) return
      void queryClient.invalidateQueries({
        queryKey: reportKeys.lists(accountId),
      })
    },
  })

  const descriptionLength = Array.from(description).length

  function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()

    if (
      !isReportReason(reasonCode) ||
      descriptionLength > reportDescriptionLimit ||
      report.isPending ||
      locked.current ||
      report.isSuccess
    ) {
      return
    }

    const session = role ? undefined : realSessionRecovery.current()
    if (!role && !session) return

    locked.current = true

    report.mutate(
      {
        signal: session?.signal,
        input: {
          targetUserId,
          reasonCode,
          ...(description.trim() ? { description: description.trim() } : {}),
        },
      },
      {
        onSettled: () => {
          locked.current = false
        },
      },
    )
  }

  function resetForm() {
    setReasonCode('')
    setDescription('')
    report.reset()
  }

  return (
    <>
      <button
        type="button"
        aria-label="Пожаловаться на пользователя"
        title="Пожаловаться"
        onClick={() => dialogRef.current?.showModal()}
        className="flex size-10 shrink-0 items-center justify-center rounded-full text-muted hover:bg-tag hover:text-error"
      >
        <Flag size={20} />
      </button>

      <dialog
        ref={dialogRef}
        aria-label="Жалоба на пользователя"
        onClose={resetForm}
        onCancel={(event) => {
          if (report.isPending) {
            event.preventDefault()
          }
        }}
        className="m-auto max-h-[85dvh] w-[calc(100%-32px)] max-w-[440px] overflow-y-auto rounded-card bg-background p-5 text-foreground shadow-xl backdrop:bg-black/40"
      >
        <div className="mb-5 flex items-center justify-between gap-3">
          <h2 className="text-lg font-extrabold">Пожаловаться</h2>

          <button
            type="button"
            aria-label="Закрыть"
            disabled={report.isPending}
            onClick={() => dialogRef.current?.close()}
            className="text-muted"
          >
            <X size={22} />
          </button>
        </div>

        {report.isSuccess ? (
          <div className="space-y-4 py-4 text-center">
            <CheckCircle2 size={44} className="mx-auto text-success" />

            <h3 className="font-extrabold">Жалоба отправлена</h3>

            <p className="text-sm text-muted">Администратор рассмотрит твою жалобу.</p>

            <Button className="w-full" onClick={() => dialogRef.current?.close()}>
              Готово
            </Button>
          </div>
        ) : (
          <form onSubmit={handleSubmit} className="space-y-4">
            <p className="text-sm text-secondary">Выбери причину жалобы.</p>

            <fieldset disabled={report.isPending} className="space-y-2">
              <legend className="sr-only">Причина жалобы</legend>

              {reportReasons.map((reason) => (
                <label
                  key={reason.code}
                  className="flex cursor-pointer items-center gap-3 rounded-xl border border-border p-3 text-sm"
                >
                  <input
                    type="radio"
                    name={descriptionId + '-reason'}
                    value={reason.code}
                    checked={reasonCode === reason.code}
                    onChange={() => setReasonCode(reason.code)}
                    className="accent-primary"
                    required
                  />

                  {reason.label}
                </label>
              ))}
            </fieldset>

            <div className="space-y-2">
              <label htmlFor={descriptionId} className="text-sm font-bold">
                Дополнительное описание
              </label>

              <textarea
                id={descriptionId}
                value={description}
                rows={4}
                disabled={report.isPending}
                placeholder="Расскажи, что произошло..."
                onChange={(event) => setDescription(event.target.value)}
                className="w-full resize-y rounded-xl border border-input-border bg-background p-3 text-sm outline-none focus:border-primary"
              />

              <p className="text-right text-xs text-muted">
                {descriptionLength}/{reportDescriptionLimit}
              </p>
            </div>

            {report.isError && (
              <p role="alert" className="text-sm text-error">
                {getReportErrorMessage(report.error, 'create')}
              </p>
            )}

            <Button
              type="submit"
              className="w-full"
              disabled={
                !isReportReason(reasonCode) ||
                descriptionLength > reportDescriptionLimit ||
                report.isPending
              }
              loading={report.isPending}
            >
              Отправить жалобу
            </Button>
          </form>
        )}
      </dialog>
    </>
  )
}
