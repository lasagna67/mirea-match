import { useQuery } from '@tanstack/react-query'

import { Navigate, useLocation, useNavigate, useParams } from 'react-router'

import { eventQueries, useEventViewer } from '@/entities/event'

import { profileQueries } from '@/entities/profile'

import { EventForm } from '@/features/manage-event'

import { normalizeApiError } from '@/shared/api'
import { Button } from '@/shared/ui/button'
import { Card } from '@/shared/ui/card'
import { PageHeader } from '@/shared/ui/page-header'

export function EventCreatePage({ real = false }: { real?: boolean }) {
  const { eventId = '' } = useParams()

  const navigate = useNavigate()
  const location = useLocation()

  const { accountId, demoRole, canManage } = useEventViewer(real)

  const isEdit = Boolean(eventId)

  const event = useQuery({
    ...eventQueries.detail(eventId, accountId),

    enabled: isEdit && canManage,
    refetchOnMount: real ? 'always' : true,
  })

  const profile = useQuery({
    ...profileQueries.own(demoRole ?? null),

    enabled: isEdit && !real && canManage,
  })

  const loadingEvent = event.isPending || (real && event.isFetching && !event.isFetchedAfterMount)
  const eventNotFound = event.isError && normalizeApiError(event.error).status === 404

  function goBack() {
    navigate(
      isEdit ? `/events/${encodeURIComponent(eventId)}` : '/events',

      {
        replace: true,

        state: location.state,
      },
    )
  }

  if (!canManage) {
    return <Navigate to="/events" replace />
  }

  return (
    <section className="min-h-full md:bg-surface">
      <PageHeader
        title={isEdit ? 'Редактирование' : 'Новое мероприятие'}
        onBack={goBack}
        className="mx-auto w-full max-w-[640px] md:bg-transparent md:px-6 md:py-6"
      />

      <div className="mx-auto w-full max-w-[640px] px-4 pb-8 md:px-6">
        {isEdit && (loadingEvent || (!real && profile.isPending)) ? (
          <div role="status" aria-label="Загрузка" className="space-y-4">
            <div className="h-32 animate-pulse rounded-card bg-tag" />

            <div className="h-80 animate-pulse rounded-card bg-tag" />
          </div>
        ) : isEdit &&
          (eventNotFound || (event.isError && !event.data) || (!real && profile.isError)) ? (
          <Card className="space-y-4">
            {eventNotFound ? (
              <>
                <h2 className="font-extrabold">Мероприятие не найдено</h2>
                <Button className="w-full" onClick={() => void navigate('/events')}>
                  К мероприятиям
                </Button>
              </>
            ) : (
              <>
                <p role="alert" className="text-sm text-error">
                  {event.error?.message ?? profile.error?.message ?? 'Не удалось загрузить данные'}
                </p>
                <Button
                  className="w-full"
                  onClick={() => {
                    void event.refetch()
                    if (!real) void profile.refetch()
                  }}
                >
                  Повторить
                </Button>
              </>
            )}
          </Card>
        ) : isEdit &&
          (!event.data ||
            event.data.organizer.userId.toLowerCase() !==
              (accountId ?? profile.data?.userId)?.toLowerCase()) ? (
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
            role={demoRole}
            accountId={accountId}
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
