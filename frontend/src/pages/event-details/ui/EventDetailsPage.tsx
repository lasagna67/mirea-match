import { useMutation, useQueryClient, useQuery } from '@tanstack/react-query'

import { CalendarDays, UsersRound } from 'lucide-react'

import { useLocation, useNavigate, useParams } from 'react-router'

import {
  eventApi,
  eventKeys,
  EventCover,
  eventQueries,
  formatEventDate,
  useEventViewer,
} from '@/entities/event'

import { getProfileSession } from '@/entities/profile'
import { discoveryKeys } from '@/entities/discovery'

import { normalizeApiError } from '@/shared/api'

import { ReportUserButton } from '@/features/report-user'
import { EventMembership } from '@/features/event-membership'

import { Pencil } from 'lucide-react'
import { Link } from 'react-router'

import { profileQueries } from '@/entities/profile'

import { Avatar } from '@/shared/ui/avatar'
import { Badge } from '@/shared/ui/badge'
import { Button } from '@/shared/ui/button'
import { Card } from '@/shared/ui/card'
import { PageHeader } from '@/shared/ui/page-header'

import { EventMembers } from './EventMembers'

export function EventDetailsPage({ real = false }: { real?: boolean }) {
  const { eventId = '' } = useParams()

  const navigate = useNavigate()
  const location = useLocation()

  const { accountId, demoRole, canManage, canJoin, isTeacher } = useEventViewer(real)

  const cache = useQueryClient()
  const removal = useMutation({
    mutationFn: () =>
      eventApi.remove(eventId, getProfileSession(accountId ?? '', demoRole)?.signal),
    onSuccess: () => {
      void cache.invalidateQueries({ queryKey: eventKeys.all })
      void cache.invalidateQueries({ queryKey: discoveryKeys.lists() })
      goBack()
    },
  })

  const event = useQuery(eventQueries.detail(eventId, accountId))

  const profile = useQuery({
    ...profileQueries.own(demoRole ?? null),

    enabled: !real && canManage,
  })

  const viewerId = accountId ?? profile.data?.userId
  const canEdit =
    canManage &&
    Boolean(viewerId) &&
    event.data?.organizer.userId.toLowerCase() === viewerId?.toLowerCase()
  const notFound = event.isError && normalizeApiError(event.error).status === 404

  function goBack() {
    const from = location.state?.fromEvents

    const path =
      typeof from === 'string' && (from === '/events' || from.startsWith('/events?'))
        ? from
        : '/events'

    navigate(path, {
      replace: true,
    })
  }

  return (
    <section className="min-h-full md:bg-surface">
      <PageHeader
        title="Мероприятие"
        onBack={goBack}
        className="mx-auto w-full max-w-content md:bg-transparent md:px-8 md:py-6"
        action={
          canEdit ? (
            <Link
              to={`/events/${encodeURIComponent(eventId)}/edit`}
              state={location.state}
              aria-label="Редактировать мероприятие"
              className="flex size-10 items-center justify-center rounded-full bg-selected text-primary hover:bg-tag"
            >
              <Pencil size={20} />
            </Link>
          ) : undefined
        }
      />

      <div className="mx-auto w-full max-w-content px-4 pb-8 md:px-8">
        {event.isPending ? (
          <div role="status" aria-label="Загрузка мероприятия" className="space-y-4">
            <div className="h-56 animate-pulse rounded-card bg-tag" />

            <div className="h-40 animate-pulse rounded-card bg-tag" />

            <div className="h-24 animate-pulse rounded-card bg-tag" />
          </div>
        ) : (event.isError && !event.data) || notFound ? (
          <Card className="space-y-4 py-10 text-center">
            <CalendarDays size={36} className="mx-auto text-muted" />

            <h2 className="font-extrabold lg:text-section">
              {real && notFound ? 'Мероприятие не найдено' : 'Мероприятие недоступно'}
            </h2>

            {!(real && notFound) && <p className="text-sm text-error">{event.error.message}</p>}

            {!notFound && (
              <Button className="w-full" onClick={() => void event.refetch()}>
                Повторить
              </Button>
            )}

            <Button variant="secondary" className="w-full" onClick={goBack}>
              К мероприятиям
            </Button>
          </Card>
        ) : event.data ? (
          <div className="grid gap-5 lg:grid-cols-[minmax(0,1fr)_340px] lg:items-start">
            {/* Основная информация */}
            <article className="overflow-hidden rounded-card border border-border bg-background">
              <EventCover label={event.data.tags?.[0]?.title} className="h-48 md:h-64" />

              <div className="space-y-5 p-5 md:p-7">
                <div className="flex items-center gap-2 text-sm text-muted">
                  <CalendarDays size={18} />

                  {formatEventDate(event.data.date)}
                </div>

                <h1 className="text-2xl leading-tight font-extrabold wrap-anywhere text-foreground md:text-3xl">
                  {event.data.title}
                </h1>

                {Boolean(event.data.tags?.length) && (
                  <div className="flex flex-wrap gap-2">
                    {event.data.tags?.map((tag) => (
                      <Badge key={tag.id}>{tag.title}</Badge>
                    ))}
                  </div>
                )}

                <section className="space-y-3">
                  <h2 className="text-lg font-extrabold text-foreground">О мероприятии</h2>

                  <p className="text-sm leading-relaxed wrap-anywhere whitespace-pre-wrap text-secondary md:text-base">
                    {event.data.description}
                  </p>
                </section>
              </div>
            </article>

            {/* Боковая колонка */}
            <aside className="space-y-4">
              <Card className="space-y-4">
                <h2 className="font-extrabold lg:text-section">Организатор</h2>

                <div className="flex items-center gap-3">
                  <Avatar
                    name={event.data.organizer.displayName}
                    src={event.data.organizer.avatarUrl ?? undefined}
                    size="md"
                  />

                  <div className="min-w-0 flex-1 wrap-anywhere">
                    <p className="font-bold text-foreground">{event.data.organizer.displayName}</p>

                    <p className="text-xs text-muted">Организатор мероприятия</p>
                  </div>
                  {real && <ReportUserButton real targetUserId={event.data.organizer.userId} />}
                </div>
              </Card>

              {canEdit && (
                <Card className="space-y-3">
                  <Button
                    variant="danger"
                    loading={removal.isPending}
                    onClick={() => {
                      if (!removal.isPending && window.confirm('Удалить мероприятие?'))
                        removal.mutate()
                    }}
                  >
                    Удалить мероприятие
                  </Button>
                  {removal.error && (
                    <p role="alert" className="text-sm text-error">
                      {removal.error.message}
                    </p>
                  )}
                </Card>
              )}

              {canJoin && (
                <EventMembership
                  key={event.data.eventId}
                  event={event.data}
                  accountId={accountId}
                />
              )}

              <Card className="space-y-4">
                <h2 className="font-extrabold lg:text-section">Участники в Matcher</h2>

                <div className="flex items-center gap-2 text-sm text-secondary">
                  <UsersRound size={20} />
                  Участников: {event.data.memberCount}
                </div>

                <EventMembers
                  key={event.data.eventId}
                  eventId={event.data.eventId}
                  accountId={accountId}
                  demoRole={demoRole}
                  canOpenChat={canEdit}
                  canReject={canEdit && isTeacher}
                />
              </Card>
            </aside>
          </div>
        ) : null}
      </div>
    </section>
  )
}
