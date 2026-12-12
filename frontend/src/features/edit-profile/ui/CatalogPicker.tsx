import { useState } from 'react'

import { useCatalog, useCatalogTitles, useCreateCatalogTerm } from '@/entities/catalog'
import type { CatalogKind, CatalogTerm } from '@/entities/catalog'
import { normalizeApiError } from '@/shared/api'
import { Button } from '@/shared/ui/button'
import { Input } from '@/shared/ui/input'

type Props = {
  userId: string
  kind: CatalogKind
  label: string
  limit: number
  ids: string[]
  initialIds: string[]
  error?: string
  onChange: (ids: string[]) => void
  onCreating: (creating: boolean) => void
}

export function CatalogPicker({
  userId,
  kind,
  label,
  limit,
  ids,
  initialIds,
  error,
  onChange,
  onCreating,
}: Props) {
  const [input, setInput] = useState('')
  const [search, setSearch] = useState('')
  const [chosen, setChosen] = useState<CatalogTerm[]>([])
  const catalog = useCatalog(userId, kind, search)
  const saved = useCatalogTitles(userId, kind, initialIds)
  const create = useCreateCatalogTerm(userId, kind)
  const items = catalog.data?.pages.flatMap((page) => page.items) ?? []
  const titles = new Map(
    [...items, ...(saved.data ?? []), ...chosen].map((term) => [term.id, term.title]),
  )
  const title = input.trim()
  const full = ids.length >= limit

  function select(term: CatalogTerm) {
    setChosen((terms) => [...terms.filter(({ id }) => id !== term.id), term])
    if (!ids.includes(term.id) && !full) onChange([...ids, term.id])
  }

  async function createTerm() {
    onCreating(true)
    try {
      select(await create.mutateAsync(title))
      setInput('')
      setSearch('')
    } catch {
      // The mutation error is rendered beside the catalog input.
    } finally {
      onCreating(false)
    }
  }

  return (
    <fieldset className="min-w-0 space-y-3" disabled={create.isPending}>
      <legend className="text-sm font-extrabold">
        {label} ({ids.length}/{limit})
      </legend>
      <div className="flex flex-wrap gap-2">
        {ids.map((id, index) => (
          <Button
            key={id}
            size="sm"
            variant="secondary"
            className="h-auto min-h-9 max-w-full wrap-anywhere"
            onClick={() => onChange(ids.filter((item) => item !== id))}
          >
            Убрать {titles.get(id) ?? `значение ${index + 1}`}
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
      <Input
        name={kind === 'tags' ? 'tagIds' : 'goalIds'}
        label={`Поиск · ${label}`}
        value={input}
        maxLength={160}
        error={error}
        onChange={(event) => {
          setInput(event.target.value)
          create.reset()
        }}
        onKeyDown={(event) => {
          if (event.key === 'Enter') {
            event.preventDefault()
            if ([...title].length <= 80) setSearch(title)
          }
        }}
      />
      <div className="flex flex-wrap gap-2">
        <Button
          variant="secondary"
          size="sm"
          disabled={[...title].length > 80}
          onClick={() => setSearch(title)}
        >
          Найти
        </Button>
        <Button
          variant="secondary"
          size="sm"
          loading={create.isPending}
          disabled={!title || [...title].length > 80 || full}
          onClick={() => void createTerm()}
        >
          Создать и выбрать
        </Button>
      </div>
      {create.isError && (
        <p role="alert" className="text-sm text-error">
          {normalizeApiError(create.error).message}
        </p>
      )}
      {catalog.isPending && (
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
      {catalog.isSuccess && items.length === 0 && (
        <p className="text-sm text-secondary">Ничего не найдено</p>
      )}
      <div className="flex flex-wrap gap-2">
        {items
          .filter(({ id }) => !ids.includes(id))
          .map((term) => (
            <Button
              key={term.id}
              size="sm"
              variant="ghost"
              disabled={full}
              className="h-auto min-h-9 max-w-full wrap-anywhere"
              onClick={() => select(term)}
            >
              {term.title}
            </Button>
          ))}
      </div>
      {catalog.hasNextPage && (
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
