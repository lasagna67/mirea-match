import { CalendarDays, Check, UsersRound } from 'lucide-react'

import { Link, useLocation } from 'react-router'

import { Avatar } from '@/shared/ui/avatar'
import { Badge } from '@/shared/ui/badge'

import type { EventCard as EventCardData } from '../model/types'

import { formatEventDate } from '../lib/event-date'
import { EventCover } from './EventCover'

type EventCardProps = {
  event: EventCardData
}

export function EventCard({ event }: EventCardProps) {
  const location = useLocation()

  return (
    <Link
      to={`/events/${encodeURIComponent(event.eventId)}`}
      state={{
        fromEvents: location.pathname + location.search,
      }}
      className="flex h-full flex-col overflow-hidden rounded-card border border-border bg-background transition-colors hover:border-primary focus-visible:ring-2 focus-visible:ring-primary focus-visible:outline-none"
    >
      <EventCover label={event.tags?.[0]?.title} />

      <div className="flex flex-1 flex-col gap-3 p-4">
        <div className="flex items-center gap-2 text-xs text-muted">
          <CalendarDays size={15} className="shrink-0" />

          {formatEventDate(event.date)}
        </div>

        <div>
          <h3 className="text-lg leading-tight font-extrabold wrap-anywhere text-foreground">
            {event.title}
          </h3>

          <p className="mt-1 text-xs text-muted">{event.organizer.displayName}</p>
        </div>

        {event.summary && (
          <p className="line-clamp-3 text-sm leading-relaxed text-secondary">{event.summary}</p>
        )}

        {Boolean(event.tags?.length) && (
          <div className="flex flex-wrap gap-1.5">
            {event.tags?.map((tag) => (
              <Badge key={tag.id}>{tag.title}</Badge>
            ))}
          </div>
        )}

        {event.joined && (
          <span className="flex items-center gap-1.5 text-xs font-bold text-success">
            <Check size={16} />
            Участвую
          </span>
        )}

        <div className="mt-auto flex items-center gap-3 border-t border-border pt-3">
          {event.memberPreviews?.length ? (
            <div className="flex -space-x-2">
              {event.memberPreviews.slice(0, 3).map((member) => (
                <Avatar
                  key={member.userId}
                  name={member.displayName}
                  src={member.avatarUrl}
                  size="sm"
                />
              ))}
            </div>
          ) : (
            <UsersRound size={18} className="text-muted" />
          )}

          <span className="text-xs text-muted">Участников: {event.memberCount}</span>
        </div>
      </div>
    </Link>
  )
}
