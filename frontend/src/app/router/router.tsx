import { createBrowserRouter } from 'react-router'

import { realSessionRecovery } from '@/entities/session'
import { registerSessionRecovery } from '@/shared/api'
import { env } from '@/shared/config/env'

import { realRoutes } from './real-routes'
import { routes } from './routes'

const useDemoRoutes = import.meta.env.DEV && env.enableMocks

if (!useDemoRoutes) {
  const unregister = registerSessionRecovery(realSessionRecovery)
  import.meta.hot?.dispose(unregister)
}

export const router = createBrowserRouter(useDemoRoutes ? routes : realRoutes)
