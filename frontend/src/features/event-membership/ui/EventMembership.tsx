import { useRef } from 'react'
import { CheckCircle2, CircleX, UsersRound } from 'lucide-react'

import { useNavigate } from 'react-router'

import { getDefaultFilters, getSearchPath } from '@/entities/discovery'

import type { EventDetail } from '@/entities/event'
import { realSessionRecovery, useSessionStore } from '@/entities/session'
import { normalizeApiError } from '@/shared/api'

import { Button } from '@/shared/ui/button'
import { Card } from '@/shared/ui/card'

import { useEventMembership } from '../model/useEventMembership'

type EventMembershipProps = {
  event: EventDetail
  accountId?: string
}

export function EventMembership({ event, accountId }: EventMembershipProps) {
  const navigate = useNavigate()

  const membership = useEventMembership(event.eventId, accountId)
  const submitting = useRef(false)

  if (event.rejected) {
    return (
      <Card role="status" className="flex items-start gap-3">
        <CircleX size={20} aria-hidden="true" className="shrink-0 text-error" />
        <p className="text-sm font-semibold text-foreground">Организатор отклонил вашу заявку.</p>
      </Card>
    )
  }

  function findParticipants() {
    navigate(
      getSearchPath({
        ...getDefaultFilters('EVENTS'),

        eventId: event.eventId,
      }),
    )
  }

  async function changeMembership(joined: boolean) {
    if (submitting.current) return
    const signal = accountId ? realSessionRecovery.current()?.signal : undefined
    if (accountId && (!signal || useSessionStore.getState().account?.userId !== accountId)) return

    submitting.current = true
    try {
      await membership.mutateAsync({ joined, signal })
    } catch {
      // Render the normalized API error next to the action.
    } finally {
      submitting.current = false
    }
  }

  return (
    <Card className="space-y-4">
      {event.joined ? (
        <>
          <div className="flex items-center gap-2 font-bold text-success">
            <CheckCircle2 size={20} />
            Участвую
          </div>

          {
            <>
              <p className="text-sm leading-relaxed text-secondary">
                Найди других студентов, которые тоже собираются посетить мероприятие.
              </p>
              <Button className="w-full" disabled={membership.isPending} onClick={findParticipants}>
                <UsersRound size={18} />
                Найти участников
              </Button>
            </>
          }

          <Button
            variant="secondary"
            className="w-full"
            loading={membership.isPending}
            onClick={() => void changeMembership(false)}
          >
            Снять отметку
          </Button>
        </>
      ) : (
        <>
          <h3 className="font-extrabold text-foreground">Собираешься посетить мероприятие?</h3>

          {
            <p className="text-sm leading-relaxed text-secondary">
              Отметь участие, чтобы найти компанию среди других студентов.
            </p>
          }

          <Button
            className="w-full"
            loading={membership.isPending}
            onClick={() => void changeMembership(true)}
          >
            Участвую
          </Button>
        </>
      )}

      {membership.isError && (
        <p role="alert" className="rounded-button bg-error-background p-3 text-xs text-error">
          {normalizeApiError(membership.error).status === 401
            ? 'Повторите действие после восстановления сессии.'
            : membership.error.message}
        </p>
      )}

      <p className="text-xs leading-relaxed text-muted">
        Отметка участия действует только в Matcher. Условия регистрации уточняй у организатора.
      </p>
    </Card>
  )
}
