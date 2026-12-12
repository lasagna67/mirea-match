import { useInfiniteQuery, useMutation, useQuery, useQueryClient } from '@tanstack/react-query'

import { realSessionRecovery, useSessionStore } from '@/entities/session'
import { apiClient } from '@/shared/api'

import type { components, operations } from '@/shared/api'

export type CatalogKind = 'tags' | 'goals'
export type CatalogTerm = components['schemas']['CatalogTerm']
type CatalogPage = components['schemas']['CatalogTermPage']
type CatalogCreate = components['schemas']['CatalogTermCreate']
type CatalogQuery = NonNullable<operations['listTags']['parameters']['query']>

const catalogKey = (userId: string, kind: CatalogKind) => ['catalog', userId, kind] as const

async function list(kind: CatalogKind, params: CatalogQuery, signal: AbortSignal) {
  return (await apiClient.get<CatalogPage>(`/${kind}`, { params, signal })).data
}

export function useCatalog(userId: string, kind: CatalogKind, q: string) {
  return useInfiniteQuery({
    queryKey: [...catalogKey(userId, kind), 'search', q],
    initialPageParam: '',
    queryFn: ({ pageParam, signal }) =>
      list(kind, { q: q || undefined, cursor: pageParam || undefined, limit: 20 }, signal),
    getNextPageParam: (page) => page.nextCursor ?? undefined,
  })
}

export function useCatalogTitles(userId: string, kind: CatalogKind, ids: string[]) {
  return useQuery({
    queryKey: [...catalogKey(userId, kind), 'selected', ids],
    enabled: ids.length > 0,
    // Catalog has no lookup by ID. Stop paging as soon as every selected ID has a title.
    queryFn: async ({ signal }) => {
      const remaining = new Set(ids)
      const found: CatalogTerm[] = []
      let cursor: string | undefined
      do {
        const page = await list(kind, { cursor, limit: 100 }, signal)
        for (const term of page.items) {
          if (remaining.delete(term.id)) found.push(term)
        }
        cursor = page.nextCursor ?? undefined
      } while (cursor && remaining.size)
      return found
    },
  })
}

export function useCreateCatalogTerm(userId: string, kind: CatalogKind) {
  const cache = useQueryClient()
  return useMutation({
    retry: false,
    mutationFn: async (title: string) => {
      const session = realSessionRecovery.current()
      if (!session || useSessionStore.getState().account?.userId !== userId) {
        throw new DOMException('Session changed', 'AbortError')
      }
      const input: CatalogCreate = { title, scope: 'GLOBAL' }
      const { data } = await apiClient.post<CatalogTerm>(`/${kind}`, input, {
        signal: session.signal,
      })
      session.signal.throwIfAborted()
      void cache.invalidateQueries({ queryKey: catalogKey(userId, kind) })
      return data
    },
  })
}
