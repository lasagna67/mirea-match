import { useQuery } from '@tanstack/react-query'

import { Link, useSearchParams } from 'react-router'

import { SearchX, SlidersHorizontal } from 'lucide-react'

import {
  CandidateCard,
  discoveryQueries,
  getActiveFiltersCount,
  getDefaultFilters,
  readSearchParams,
  searchModes,
  writeSearchParams,
} from '@/entities/discovery'

import { EventSelect, SearchModes } from '@/features/search-filters'

import { cn } from '@/shared/lib/cn'
import { Brand } from '@/shared/ui/brand'
import { Button } from '@/shared/ui/button'
import { Card } from '@/shared/ui/card'
import { PageHeader } from '@/shared/ui/page-header'

export function SearchPage() {
  const [params, setParams] = useSearchParams()

  const filters = readSearchParams(params)

  const search = writeSearchParams(filters).toString()

  const activeCount = getActiveFiltersCount(filters)

  const modeInfo = searchModes.find((mode) => mode.value === filters.mode)

  const { data, isPending, isError, error, refetch } = useQuery(discoveryQueries.list(filters))

  const requiresEvent = filters.mode === 'EVENTS' && !filters.eventId

  const candidate = data?.items[0]

  return (
    <section className="min-h-full md:bg-surface">
      <PageHeader
        title={
          <>
            <Brand className="md:hidden" />

            <span className="hidden md:inline">Поиск студентов</span>
          </>
        }
        className="md:bg-transparent md:px-8 md:py-6"
        action={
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
              <span className="absolute -top-1 -right-1 grid size-5 place-items-center rounded-full bg-primary text-[10px] font-bold text-white">
                {activeCount}
              </span>
            )}
          </Link>
        }
      />

      <div className="mx-auto max-w-[1100px] px-4 pb-8 md:px-8">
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
            ) : isError ? (
              <Card className="space-y-4">
                <h2 className="font-bold">Не удалось загрузить анкеты</h2>

                <p className="text-sm text-error">{error.message}</p>

                <Button onClick={() => void refetch()}>Повторить</Button>
              </Card>
            ) : candidate ? (
              <>
                <Link
                  to={`/search/${encodeURIComponent(candidate.userId)}?${search}`}
                  className="block rounded-card focus-visible:ring-2 focus-visible:ring-primary focus-visible:outline-none"
                >
                  <CandidateCard candidate={candidate} mode={filters.mode} />
                </Link>

                <p className="text-center text-xs text-muted">
                  Нажмите на карточку, чтобы открыть анкету
                </p>
              </>
            ) : (
              <Card className="space-y-3 py-12 text-center">
                <SearchX size={36} className="mx-auto text-primary" />

                <h2 className="text-lg font-bold">Никого не нашли</h2>

                <p className="text-sm text-secondary">Попробуйте изменить фильтры поиска.</p>

                <Button
                  variant="secondary"
                  onClick={() => setParams(writeSearchParams(getDefaultFilters(filters.mode)))}
                >
                  Сбросить фильтры
                </Button>
              </Card>
            )}

            <p className="text-center text-xs text-muted">
              {!requiresEvent && data ? `Найдено анкет: ${data.items.length}` : null}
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
          </aside>
        </div>
      </div>
    </section>
  )
}
