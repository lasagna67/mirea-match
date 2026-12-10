import { create } from 'zustand'

type SearchNavigationState = {
  lastSearchPath: string

  rememberSearch: (path: string) => void
  resetSearch: () => void
}

export const useSearchNavigationStore = create<SearchNavigationState>()((set) => ({
  lastSearchPath: '/search',

  rememberSearch: (path) => set({ lastSearchPath: path }),

  resetSearch: () => set({ lastSearchPath: '/search' }),
}))
