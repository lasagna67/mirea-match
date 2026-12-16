import { useInfiniteQuery } from '@tanstack/react-query'
import { Link } from 'react-router'

import { EventCardView, eventQueries } from '@/entities/event'
import { Button } from '@/shared/ui/button'

import { ProfileSection } from './profile-sections'

export function ProfileEvents({
  accountId,
  canManage,
}: {
  accountId?: string
  canManage: boolean
}) {
  const events = useInfiniteQuery(
    eventQueries.pages({ relation: canManage ? 'created' : 'joined' }, accountId),
  )
  const items = events.data?.pages.flatMap((page) => page.items) ?? []

  return (
    <ProfileSection title="Мои мероприятия">
      <div className="space-y-3">
        {events.isPending && <p role="status">Загрузка мероприятий…</p>}
        {events.isError && (
          <div className="space-y-2">
            <p role="alert" className="text-sm text-error">
              Не удалось загрузить мероприятия.
            </p>
            <Button size="sm" onClick={() => void events.refetch()}>
              Повторить
            </Button>
          </div>
        )}
        {events.isSuccess && !items.length && (
          <p className="text-sm text-muted">Пока нет мероприятий.</p>
        )}
        {items.map((event) => (
          <EventCardView key={event.eventId} event={event} />
        ))}
        {events.hasNextPage && (
          <Button
            size="sm"
            loading={events.isFetchingNextPage}
            onClick={() => void events.fetchNextPage()}
          >
            Ещё мероприятия
          </Button>
        )}
        <Link to="/events" className="inline-block text-sm font-bold text-primary">
          Найти мероприятия
        </Link>
      </div>
    </ProfileSection>
  )
}
