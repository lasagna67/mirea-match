import { Plus, Search, X } from 'lucide-react'
import { useState } from 'react'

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
  initialLimit?: number
  keepPreviousResults?: boolean
  ids: string[]
  initialIds?: string[]
  initialTerms?: Pick<CatalogTerm, 'id' | 'title'>[]
  error?: string
  onChange: (ids: string[]) => void
  onCreating?: (creating: boolean) => void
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
  initialLimit,
  keepPreviousResults = false,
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
  const target = kind === 'tags' ? { kind, type } : { kind }
  const catalog = useCatalog(userId, target, search, demoRole, keepPreviousResults)
  const saved = useCatalogTitles(userId, kind, initialIds, demoRole)
  const create = useCreateCatalogTerm(userId, target, demoRole)
  const items = catalog.data?.pages.flatMap((page) => page.items) ?? []
  const available = items.filter(({ id }) => !ids.includes(id))
  const visibleItems =
    kind === 'tags' && !search
      ? initialLimit === undefined
        ? items.slice(0, 20).filter(({ id }) => !ids.includes(id))
        : available.slice(0, initialLimit)
      : available
  const titles = new Map(
    [...initialTerms, ...items, ...(saved.data ?? []), ...chosen].map((term) => [
      term.id,
      term.title,
    ]),
  )
  const title = input.trim()
  const full = ids.length >= limit
  const tooLong = [...title].length > 80

  function select(term: CatalogTerm) {
    setChosen((terms) => [...terms.filter(({ id }) => id !== term.id), term])
    if (!ids.includes(term.id) && !full) onChange([...ids, term.id])
  }

  async function createTerm() {
    onCreating?.(true)
    try {
      select(await create.mutateAsync(title))
      setInput('')
      setSearch('')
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
              if (!tooLong) setSearch(title)
            }
          }}
          endAdornment={
            <Button
              variant="ghost"
              aria-label="Найти"
              className="size-10 p-0 lg:h-10"
              disabled={tooLong}
              onClick={() => setSearch(title)}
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
      {!catalog.isPlaceholderData &&
        catalog.hasNextPage &&
        (kind !== 'tags' || Boolean(search)) && (
          <Button
            size="sm"
            variant="secondary"
            loading={catalog.isFetchingNextPage}
            disabled={catalog.isFetching}
            onClick={() => void catalog.fetchNextPage()}
          >
            Ещё
          </Button>
        )}
    </fieldset>
  )
}
