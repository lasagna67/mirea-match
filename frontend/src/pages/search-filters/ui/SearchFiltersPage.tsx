import { useState } from 'react'

import { useNavigate, useSearchParams } from 'react-router'

import {
  getDefaultFilters,
  getSearchPath,
  readSearchParams,
  searchModes,
  writeSearchParams,
} from '@/entities/discovery'

import type { Gender, SearchFilters } from '@/entities/discovery'

import { useCatalog, useCatalogTitles } from '@/entities/catalog'
import { useDemoSessionStore, useSessionStore } from '@/entities/session'
import { Input } from '@/shared/ui/input'

import { EventSelect } from '@/features/search-filters'

import { cn } from '@/shared/lib/cn'

import { Button } from '@/shared/ui/button'
import { Card } from '@/shared/ui/card'
import { PageHeader } from '@/shared/ui/page-header'
import { TagEditor } from '@/shared/ui/tag-editor'

const genderOptions: {
  value: Gender | ''
  label: string
}[] = [
  { value: '', label: 'Любой' },
  { value: 'MALE', label: 'Мужской' },
  { value: 'FEMALE', label: 'Женский' },
]

function CatalogFilter({
  label,
  type,
  value,
  onChange,
}: {
  label: string
  type?: 'INTEREST' | 'SKILL'
  value: string[]
  onChange: (ids: string[]) => void
}) {
  const role = useDemoSessionStore((state) => state.role)
  const accountId = useSessionStore((state) => state.account?.userId)
  const user = accountId ?? role ?? 'search'
  const [q, setQ] = useState('')
  const target = type ? { kind: 'tags' as const, type } : { kind: 'goals' as const }
  const catalog = useCatalog(user, target, q, role ?? undefined)
  const selected = useCatalogTitles(user, target.kind, value, role ?? undefined)
  const items = catalog.data?.pages.flatMap((page) => page.items) ?? []
  const labels = new Map([...items, ...(selected.data ?? [])].map(({ id, title }) => [id, title]))
  return (
    <div className="space-y-3">
      <TagEditor
        title={label}
        options={items.map(({ id }) => id)}
        labels={labels}
        value={value}
        onChange={(ids) => {
          if (ids.length <= 20) onChange(ids)
        }}
        allowCustom={false}
      />
      <Input
        label={`Поиск · ${label}`}
        value={q}
        maxLength={80}
        onChange={(event) => setQ(event.target.value)}
      />
      {catalog.hasNextPage && (
        <Button size="sm" onClick={() => void catalog.fetchNextPage()}>
          Ещё
        </Button>
      )}
      {catalog.isError && (
        <Button size="sm" onClick={() => void catalog.refetch()}>
          Повторить загрузку
        </Button>
      )}
    </div>
  )
}

function FilterForm({ initial }: { initial: SearchFilters }) {
  const navigate = useNavigate()

  const [draft, setDraft] = useState(initial)

  const modeInfo = searchModes.find((mode) => mode.value === draft.mode)

  function update<K extends keyof SearchFilters>(key: K, value: SearchFilters[K]) {
    setDraft((previous) => ({
      ...previous,
      [key]: value,
    }))
  }

  function apply() {
    navigate(getSearchPath(draft), {
      replace: true,
    })
  }

  function cancel() {
    navigate(getSearchPath(initial), {
      replace: true,
    })
  }

  return (
    <section className="min-h-full md:bg-surface">
      <PageHeader
        title="Фильтры"
        onBack={cancel}
        className="mx-auto w-full max-w-[1000px] md:bg-transparent md:px-8 md:py-6"
      />

      <div className="mx-auto w-full max-w-[1000px] space-y-5 px-4 pb-8 md:px-8">
        <div className="rounded-button bg-selected p-3 text-sm font-bold text-primary">
          Режим: {modeInfo?.label}
        </div>

        <div className="grid gap-4 lg:grid-cols-2 lg:items-start">
          {draft.mode === 'FRIENDS' && (
            <>
              <Card className="space-y-4">
                <fieldset className="space-y-3">
                  <legend className="text-sm font-extrabold">Пол</legend>

                  <div className="flex flex-wrap gap-2">
                    {genderOptions.map(({ value, label }) => (
                      <button
                        key={value}
                        type="button"
                        aria-pressed={draft.gender === value}
                        onClick={() => update('gender', value)}
                        className={cn(
                          'min-h-9 rounded-pill border px-3 py-1.5 text-sm font-medium',

                          draft.gender === value
                            ? 'border-primary bg-selected text-primary'
                            : 'border-input-border bg-background text-secondary',
                        )}
                      >
                        {label}
                      </button>
                    ))}
                  </div>
                </fieldset>
              </Card>

              <Card>
                <CatalogFilter
                  label="Интересы"
                  type="INTEREST"
                  value={draft.interests}
                  onChange={(value) => update('interests', value)}
                />
              </Card>
            </>
          )}

          {draft.mode === 'TEAM' && (
            <Card className="space-y-4">
              <CatalogFilter
                label="Hard skills"
                type="SKILL"
                value={draft.skills}
                onChange={(value) => update('skills', value)}
              />

              <p className="text-xs leading-relaxed text-muted">
                Будут показаны студенты, обладающие хотя бы одним из выбранных навыков.
              </p>
            </Card>
          )}

          <Card className="space-y-3">
            <CatalogFilter
              label="Цели"
              value={draft.goalIds}
              onChange={(ids) => update('goalIds', ids)}
            />
            <TagEditor
              title="Курс"
              options={['1', '2', '3', '4', '5', '6']}
              value={draft.courses}
              onChange={(courses) => update('courses', courses)}
              allowCustom={false}
            />
            <TagEditor
              title="Институт"
              options={[]}
              value={draft.institutes}
              onChange={(values) => {
                if (values.length <= 20) update('institutes', values)
              }}
            />
          </Card>

          {draft.mode === 'EVENTS' && (
            <Card>
              <EventSelect
                value={draft.eventId}
                onChange={(eventId) => update('eventId', eventId)}
              />
            </Card>
          )}
        </div>

        <div className="flex gap-3 border-t border-border pt-4">
          <Button
            variant="secondary"
            onClick={() => setDraft(getDefaultFilters(draft.mode))}
            className="flex-1 md:min-w-36 md:flex-none"
          >
            Сбросить
          </Button>

          <Button onClick={apply} className="flex-1 md:min-w-36 md:flex-none">
            Применить
          </Button>
        </div>
      </div>
    </section>
  )
}

export function SearchFiltersPage() {
  const [params] = useSearchParams()

  const initial = readSearchParams(params)

  return <FilterForm key={writeSearchParams(initial).toString()} initial={initial} />
}
