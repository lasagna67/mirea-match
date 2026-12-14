import { create } from 'zustand'

type SearchNavigationState = {
  lastSearchPath: string
  candidateId: string | null

  rememberSearch: (path: string, candidateId?: string) => void
  resetSearch: () => void
}

export const useSearchNavigationStore = create<SearchNavigationState>()((set) => ({
  lastSearchPath: '/search',
  candidateId: null,

  rememberSearch: (path, candidateId) =>
    set((state) => ({
      lastSearchPath: path,
      candidateId: candidateId ?? (path === state.lastSearchPath ? state.candidateId : null),
    })),

  resetSearch: () => set({ lastSearchPath: '/search', candidateId: null }),
}))
