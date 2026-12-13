import { StrictMode } from 'react'
import { createRoot } from 'react-dom/client'

import '@fontsource-variable/manrope'
import '@/app/styles/index.css'

import { App } from '@/app/App'

import { useThemeStore } from '@/shared/model/theme.store'

import type { Theme } from '@/shared/model/theme.store'

function applyTheme(theme: Theme) {
  document.documentElement.dataset.theme = theme
}

async function bootstrap() {
  applyTheme(useThemeStore.getState().theme)

  const unsubscribe = useThemeStore.subscribe((state, previousState) => {
    if (state.theme !== previousState.theme) {
      applyTheme(state.theme)
    }
  })

  import.meta.hot?.dispose(unsubscribe)

  if (import.meta.env.DEV) {
    const { enableMocking } = await import('@/app/mocks/enable-mocking')
    await enableMocking()
  }

  createRoot(document.getElementById('root')!).render(
    <StrictMode>
      <App />
    </StrictMode>,
  )
}

void bootstrap()
