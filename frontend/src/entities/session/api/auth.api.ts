import { apiClient } from '@/shared/api'

import type { components, operations, paths } from '@/shared/api'

export type LoginCredentials = operations['login']['requestBody']['content']['application/json']

// Gateway currently sends a single-entry roles array instead of OpenAPI's role.
function normalizeSession(
  info: components['schemas']['SessionInfo'],
): components['schemas']['SessionInfo'] {
  const { roles, ...account } = info.account as typeof info.account & { roles?: unknown }
  const gatewayRole: unknown = Array.isArray(roles) && roles.length === 1 ? roles[0] : undefined
  const role = account.role ?? gatewayRole
  if (role !== 'STUDENT' && role !== 'TEACHER' && role !== 'ADMIN') {
    throw new Error('Некорректная роль в ответе сервера')
  }
  return { ...info, account: { ...account, role } }
}

export const authApi = {
  async login(credentials: LoginCredentials, signal?: AbortSignal) {
    const path = '/auth/login'
    type Response = paths[typeof path]['post']['responses'][200]['content']['application/json']
    return normalizeSession((await apiClient.post<Response>(path, credentials, { signal })).data)
  },

  async me(signal?: AbortSignal) {
    const path = '/me'
    type Response = paths[typeof path]['get']['responses'][200]['content']['application/json']
    return normalizeSession((await apiClient.get<Response>(path, { signal })).data)
  },

  async refresh() {
    const path = '/auth/refresh'
    type Response = paths[typeof path]['post']['responses'][200]['content']['application/json']
    return normalizeSession((await apiClient.post<Response>(path)).data)
  },

  async logout() {
    const path = '/auth/logout'
    type Response = paths[typeof path]['post']['responses'][204]['content']
    await apiClient.post<Response>(path)
  },
}
