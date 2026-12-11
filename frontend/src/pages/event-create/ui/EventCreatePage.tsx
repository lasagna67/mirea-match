import { useQuery } from '@tanstack/react-query'

import { Navigate, useLocation, useNavigate, useParams } from 'react-router'

import { eventQueries } from '@/entities/event'

import { profileQueries } from '@/entities/profile'

import { useDemoSessionStore } from '@/entities/session'

import { EventForm } from '@/features/manage-event'

import { Button } from '@/shared/ui/button'
import { Card } from '@/shared/ui/card'
import { PageHeader } from '@/shared/ui/page-header'

export function EventCreatePage() {
  const { eventId = '' } = useParams()

  const navigate = useNavigate()
  const location = useLocation()

  const role = useDemoSessionStore((state) => state.role)

  const isEdit = Boolean(eventId)

  const event = useQuery({
    ...eventQueries.detail(eventId),

    enabled: isEdit && role === 'admin',
  })

  const profile = useQuery({
    ...profileQueries.own(role),

    enabled: isEdit && role === 'admin',
  })

  function goBack() {
    navigate(
      isEdit ? `/events/${encodeURIComponent(eventId)}` : '/events',

      {
        replace: true,

        state: location.state,
      },
    )
  }

  if (role !== 'admin') {
    return <Navigate to="/events" replace />
  }

  return (
    <section className="min-h-full md:bg-surface">
      <PageHeader
        title={isEdit ? 'Редактирование' : 'Новое мероприятие'}
        onBack={goBack}
        className="md:bg-transparent md:px-8 md:py-6"
      />

      <div className="mx-auto max-w-[640px] px-4 pb-8 md:px-6">
        {isEdit && (event.isPending || profile.isPending) ? (
          <div role="status" aria-label="Загрузка" className="space-y-4">
            <div className="h-32 animate-pulse rounded-card bg-tag" />

            <div className="h-80 animate-pulse rounded-card bg-tag" />
          </div>
        ) : isEdit && (event.isError || profile.isError) ? (
          <Card className="space-y-4">
            <p className="text-sm text-error">
              {event.error?.message ?? profile.error?.message ?? 'Не удалось загрузить данные'}
            </p>

            <Button
              className="w-full"
              onClick={() => {
                void event.refetch()
                void profile.refetch()
              }}
            >
              Повторить
            </Button>
          </Card>
        ) : isEdit && (!event.data || event.data.organizer.userId !== profile.data?.userId) ? (
          <Card className="space-y-4">
            <h2 className="font-extrabold">Недостаточно прав</h2>

            <p className="text-sm text-muted">
              Редактировать мероприятие может только его организатор.
            </p>

            <Button className="w-full" onClick={goBack}>
              Назад
            </Button>
          </Card>
        ) : (
          <EventForm
            key={eventId || 'create'}
            role={role}
            event={isEdit ? event.data : undefined}
            onSaved={(savedEvent) => {
              navigate(
                `/events/${encodeURIComponent(savedEvent.eventId)}`,

                {
                  replace: true,

                  state: location.state,
                },
              )
            }}
          />
        )}
      </div>
    </section>
  )
}
