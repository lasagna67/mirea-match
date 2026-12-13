import { useInfiniteQuery } from '@tanstack/react-query'

import { CalendarDays, List, Plus } from 'lucide-react'

import { Link, useSearchParams } from 'react-router'

import {
  EventCardView,
  eventQueries,
  getTodayKey,
  getMonthDays,
  shiftMonth,
  useEventViewer,
} from '@/entities/event'

import { EventCalendar } from '@/widgets/event-calendar'

import { cn } from '@/shared/lib/cn'
import { Button } from '@/shared/ui/button'
import { Card } from '@/shared/ui/card'
import { PageHeader } from '@/shared/ui/page-header'

export function EventsPage({ real = false }: { real?: boolean }) {
  const [params, setParams] = useSearchParams()

  const { accountId, canManage } = useEventViewer(real)
  const relationParam = params.get('relation')
  const relation =
    relationParam === 'created' || relationParam === 'joined' ? relationParam : undefined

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

  const events = useInfiniteQuery(eventQueries.pages({ ...filters, relation }, accountId))
  const items = events.data?.pages.flatMap((page) => page.items) ?? []

  function setViewParams(values: Record<string, string>) {
    setParams(relation ? { ...values, relation } : values)
  }

  function changeView(next: 'list' | 'calendar') {
    if (next === 'list') {
      setViewParams({})
      return
    }

    setViewParams({
      view: 'calendar',
      month,
    })
  }

  function changeMonth(offset: number) {
    setViewParams({
      view: 'calendar',
      month: shiftMonth(month, offset),
    })
  }

  function selectDate(date: string | null) {
    setViewParams(date ? { view: 'calendar', month, date } : { view: 'calendar', month })
  }

  return (
    <section className="min-h-full md:bg-surface">
      <PageHeader
        title="Мероприятия"
        className="mx-auto w-full max-w-content md:bg-transparent md:px-8 md:py-6"
        action={
          canManage ? (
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

      <div className="mx-auto w-full max-w-content space-y-5 px-4 pb-8 md:px-8">
        <p className="max-w-2xl text-sm leading-relaxed text-secondary">
          {real
            ? 'Здесь можно отметить участие в мероприятии.'
            : 'Отметь мероприятие, чтобы найти людей, которые тоже собираются его посетить.'}
        </p>

        <div className="space-y-2">
          <div className="flex flex-col gap-4 md:flex-row md:items-end md:justify-between">
            <label className="block w-full max-w-sm space-y-1 text-sm font-semibold">
              <span>Показывать мероприятия</span>
              <select
                className="block h-11 w-full rounded-button border border-input-border bg-background px-3 text-foreground"
                value={relation ?? ''}
                onChange={(event) => {
                  const next = new URLSearchParams(params)
                  if (event.target.value) next.set('relation', event.target.value)
                  else next.delete('relation')
                  setParams(next)
                }}
              >
                <option value="">Все</option>
                <option value="joined">С моим участием</option>
                {canManage && <option value="created">Созданные мной</option>}
              </select>
            </label>

            <div
              role="group"
              aria-label="Вид мероприятий"
              className="grid h-11 w-full max-w-sm grid-cols-2 gap-1 rounded-xl bg-tag p-1 md:w-auto"
            >
              <button
                type="button"
                aria-pressed={view === 'list'}
                onClick={() => changeView('list')}
                className={cn(
                  'flex h-9 items-center justify-center gap-2 rounded-lg px-3 text-sm font-bold',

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
                  'flex h-9 items-center justify-center gap-2 rounded-lg px-3 text-sm font-bold',

                  view === 'calendar' ? 'bg-background text-primary shadow-sm' : 'text-secondary',
                )}
              >
                <CalendarDays size={17} />
                Календарь
              </button>
            </div>
          </div>
          <p className="text-xs text-muted">Фильтрация по тегам пока недоступна.</p>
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
            events={items}
            month={month}
            selectedDate={selectedDate}
            onMonthChange={changeMonth}
            onDateSelect={selectDate}
          />
        ) : items.length ? (
          <div className="grid gap-4 sm:grid-cols-2 xl:grid-cols-3">
            {items.map((event) => (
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
        {events.isError && events.data && (
          <p role="alert" className="text-sm text-error">
            {events.error.message}
          </p>
        )}
        {events.isRefetchError && !events.isFetchNextPageError && (
          <Button variant="secondary" onClick={() => void events.refetch()}>
            Повторить обновление
          </Button>
        )}
        {events.hasNextPage && view === 'calendar' && (
          <p className="text-xs text-muted">Календарь показывает загруженные мероприятия.</p>
        )}
        {events.hasNextPage && (
          <Button
            variant="secondary"
            loading={events.isFetchingNextPage}
            disabled={events.isFetching}
            onClick={() => void events.fetchNextPage()}
          >
            {events.isFetchNextPageError ? 'Повторить загрузку' : 'Загрузить ещё мероприятия'}
          </Button>
        )}
      </div>
    </section>
  )
}
