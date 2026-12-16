import { Plus, RefreshCw, Search, X } from 'lucide-react'
import { useEffect, useRef, useState } from 'react'

import { useCatalog, useCatalogTitles, useCreateCatalogTerm } from '@/entities/catalog'
import type { Role } from '@/entities/session'
import type { CatalogKind, CatalogTerm, TagType } from '@/entities/catalog'
import { normalizeApiError } from '@/shared/api'
import { Button } from '@/shared/ui/button'
import { Input } from '@/shared/ui/input'

type Props = {
  userId: string
  kind: CatalogKind
  label: string
  limit: number
  type?: TagType
  demoRole?: Role
  canCreate?: boolean
  disabled?: boolean
  ids: string[]
  initialIds?: string[]
  initialTerms?: Pick<CatalogTerm, 'id' | 'title'>[]
  error?: string
  onChange: (ids: string[]) => void
  onCreating?: (creating: boolean) => void
}

const batchSize = 10

function availableTerms(pages: { items: CatalogTerm[] }[], ids: string[]) {
  const unique = new Map(
    pages.flatMap(({ items }) => items.map((term) => [term.id, term] as const)),
  )
  return [...unique.values()].filter(({ id }) => !ids.includes(id))
}

export function CatalogPicker({
  userId,
  kind,
  label,
  limit,
  type,
  demoRole,
  canCreate = false,
  disabled = false,
  ids,
  initialIds = [],
  initialTerms = [],
  error,
  onChange,
  onCreating,
}: Props) {
  const [input, setInput] = useState('')
  const [search, setSearch] = useState('')
  const [chosen, setChosen] = useState<CatalogTerm[]>([])
  const [seen, setSeen] = useState<ReadonlySet<string>>(() => new Set())
  const [previousResults, setPreviousResults] = useState<CatalogTerm[]>([])
  const [heldResults, setHeldResults] = useState<CatalogTerm[]>()
  const refreshRequest = useRef<symbol | undefined>(undefined)
  const target = kind === 'tags' ? { kind, type } : { kind }
  const catalog = useCatalog(userId, target, search, demoRole, true)
  const saved = useCatalogTitles(userId, kind, initialIds, demoRole)
  const create = useCreateCatalogTerm(userId, target, demoRole)
  const pages = catalog.data?.pages ?? []
  const items = pages.flatMap((page) => page.items)
  const available = availableTerms(pages, ids)
  const { fetchNextPage, hasNextPage, isFetching, isFetchNextPageError, isPlaceholderData } =
    catalog
  const remaining =
    !hasNextPage && available.length <= batchSize
      ? available
      : available.filter(({ id }) => !seen.has(id))
  const visibleItems = (
    isPlaceholderData ? previousResults : (heldResults ?? remaining.slice(0, batchSize))
  ).filter(({ id }) => !ids.includes(id))

  useEffect(
    () => () => {
      refreshRequest.current = undefined
    },
    [],
  )

  useEffect(() => {
    // Look ahead when a short page alone does not tell us whether refresh is needed.
    if (
      available.length <= batchSize &&
      hasNextPage &&
      !isFetching &&
      !isFetchNextPageError &&
      !isPlaceholderData &&
      !refreshRequest.current
    ) {
      void fetchNextPage({ cancelRefetch: false })
    }
  }, [
    available.length,
    fetchNextPage,
    hasNextPage,
    isFetching,
    isFetchNextPageError,
    isPlaceholderData,
  ])

  const canRefresh = Boolean(
    heldResults || available.length > visibleItems.length || isFetchNextPageError,
  )
  const titles = new Map(
    [...initialTerms, ...items, ...(saved.data ?? []), ...chosen].map((term) => [
      term.id,
      term.title,
    ]),
  )
  const title = input.trim()
  const full = ids.length >= limit
  const tooLong = [...title].length > 80

  function changeSearch(value: string) {
    if (value === search) return
    refreshRequest.current = undefined
    setHeldResults(undefined)
    setPreviousResults(visibleItems)
    setSeen(new Set())
    setSearch(value)
  }

  async function refresh() {
    if (refreshRequest.current || isFetching || isPlaceholderData) return
    const request = Symbol()
    const previousIds = new Set([...seen, ...visibleItems.map(({ id }) => id)])
    let next = available.filter(({ id }) => !previousIds.has(id))
    let more = hasNextPage
    refreshRequest.current = request
    setHeldResults(visibleItems)
    try {
      while (next.length < batchSize && more) {
        const result = await fetchNextPage({ cancelRefetch: false })
        if (refreshRequest.current !== request || result.isFetchNextPageError) return
        next = availableTerms(result.data?.pages ?? [], ids).filter(
          ({ id }) => !previousIds.has(id),
        )
        more = result.hasNextPage
      }
      setSeen(next.length ? previousIds : new Set())
    } finally {
      if (refreshRequest.current === request) {
        refreshRequest.current = undefined
        setHeldResults(undefined)
      }
    }
  }

  function select(term: CatalogTerm) {
    setChosen((terms) => [...terms.filter(({ id }) => id !== term.id), term])
    if (!ids.includes(term.id) && !full) {
      setSeen((previous) => new Set([...previous, term.id]))
      onChange([...ids, term.id])
    }
  }

  async function createTerm() {
    onCreating?.(true)
    try {
      select(await create.mutateAsync(title))
      setInput('')
      changeSearch('')
    } catch {
      // The mutation error is rendered beside the catalog input.
    } finally {
      onCreating?.(false)
    }
  }

  return (
    <fieldset
      className="min-w-0 space-y-3"
      disabled={disabled || create.isPending}
      data-catalog={kind}
    >
      <legend className="mb-2 text-base font-extrabold">
        {label} ({ids.length}/{limit})
      </legend>
      <div className="flex flex-wrap gap-2" data-catalog-selected>
        {!ids.length && <p className="text-sm text-secondary">Пока ничего не выбрано</p>}
        {ids.map((id, index) => (
          <Button
            key={id}
            size="sm"
            variant="secondary"
            className="h-auto min-h-9 max-w-full gap-1.5 rounded-pill border-0 bg-selected text-left wrap-anywhere lg:h-auto"
            aria-label={`Убрать ${titles.get(id) ?? `значение ${index + 1}`}`}
            onClick={() => onChange(ids.filter((item) => item !== id))}
          >
            <span className="min-w-0">{titles.get(id) ?? `значение ${index + 1}`}</span>
            <X size={15} className="shrink-0" aria-hidden="true" />
          </Button>
        ))}
      </div>
      {saved.isError && (
        <p role="alert" className="text-sm text-error">
          Не удалось загрузить названия выбранных значений.{' '}
          <Button size="sm" variant="secondary" onClick={() => void saved.refetch()}>
            Повторить
          </Button>
        </p>
      )}
      <div className="grid items-end gap-2 min-[450px]:grid-cols-[minmax(0,1fr)_auto]">
        <Input
          name={kind === 'tags' ? 'tagIds' : 'goalIds'}
          label={`Поиск · ${label}`}
          placeholder="Название"
          value={input}
          maxLength={160}
          error={error ?? (tooLong ? 'Максимум 80 символов.' : undefined)}
          onChange={(event) => {
            setInput(event.target.value)
            create.reset()
          }}
          onKeyDown={(event) => {
            if (event.key === 'Enter' && !event.nativeEvent.isComposing) {
              event.preventDefault()
              if (!tooLong) changeSearch(title)
            }
          }}
          endAdornment={
            <Button
              variant="ghost"
              aria-label="Найти"
              className="size-10 p-0 lg:h-10"
              disabled={tooLong}
              onClick={() => changeSearch(title)}
            >
              <Search size={18} aria-hidden="true" />
            </Button>
          }
        />
        {canCreate && (
          <Button
            variant="secondary"
            loading={create.isPending}
            disabled={!title || tooLong || full}
            onClick={() => void createTerm()}
          >
            <Plus size={18} aria-hidden="true" />
            Создать и выбрать
          </Button>
        )}
      </div>
      {full && <p className="text-sm text-secondary">Достигнут лимит выбора</p>}
      {create.isError && (
        <p role="alert" className="text-sm text-error">
          {normalizeApiError(create.error).message}
        </p>
      )}
      {(catalog.isPending || catalog.isPlaceholderData) && (
        <p role="status" className="text-sm text-secondary">
          Загрузка справочника…
        </p>
      )}
      {catalog.isError && (
        <p role="alert" className="text-sm text-error">
          {normalizeApiError(catalog.error).message}{' '}
          <Button size="sm" variant="secondary" onClick={() => void catalog.refetch()}>
            Повторить
          </Button>
        </p>
      )}
      {catalog.isSuccess && !catalog.isPlaceholderData && items.length === 0 && (
        <p className="text-sm text-secondary">Ничего не найдено</p>
      )}
      <div className="flex flex-wrap gap-2" data-catalog-results>
        {visibleItems.map((term) => (
          <Button
            key={term.id}
            size="sm"
            variant="ghost"
            disabled={full}
            className="h-auto min-h-9 max-w-full rounded-pill border border-border bg-surface wrap-anywhere lg:h-auto"
            onClick={() => select(term)}
          >
            {term.title}
          </Button>
        ))}
      </div>
      {!isPlaceholderData && canRefresh && (
        <Button
          size="sm"
          variant="ghost"
          className="size-9 p-0 lg:h-9"
          aria-label="Следующие варианты"
          title="Следующие варианты"
          disabled={isFetching || Boolean(heldResults)}
          onClick={() => void refresh()}
        >
          <RefreshCw
            size={16}
            className={heldResults ? 'animate-spin' : undefined}
            aria-hidden="true"
          />
        </Button>
      )}
    </fieldset>
  )
}
