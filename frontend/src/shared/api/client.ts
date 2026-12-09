import axios from 'axios'

import { env } from '@/shared/config/env'

import { getCsrfToken } from './csrf'
import { normalizeApiError } from './errors'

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

apiClient.interceptors.request.use((config) => {
  const method = config.method?.toLowerCase() ?? 'get'
  const isAuthEndpoint = authEndpoints.has(config.url ?? '')
  const csrfToken = getCsrfToken()

  if (!safeMethods.has(method) && !isAuthEndpoint && csrfToken) {
    config.headers.set('X-CSRF-Token', csrfToken)
  }

  return config
})

apiClient.interceptors.response.use(
  (response) => response,

  (error: unknown) => {
    if (axios.isCancel(error)) {
      return Promise.reject(error)
    }

    return Promise.reject(normalizeApiError(error))
  },
)
