import { createBrowserRouter } from 'react-router'

import { realSessionRecovery } from '@/entities/session'
import { registerSessionRecovery } from '@/shared/api'
import { env } from '@/shared/config/env'

import { realRoutes } from './real-routes'

const useDemoRoutes = import.meta.env.DEV && env.enableMocks

if (!useDemoRoutes) {
  const unregister = registerSessionRecovery(realSessionRecovery)
  import.meta.hot?.dispose(unregister)
}

const selectedRoutes =
  import.meta.env.DEV && env.enableMocks ? (await import('./routes')).routes : realRoutes

export const router = createBrowserRouter(selectedRoutes)
