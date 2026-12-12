import axios, { CanceledError } from 'axios'

import { env } from '@/shared/config/env'

import { getCsrfToken } from './csrf'
import { normalizeApiError } from './errors'
import { isApiRequest, usesMockApi } from './routing'
import { sessionRecovery } from './session-recovery'

import type { RequestSession } from './session-recovery'

declare module 'axios' {
  interface AxiosRequestConfig {
    requestSession?: RequestSession
    sessionRetried?: boolean
  }
}

const authEndpoints = new Set(['/auth/login', '/auth/logout', '/auth/refresh'])

const safeMethods = new Set(['get', 'head', 'options'])

export const apiClient = axios.create({
  baseURL: env.apiUrl,
  timeout: 15_000,
  withCredentials: true,
  headers: {
    Accept: 'application/json',
  },
  paramsSerializer: {
    indexes: null,
  },
})

apiClient.interceptors.request.use(
  (config) => {
    const method = config.method?.toLowerCase() ?? 'get'
    const url = new URL(apiClient.getUri(config), window.location.origin)
    const path = url.pathname.slice(env.apiUrl.length)
    const isAuthEndpoint = authEndpoints.has(path)
    const mocked = usesMockApi(url, method)

    if (!mocked) {
      config.headers.delete('X-Demo-Role')
    }

    if (isApiRequest(url)) {
      if (!mocked && !isAuthEndpoint && path !== '/me' && sessionRecovery) {
        const session = sessionRecovery.current()
        if (!session || config.requestSession?.signal.aborted) {
          throw new CanceledError('Session changed or is unavailable')
        }
        config.requestSession = session
        config.signal = config.signal
          ? AbortSignal.any([config.signal as AbortSignal, session.signal])
          : session.signal
      }

      config.headers.delete('X-CSRF-Token')
      const csrfToken = getCsrfToken()
      if (!safeMethods.has(method) && !isAuthEndpoint && csrfToken) {
        config.headers.set('X-CSRF-Token', csrfToken)
      }
    }

    return config
  },
  (error: unknown) => {
    throw error
  },
  { synchronous: true },
)

apiClient.interceptors.response.use(undefined, async (error: unknown) => {
  if (axios.isCancel(error)) {
    throw error
  }

  const failure = normalizeApiError(error)
  const config = axios.isAxiosError(error) ? error.config : undefined
  if (
    failure.status !== 401 ||
    !config?.requestSession ||
    config.sessionRetried ||
    config.signal?.aborted
  ) {
    throw failure
  }

  const recovered = await sessionRecovery?.recover(config.requestSession)
  if (config.signal?.aborted) {
    throw new CanceledError()
  }
  // Mutations may have reached business logic. Only replay reads.
  if (!recovered || !safeMethods.has(config.method ?? 'get')) {
    throw failure
  }

  config.sessionRetried = true
  return apiClient.request(config)
})
