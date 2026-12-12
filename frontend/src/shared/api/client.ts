import axios from 'axios'

import { env } from '@/shared/config/env'

import { getCsrfToken } from './csrf'
import { normalizeApiError } from './errors'
import { isApiRequest, usesMockApi } from './routing'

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
  const url = new URL(apiClient.getUri(config), window.location.origin)
  const isAuthEndpoint = authEndpoints.has(url.pathname.slice(env.apiUrl.length))

  if (!usesMockApi(url, method)) {
    config.headers.delete('X-Demo-Role')
  }

  const csrfToken = getCsrfToken()

  if (isApiRequest(url) && !safeMethods.has(method) && !isAuthEndpoint && csrfToken) {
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
