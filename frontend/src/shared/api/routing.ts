import { env } from '@/shared/config/env'

import type { ApiMode } from '@/shared/config/env'

type RealEndpoint = {
  method: 'GET' | 'POST' | 'PUT' | 'PATCH' | 'DELETE'
  path: RegExp
}

// Match full /api/v1 paths. Only enable endpoints independent of account, session and demo IDs.
export const hybridRealEndpoints: readonly RealEndpoint[] = []

export function isApiRequest(url: URL) {
  return (
    url.origin === window.location.origin &&
    (url.pathname === env.apiUrl || url.pathname.startsWith(`${env.apiUrl}/`))
  )
}

export function usesMockApi(
  url: URL,
  method: string,
  mode: ApiMode = env.apiMode,
  endpoints: readonly RealEndpoint[] = hybridRealEndpoints,
) {
  if (mode === 'real' || !isApiRequest(url)) {
    return false
  }

  return (
    mode === 'mock' ||
    !endpoints.some(
      (endpoint) => endpoint.method === method.toUpperCase() && endpoint.path.test(url.pathname),
    )
  )
}

export function requireDemoApi(method: string, path: string) {
  if (!usesMockApi(new URL(`${env.apiUrl}${path}`, window.location.origin), method)) {
    throw new Error('Этот вызов использует демонстрационный контракт')
  }
}
