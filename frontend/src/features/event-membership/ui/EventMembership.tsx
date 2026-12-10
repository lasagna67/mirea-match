import {
  CheckCircle2,
  UsersRound,
} from 'lucide-react'

import { useNavigate } from 'react-router'

import {
  getDefaultFilters,
  getSearchPath,
} from '@/entities/discovery'

import type { EventDetail } from '@/entities/event'

import { Button } from '@/shared/ui/button'
import { Card } from '@/shared/ui/card'

import {
  useEventMembership,
} from '../model/useEventMembership'

type EventMembershipProps = {
  event: EventDetail
}

export function EventMembership({
  event,
}: EventMembershipProps) {
  const navigate = useNavigate()

  const membership =
    useEventMembership(event.eventId)

  function findParticipants() {
    navigate(
      getSearchPath({
        ...getDefaultFilters('EVENTS'),

        eventId: event.eventId,
      }),
    )
  }

  function changeMembership(joined: boolean) {
    if (membership.isPending) return

    membership.mutate(joined)
  }

  return (
    <Card className="space-y-4">
      {event.joined ? (
        <>
          <div className="text-success flex items-center gap-2 font-bold">
            <CheckCircle2 size={20} />

            Участвую
          </div>

          <p className="text-secondary text-sm leading-relaxed">
            Найди других студентов, которые
            тоже собираются посетить мероприятие.
          </p>

          <Button
            className="w-full"
            disabled={membership.isPending}
            onClick={findParticipants}
          >
            <UsersRound size={18} />

            Найти участников
          </Button>

          <Button
            variant="secondary"
            className="w-full"
            loading={membership.isPending}
            onClick={() => changeMembership(false)}
          >
            Снять отметку
          </Button>
        </>
      ) : (
        <>
          <h3 className="text-foreground font-extrabold">
            Собираешься посетить мероприятие?
          </h3>

          <p className="text-secondary text-sm leading-relaxed">
            Отметь участие, чтобы найти компанию
            среди других студентов.
          </p>

          <Button
            className="w-full"
            loading={membership.isPending}
            onClick={() => changeMembership(true)}
          >
            Участвую
          </Button>
        </>
      )}

      {membership.isError && (
        <p
          role="alert"
          className="bg-error-background text-error rounded-button p-3 text-xs"
        >
          {membership.error.message}
        </p>
      )}

      <p className="text-muted text-xs leading-relaxed">
        Отметка участия действует только в Matcher.
        Условия регистрации уточняй у организатора.
      </p>
    </Card>
  )
}