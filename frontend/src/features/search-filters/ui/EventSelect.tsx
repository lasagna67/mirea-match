import { useId } from 'react'

import { useInfiniteQuery, useQuery } from '@tanstack/react-query'

import { useSessionStore } from '@/entities/session'
import { eventQueries } from '@/entities/event'

import { Button } from '@/shared/ui/button'

type EventSelectProps = {
  value: string
  onChange: (eventId: string) => void
}

export function EventSelect({ value, onChange }: EventSelectProps) {
  const id = useId()
  const accountId = useSessionStore((state) => state.account?.userId)

  const { data, isPending, isError, refetch, hasNextPage, fetchNextPage } = useInfiniteQuery(
    eventQueries.pages({ relation: 'joined' }, accountId),
  )
  const items = data?.pages.flatMap((page) => page.items) ?? []

  const selected = useQuery({
    ...eventQueries.detail(value, accountId),
    enabled: Boolean(value) && !items.some((event) => event.eventId === value),
  })
  const options =
    selected.data && !items.some((event) => event.eventId === value)
      ? [selected.data, ...items]
      : items

  if (isPending) {
    return (
      <div
        role="status"
        aria-label="Загрузка мероприятий"
        className="h-12 animate-pulse rounded-button bg-tag"
      />
    )
  }

  if (isError) {
    return (
      <div className="space-y-2">
        <p className="text-sm text-error">Не удалось загрузить мероприятия</p>

        <Button size="sm" onClick={() => void refetch()}>
          Повторить
        </Button>
      </div>
    )
  }

  return (
    <div className="space-y-2">
      <label htmlFor={id} className="text-sm font-bold">
        Мероприятие
      </label>

      <select
        id={id}
        value={value}
        disabled={!options.length}
        onChange={(event) => onChange(event.target.value)}
        className="h-12 w-full rounded-button border border-input-border bg-surface px-3 text-base outline-none focus:border-primary"
      >
        <option value="">
          {options.length ? 'Выберите мероприятие' : 'Нет доступных мероприятий'}
        </option>

        {options.map((event) => (
          <option key={event.eventId} value={event.eventId}>
            {event.title}
          </option>
        ))}
      </select>
      {hasNextPage && (
        <Button size="sm" onClick={() => void fetchNextPage()}>
          Ещё мероприятия
        </Button>
      )}
    </div>
  )
}
