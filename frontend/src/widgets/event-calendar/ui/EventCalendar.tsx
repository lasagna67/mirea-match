import { ChevronLeft, ChevronRight, CalendarDays } from 'lucide-react'

import { Link, useLocation } from 'react-router'

import { formatEventDate, formatEventMonth, getMonthDays, getTodayKey } from '@/entities/event'

import type { EventCard } from '@/entities/event'

import { cn } from '@/shared/lib/cn'
import { Card } from '@/shared/ui/card'

const weekdays = ['Пн', 'Вт', 'Ср', 'Чт', 'Пт', 'Сб', 'Вс']

type EventCalendarProps = {
  events: EventCard[]
  month: string
  selectedDate: string | null

  onMonthChange: (offset: number) => void
  onDateSelect: (date: string | null) => void
}

export function EventCalendar({
  events,
  month,
  selectedDate,
  onMonthChange,
  onDateSelect,
}: EventCalendarProps) {

    const location = useLocation()

  const { offset, days } = getMonthDays(month)

  const today = getTodayKey()

  const eventsByDate = new Map<string, EventCard[]>()

  for (const event of events) {
    const current = eventsByDate.get(event.date) ?? []

    eventsByDate.set(event.date, [...current, event])
  }

  const visibleEvents = selectedDate ? (eventsByDate.get(selectedDate) ?? []) : events

  return (
    <div className="grid gap-4 xl:grid-cols-2 xl:items-start">
      <Card className="space-y-4">
        <div className="flex items-center justify-between">
          <button
            type="button"
            aria-label="Предыдущий месяц"
            onClick={() => onMonthChange(-1)}
            className="flex size-10 items-center justify-center rounded-full bg-tag hover:bg-selected"
          >
            <ChevronLeft size={20} />
          </button>

          <h2 className="font-extrabold text-foreground capitalize">{formatEventMonth(month)}</h2>

          <button
            type="button"
            aria-label="Следующий месяц"
            onClick={() => onMonthChange(1)}
            className="flex size-10 items-center justify-center rounded-full bg-tag hover:bg-selected"
          >
            <ChevronRight size={20} />
          </button>
        </div>

        <div className="grid grid-cols-7 gap-1">
          {weekdays.map((day) => (
            <span key={day} className="py-2 text-center text-xs font-semibold text-muted">
              {day}
            </span>
          ))}

          {Array.from({ length: offset }, (_, index) => (
            <span key={`offset-${index}`} aria-hidden="true" />
          ))}

          {days.map(({ day, date }) => {
            const count = eventsByDate.get(date)?.length ?? 0

            const selected = selectedDate === date

            return (
              <button
                key={date}
                type="button"
                aria-pressed={selected}
                aria-current={date === today ? 'date' : undefined}
                aria-label={`${formatEventDate(date)}, событий: ${count}`}
                onClick={() => onDateSelect(selected ? null : date)}
                className={cn(
                  'relative flex aspect-square flex-col items-center justify-center rounded-xl text-sm font-bold transition-colors',

                  selected ? 'bg-primary text-white' : 'text-foreground hover:bg-tag',

                  count > 0 && !selected && 'bg-selected text-primary',

                  date === today && !selected && 'ring-1 ring-primary ring-inset',

                  date < today && !selected && 'text-muted opacity-60',
                )}
              >
                <span>{day}</span>

                {count > 0 && (
                  <span
                    className={cn(
                      'mt-0.5 text-[10px] leading-none',

                      selected ? 'text-white' : 'text-primary',
                    )}
                  >
                    {count}
                  </span>
                )}
              </button>
            )
          })}
        </div>
      </Card>

      <section className="space-y-3">
        <h2 className="font-extrabold text-foreground">
          {selectedDate ? formatEventDate(selectedDate) : 'События месяца'}
        </h2>

        {visibleEvents.length ? (
          visibleEvents.map((event) => (
            <Link
              key={event.eventId}
              to={`/events/${encodeURIComponent(event.eventId)}`}
              state={{
                fromEvents:
                    location.pathname + location.search,
                }}
              className="flex items-center gap-3 rounded-card border border-border bg-background p-4 hover:border-primary"
            >
              <div className="flex size-11 shrink-0 items-center justify-center rounded-xl bg-selected text-primary">
                <CalendarDays size={20} />
              </div>

              <div className="min-w-0 flex-1">
                <h3 className="font-bold text-foreground">{event.title}</h3>

                <p className="mt-1 text-xs text-muted">{formatEventDate(event.date)}</p>
              </div>

              <ChevronRight size={18} className="shrink-0 text-muted" />
            </Link>
          ))
        ) : (
          <Card className="space-y-3 py-8 text-center">
            <CalendarDays size={32} className="mx-auto text-muted" />

            <p className="text-sm text-muted">
              {selectedDate ? 'На этот день событий нет' : 'В этом месяце событий нет'}
            </p>
          </Card>
        )}
      </section>
    </div>
  )
}
