import { useQuery } from '@tanstack/react-query'

import { CalendarDays, List, Plus } from 'lucide-react'

import { Link, useSearchParams } from 'react-router'

import {
  EventCardView,
  eventQueries,
  getTodayKey,
  getMonthDays,
  shiftMonth,
} from '@/entities/event'

import { useDemoSessionStore } from '@/entities/session'

import { EventCalendar } from '@/widgets/event-calendar'

import { cn } from '@/shared/lib/cn'
import { Button } from '@/shared/ui/button'
import { Card } from '@/shared/ui/card'
import { PageHeader } from '@/shared/ui/page-header'

export function EventsPage() {
  const [params, setParams] = useSearchParams()

  const role = useDemoSessionStore((state) => state.role)

  const view = params.get('view') === 'calendar' ? 'calendar' : 'list'

  const rawMonth = params.get('month') ?? ''

  const month = /^[1-9]\d{3}-(0[1-9]|1[0-2])$/.test(rawMonth) ? rawMonth : getTodayKey().slice(0, 7)

  const rawDate = params.get('date')

  const selectedDate = getMonthDays(month).days.some(({ date }) => date === rawDate)
    ? rawDate
    : null

  const filters =
    view === 'calendar'
      ? {
          dateFrom: `${month}-01`,

          dateTo: `${shiftMonth(month, 1)}-01`,
        }
      : {}

  const events = useQuery(eventQueries.list(filters))

  function changeView(next: 'list' | 'calendar') {
    if (next === 'list') {
      setParams({})
      return
    }

    setParams({
      view: 'calendar',
      month,
    })
  }

  function changeMonth(offset: number) {
    setParams({
      view: 'calendar',
      month: shiftMonth(month, offset),
    })
  }

  function selectDate(date: string | null) {
    const next = new URLSearchParams({
      view: 'calendar',
      month,
    })

    if (date) {
      next.set('date', date)
    }

    setParams(next)
  }

  return (
    <section className="min-h-full md:bg-surface">
      <PageHeader
        title="Мероприятия"
        className="md:bg-transparent md:px-8 md:py-6"
        action={
          role === 'admin' ? (
            <Link
              to="/events/create"
              aria-label="Создать мероприятие"
              className="flex size-10 items-center justify-center rounded-full bg-primary text-on-primary"
            >
              <Plus size={22} />
            </Link>
          ) : undefined
        }
      />

      <div className="mx-auto max-w-[1400px] space-y-5 px-4 pb-8 md:px-8">
        <p className="max-w-2xl text-sm leading-relaxed text-secondary">
          Отметь мероприятие, чтобы найти людей, которые тоже собираются его посетить.
        </p>

        <div
          role="group"
          aria-label="Вид мероприятий"
          className="grid max-w-sm grid-cols-2 gap-1 rounded-xl bg-tag p-1"
        >
          <button
            type="button"
            aria-pressed={view === 'list'}
            onClick={() => changeView('list')}
            className={cn(
              'flex items-center justify-center gap-2 rounded-lg px-3 py-2.5 text-sm font-bold',

              view === 'list' ? 'bg-background text-primary shadow-sm' : 'text-secondary',
            )}
          >
            <List size={17} />
            Список
          </button>

          <button
            type="button"
            aria-pressed={view === 'calendar'}
            onClick={() => changeView('calendar')}
            className={cn(
              'flex items-center justify-center gap-2 rounded-lg px-3 py-2.5 text-sm font-bold',

              view === 'calendar' ? 'bg-background text-primary shadow-sm' : 'text-secondary',
            )}
          >
            <CalendarDays size={17} />
            Календарь
          </button>
        </div>

        {events.isPending ? (
          <div
            role="status"
            aria-label="Загрузка мероприятий"
            className="grid gap-4 sm:grid-cols-2 xl:grid-cols-3"
          >
            {Array.from({ length: 3 }, (_, index) => (
              <div key={index} className="h-80 animate-pulse rounded-card bg-tag" />
            ))}
          </div>
        ) : events.isError && !events.data ? (
          <Card className="space-y-4 py-8 text-center">
            <p className="text-sm text-error">{events.error.message}</p>

            <Button onClick={() => void events.refetch()}>Повторить</Button>
          </Card>
        ) : view === 'calendar' ? (
          <EventCalendar
            events={events.data?.items ?? []}
            month={month}
            selectedDate={selectedDate}
            onMonthChange={changeMonth}
            onDateSelect={selectDate}
          />
        ) : events.data?.items.length ? (
          <div className="grid gap-4 sm:grid-cols-2 xl:grid-cols-3 2xl:grid-cols-4">
            {events.data.items.map((event) => (
              <EventCardView key={event.eventId} event={event} />
            ))}
          </div>
        ) : (
          <Card className="space-y-3 py-12 text-center">
            <CalendarDays size={40} className="mx-auto text-primary" />

            <h2 className="font-extrabold">Мероприятий пока нет</h2>

            <p className="text-sm text-muted">
              Опубликованные университетом события появятся здесь.
            </p>
          </Card>
        )}
      </div>
    </section>
  )
}
