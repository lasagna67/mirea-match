import { useInfiniteQuery, useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import type { InfiniteData } from '@tanstack/react-query'

import { realSessionRecovery, useDemoSessionStore, useSessionStore } from '@/entities/session'
import type { Role } from '@/entities/session'
import { apiClient } from '@/shared/api'

import type { components, operations } from '@/shared/api'

export type CatalogKind = 'tags' | 'goals'
export type Tag = components['schemas']['Tag']
export type TagType = Tag['type']
export type CatalogTerm = Tag | components['schemas']['CatalogTerm']
type CatalogPage = components['schemas']['TagPage'] | components['schemas']['CatalogTermPage']
type CatalogQuery = NonNullable<operations['listTags']['parameters']['query']>
type CatalogTarget = { kind: 'tags'; type?: TagType } | { kind: 'goals'; type?: never }

const catalogKey = (userId: string, kind: CatalogKind) => ['catalog', userId, kind] as const

async function list(
  kind: CatalogKind,
  params: CatalogQuery,
  signal?: AbortSignal,
  demoRole?: Role,
) {
  const config = { params, signal, headers: demoRole ? { 'X-Demo-Role': demoRole } : undefined }
  return kind === 'tags'
    ? (await apiClient.get<components['schemas']['TagPage']>('/tags', config)).data
    : (await apiClient.get<components['schemas']['CatalogTermPage']>('/goals', config)).data
}

export function useCatalog(
  userId: string,
  target: CatalogTarget,
  q: string,
  demoRole?: Role,
  keepPreviousResults = false,
) {
  return useInfiniteQuery({
    queryKey: [...catalogKey(userId, target.kind), 'search', target.type, q],
    placeholderData: keepPreviousResults
      ? (previous: InfiniteData<CatalogPage, string> | undefined, query) =>
          query?.queryKey[1] === userId ? previous : undefined
      : undefined,
    initialPageParam: '',
    queryFn: ({ pageParam, signal }) =>
      list(
        target.kind,
        { type: target.type, q: q || undefined, cursor: pageParam || undefined, limit: 20 },
        signal,
        demoRole,
      ),
    getNextPageParam: (page, _pages, _cursor, cursors) =>
      page.nextCursor && !cursors.includes(page.nextCursor) ? page.nextCursor : undefined,
  })
}

export async function getCatalogTitles(
  kind: CatalogKind,
  ids: string[],
  signal?: AbortSignal,
  demoRole?: Role,
) {
  const remaining = new Set(ids)
  const found: CatalogTerm[] = []
  let cursor: string | undefined
  while (remaining.size) {
    const page = await list(kind, { cursor, limit: 100 }, signal, demoRole)
    for (const term of page.items) {
      if (remaining.delete(term.id)) found.push(term)
    }
    cursor = page.nextCursor ?? undefined
    if (!cursor) break
  }
  return found
}

export function useCatalogTitles(
  userId: string,
  kind: CatalogKind,
  ids: string[],
  demoRole?: Role,
) {
  const cache = useQueryClient()
  return useQuery<CatalogTerm[]>({
    // Reuse known terms while a changed selection resolves its titles.
    placeholderData: (previous) => {
      const known = cache.getQueriesData<CatalogTerm[] | { pages: { items: CatalogTerm[] }[] }>({
        queryKey: catalogKey(userId, kind),
      })
      const terms = new Map<string, CatalogTerm>()
      for (const [, data] of known) {
        for (const term of Array.isArray(data)
          ? data
          : (data?.pages.flatMap((page) => page.items) ?? []))
          terms.set(term.id, term)
      }
      for (const term of previous ?? []) terms.set(term.id, term)
      const selected = ids.flatMap((id) => (terms.has(id) ? [terms.get(id)!] : []))
      return selected.length || !ids.length ? selected : undefined
    },
    queryKey: [...catalogKey(userId, kind), 'selected', ids],
    enabled: ids.length > 0,
    queryFn: ({ signal }) => getCatalogTitles(kind, ids, signal, demoRole),
  })
}

export function useCreateCatalogTerm(userId: string, target: CatalogTarget, demoRole?: Role) {
  const cache = useQueryClient()
  return useMutation({
    retry: false,
    mutationFn: async (title: string) => {
      const session = demoRole ? undefined : realSessionRecovery.current()
      if (
        demoRole
          ? demoRole !== 'admin' || useDemoSessionStore.getState().role !== demoRole
          : !session ||
            useSessionStore.getState().account?.userId !== userId ||
            useSessionStore.getState().account?.role !== 'ADMIN'
      ) {
        throw new DOMException('Session changed or access denied', 'AbortError')
      }
      const config = {
        signal: session?.signal,
        headers: demoRole ? { 'X-Demo-Role': demoRole } : undefined,
      }
      const goal: components['schemas']['CatalogTermCreate'] = { title, scope: 'GLOBAL' }
      let data: CatalogTerm
      if (target.kind === 'tags') {
        if (!target.type) throw new Error('Выберите тип тега')
        const input: components['schemas']['TagCreate'] = { ...goal, type: target.type }
        data = (await apiClient.post<Tag>('/tags', input, config)).data
      } else {
        data = (await apiClient.post<components['schemas']['CatalogTerm']>('/goals', goal, config))
          .data
      }
      session?.signal.throwIfAborted()
      if (demoRole && useDemoSessionStore.getState().role !== demoRole)
        throw new DOMException('Session changed', 'AbortError')
      void cache.invalidateQueries({ queryKey: catalogKey(userId, target.kind) })
      return data
    },
  })
}
