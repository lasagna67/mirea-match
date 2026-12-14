import { useInfiniteQuery, useQuery } from '@tanstack/react-query'

import { Link, useSearchParams } from 'react-router'

import { Bell, SearchX, SlidersHorizontal } from 'lucide-react'

import {
  discoveryQueries,
  getActiveFiltersCount,
  getDefaultFilters,
  readSearchParams,
  searchModes,
  useSearchNavigationStore,
  writeSearchParams,
} from '@/entities/discovery'

import { notificationQueries } from '@/entities/notification'
import { useDemoSessionStore, useSessionStore } from '@/entities/session'

import { EventSelect, SearchModes } from '@/features/search-filters'

import { cn } from '@/shared/lib/cn'
import { Brand } from '@/shared/ui/brand'
import { Button } from '@/shared/ui/button'
import { Card } from '@/shared/ui/card'
import { PageHeader } from '@/shared/ui/page-header'

import { useNavigate } from 'react-router'

import { CandidateSwiper } from '@/features/swipe-candidate'

export function SearchPage({ real = false }: { real?: boolean }) {
  const navigate = useNavigate()
  const candidateId = useSearchNavigationStore((state) => state.candidateId)
  const rememberSearch = useSearchNavigationStore((state) => state.rememberSearch)
  const accountId = useSessionStore((state) => state.account?.userId)
  const demoRole = useDemoSessionStore((state) => state.role)
  const { data: unreadCount = 0 } = useQuery(
    notificationQueries.unreadCount(accountId, accountId ? undefined : (demoRole ?? undefined)),
  )

  const [params, setParams] = useSearchParams()

  const filters = readSearchParams(params)

  const search = writeSearchParams(filters).toString()

  const activeCount = getActiveFiltersCount(filters)

  const modeInfo = searchModes.find((mode) => mode.value === filters.mode)

  const {
    data,
    isPending,
    isError,
    error,
    refetch,
    hasNextPage,
    fetchNextPage,
    isFetchingNextPage,
    isFetchNextPageError,
  } = useInfiniteQuery(discoveryQueries.list(filters))

  const candidates = data?.pages.flatMap((page) => page.items) ?? []
  const remembered = candidates.find((candidate) => candidate.userId === candidateId)
  const visibleCandidates = remembered
    ? [remembered, ...candidates.filter((candidate) => candidate.userId !== candidateId)]
    : candidates

  const requiresEvent = filters.mode === 'EVENTS' && !filters.eventId

  return (
    <section className="min-h-full overflow-x-clip md:bg-surface">
      <PageHeader
        title={
          real ? (
            'Поиск'
          ) : (
            <>
              <Brand className="md:hidden" />

              <span className="hidden md:inline">Поиск студентов</span>
            </>
          )
        }
        className="mx-auto w-full max-w-[1100px] md:bg-transparent md:px-8 md:py-6"
        action={
          <div className="flex items-center gap-3">
            <Link
              to="/notifications"
              aria-label="Уведомления"
              className="relative grid size-11 place-items-center rounded-full border border-border bg-background text-foreground transition-colors"
            >
              <Bell size={20} />
              {unreadCount > 0 && (
                <span className="absolute -top-1 -right-1 grid h-5 min-w-5 place-items-center rounded-full bg-primary px-1 text-[10px] font-bold text-on-primary">
                  {unreadCount > 99 ? '99+' : unreadCount}
                </span>
              )}
            </Link>
            <Link
              to={`/search/filters?${search}`}
              aria-label={`Фильтры: ${activeCount}`}
              className={cn(
                'relative grid size-11 place-items-center rounded-full border transition-colors',

                activeCount
                  ? 'border-primary bg-selected text-primary'
                  : 'border-border bg-background text-foreground',
              )}
            >
              <SlidersHorizontal size={20} />

              {activeCount > 0 && (
                <span className="absolute -top-1 -right-1 grid size-5 place-items-center rounded-full bg-primary text-[10px] font-bold text-on-primary">
                  {activeCount}
                </span>
              )}
            </Link>
          </div>
        }
      />

      <div className="mx-auto w-full max-w-[1100px] px-4 pb-8 md:px-8">
        <div className="grid gap-6 lg:grid-cols-[minmax(0,440px)_minmax(0,1fr)] lg:justify-center">
          <div className="mx-auto w-full max-w-[440px] space-y-4">
            <SearchModes
              value={filters.mode}
              onChange={(mode) => {
                if (mode !== filters.mode) {
                  setParams(writeSearchParams(getDefaultFilters(mode)))
                }
              }}
            />

            {filters.mode === 'EVENTS' && (
              <EventSelect
                value={filters.eventId}
                onChange={(eventId) =>
                  setParams(
                    writeSearchParams({
                      ...filters,
                      eventId,
                    }),
                  )
                }
              />
            )}

            {requiresEvent ? (
              <Card className="space-y-3 py-12 text-center">
                <SearchX size={36} className="mx-auto text-primary" />

                <h2 className="font-bold">Выберите мероприятие</h2>

                <p className="text-sm text-muted">
                  Найдём студентов, которые тоже заинтересованы в этом событии.
                </p>
              </Card>
            ) : isPending ? (
              <div
                role="status"
                aria-label="Загрузка кандидатов"
                className="space-y-4 rounded-card border border-border bg-background p-4"
              >
                <div className="h-72 animate-pulse rounded-button bg-tag" />

                <div className="h-6 w-2/3 animate-pulse rounded bg-tag" />

                <div className="h-12 animate-pulse rounded bg-tag" />
              </div>
            ) : isError && !data ? (
              <Card className="space-y-4">
                <h2 className="font-bold">Не удалось загрузить анкеты</h2>

                <p className="text-sm text-error">{error.message}</p>

                <Button onClick={() => void refetch()}>Повторить</Button>
              </Card>
            ) : (
              <CandidateSwiper
                key={search}
                candidates={visibleCandidates}
                mode={filters.mode}
                onOpenProfile={(userId) => {
                  rememberSearch(`/search?${search}`, userId)
                  navigate(`/search/${encodeURIComponent(userId)}?${search}`)
                }}
                onMatch={(matchId) => navigate(`/matches/${encodeURIComponent(matchId)}/success`)}
                onResetFilters={() => setParams(writeSearchParams(getDefaultFilters(filters.mode)))}
              />
            )}

            {hasNextPage && (
              <Button
                variant="secondary"
                className="w-full"
                loading={isFetchingNextPage}
                onClick={() => void fetchNextPage()}
              >
                {isFetchNextPageError ? 'Повторить загрузку' : 'Загрузить ещё анкеты'}
              </Button>
            )}
            <p className="text-center text-xs text-muted">
              {!requiresEvent && data ? `Найдено анкет: ${candidates.length}` : null}
            </p>
          </div>

          {/* Desktop information panel */}
          <aside className="hidden space-y-4 lg:block">
            <Card className="space-y-3">
              <h2 className="text-lg font-extrabold">{modeInfo?.label}</h2>

              <p className="text-sm leading-relaxed text-secondary">{modeInfo?.description}</p>
            </Card>

            <Card className="space-y-3">
              <h2 className="font-extrabold">Активные фильтры</h2>

              <p className="text-sm text-secondary">Выбрано: {activeCount}</p>

              <Link to={`/search/filters?${search}`} className="text-sm font-bold text-primary">
                Изменить фильтры
              </Link>
            </Card>

            <Card className="space-y-4">
              <h2 className="font-extrabold">Управление</h2>

              <div className="space-y-3 text-sm text-secondary">
                <div className="flex items-center justify-between gap-2">
                  <span>Пропустить анкету</span>

                  <kbd className="rounded-md bg-tag px-2 py-1">←</kbd>
                </div>

                <div className="flex items-center justify-between gap-2">
                  <span>Выразить интерес</span>

                  <kbd className="rounded-md bg-tag px-2 py-1">→</kbd>
                </div>

                <div className="flex items-center justify-between gap-2">
                  <span>Открыть анкету</span>

                  <kbd className="rounded-md bg-tag px-2 py-1">Enter</kbd>
                </div>
              </div>

              <p className="text-xs leading-relaxed text-muted">
                Выберите карточку клавишей Tab для управления стрелками. Также можно перетаскивать
                её мышью.
              </p>
            </Card>
          </aside>
        </div>
      </div>
    </section>
  )
}
