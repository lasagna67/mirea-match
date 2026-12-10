import { useQuery } from '@tanstack/react-query'

import { CalendarDays, UsersRound } from 'lucide-react'

import { useLocation, useNavigate, useParams } from 'react-router'

import { EventCover, eventQueries, formatEventDate } from '@/entities/event'

import { useDemoSessionStore } from '@/entities/session'

import { EventMembership } from '@/features/event-membership'

import { Pencil } from 'lucide-react'
import { Link } from 'react-router'

import { profileQueries } from '@/entities/profile'

import { Avatar } from '@/shared/ui/avatar'
import { Badge } from '@/shared/ui/badge'
import { Button } from '@/shared/ui/button'
import { Card } from '@/shared/ui/card'
import { PageHeader } from '@/shared/ui/page-header'

export function EventDetailsPage() {
  const { eventId = '' } = useParams()

  const navigate = useNavigate()
  const location = useLocation()

  const role = useDemoSessionStore((state) => state.role)

  const event = useQuery(eventQueries.detail(eventId))

  const profile = useQuery({
    ...profileQueries.own(role),

    enabled: role === 'admin',
  })

  const canEdit =
    role === 'admin' &&
    Boolean(profile.data) &&
    Boolean(event.data) &&
    event.data?.organizer.userId === profile.data?.userId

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
        className="md:bg-transparent md:px-8 md:py-6"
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

      <div className="mx-auto max-w-[1200px] px-4 pb-8 md:px-8">
        {event.isPending ? (
          <div role="status" aria-label="Загрузка мероприятия" className="space-y-4">
            <div className="h-56 animate-pulse rounded-card bg-tag" />

            <div className="h-40 animate-pulse rounded-card bg-tag" />

            <div className="h-24 animate-pulse rounded-card bg-tag" />
          </div>
        ) : event.isError && !event.data ? (
          <Card className="space-y-4 py-10 text-center">
            <CalendarDays size={36} className="mx-auto text-muted" />

            <h2 className="font-extrabold">Мероприятие недоступно</h2>

            <p className="text-sm text-error">{event.error.message}</p>

            <Button className="w-full" onClick={() => void event.refetch()}>
              Повторить
            </Button>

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

                <h1 className="text-2xl leading-tight font-extrabold text-foreground md:text-3xl">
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

                  <p className="text-sm leading-relaxed whitespace-pre-wrap text-secondary md:text-base">
                    {event.data.description}
                  </p>
                </section>
              </div>
            </article>

            {/* Боковая колонка */}
            <aside className="space-y-4">
              <Card className="space-y-4">
                <h2 className="font-extrabold">Организатор</h2>

                <div className="flex items-center gap-3">
                  <Avatar
                    name={event.data.organizer.displayName}
                    src={event.data.organizer.avatarUrl ?? undefined}
                    size="md"
                  />

                  <div className="min-w-0">
                    <p className="font-bold text-foreground">{event.data.organizer.displayName}</p>

                    <p className="text-xs text-muted">Организатор мероприятия</p>
                  </div>
                </div>
              </Card>

              {role === 'student' && (
                <EventMembership key={event.data.eventId} event={event.data} />
              )}

              <Card className="space-y-4">
                <h2 className="font-extrabold">Участники в Matcher</h2>

                <div className="flex items-center gap-2 text-sm text-secondary">
                  <UsersRound size={20} />
                  Участников: {event.data.memberCount}
                </div>

                {event.data.memberPreviews?.map((member) => (
                  <div key={member.userId} className="flex items-center gap-3">
                    <Avatar
                      name={member.displayName}
                      src={member.avatarUrl ?? undefined}
                      size="md"
                    />

                    <span className="text-sm font-bold text-foreground">{member.displayName}</span>
                  </div>
                ))}

                {event.data.memberCount === 0 && (
                  <p className="text-xs text-muted">Пока никто не отметил участие.</p>
                )}
              </Card>
            </aside>
          </div>
        ) : null}
      </div>
    </section>
  )
}
