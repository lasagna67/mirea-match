import { expect, it } from 'vitest'

import { useSearchNavigationStore } from './search-navigation.store'

it('remembers the last filtered search and resets to the default', () => {
  useSearchNavigationStore.getState().rememberSearch('/search?mode=TEAM&skill=Go')
  expect(useSearchNavigationStore.getState().lastSearchPath).toBe('/search?mode=TEAM&skill=Go')
  useSearchNavigationStore.getState().resetSearch()
  expect(useSearchNavigationStore.getState().lastSearchPath).toBe('/search')
})
