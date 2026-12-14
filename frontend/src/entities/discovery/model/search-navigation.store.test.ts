import { expect, it } from 'vitest'

import { useSearchNavigationStore } from './search-navigation.store'

it('remembers the last filtered search and resets to the default', () => {
  useSearchNavigationStore.getState().rememberSearch('/search?mode=TEAM&skill=Go')
  expect(useSearchNavigationStore.getState().lastSearchPath).toBe('/search?mode=TEAM&skill=Go')
  useSearchNavigationStore.getState().resetSearch()
  expect(useSearchNavigationStore.getState().lastSearchPath).toBe('/search')
})

it('keeps the opened candidate for the same search and clears it when filters change', () => {
  const store = useSearchNavigationStore.getState()
  store.rememberSearch('/search?mode=TEAM', 'candidate-id')
  store.rememberSearch('/search?mode=TEAM')
  expect(useSearchNavigationStore.getState().candidateId).toBe('candidate-id')
  store.rememberSearch('/search?mode=FRIENDS')
  expect(useSearchNavigationStore.getState().candidateId).toBeNull()
  store.rememberSearch('/search?mode=FRIENDS', 'another-id')
  store.resetSearch()
  expect(useSearchNavigationStore.getState()).toMatchObject({
    lastSearchPath: '/search',
    candidateId: null,
  })
})
