import { expect, it } from 'vitest'

import { useThemeStore } from './theme.store'

it('toggles and persists the theme', () => {
  const { toggleTheme } = useThemeStore.getState()
  toggleTheme()
  expect(useThemeStore.getState().theme).toBe('dark')
  expect(localStorage.getItem('matcher-theme')).toContain('"theme":"dark"')
  toggleTheme()
  expect(useThemeStore.getState().theme).toBe('light')
})
