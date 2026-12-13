import { apiClient } from '@/shared/api'

import type { operations, paths } from '@/shared/api'

export type LoginCredentials = operations['login']['requestBody']['content']['application/json']

export const authApi = {
  async login(credentials: LoginCredentials, signal?: AbortSignal) {
    const path = '/auth/login'
    type Response = paths[typeof path]['post']['responses'][200]['content']['application/json']
    return (await apiClient.post<Response>(path, credentials, { signal })).data
  },

  async me(signal?: AbortSignal) {
    const path = '/me'
    type Response = paths[typeof path]['get']['responses'][200]['content']['application/json']
    return (await apiClient.get<Response>(path, { signal })).data
  },

  async refresh() {
    const path = '/auth/refresh'
    type Response = paths[typeof path]['post']['responses'][200]['content']['application/json']
    return (await apiClient.post<Response>(path)).data
  },

  async logout() {
    const path = '/auth/logout'
    type Response = paths[typeof path]['post']['responses'][204]['content']
    await apiClient.post<Response>(path)
  },
}
