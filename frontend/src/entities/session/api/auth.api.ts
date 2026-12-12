import { apiClient } from '@/shared/api'

import type { operations, paths } from '@/shared/api'

export type LoginCredentials = operations['login']['requestBody']['content']['application/json']

export const authApi = {
  async login(credentials: LoginCredentials, signal?: AbortSignal) {
    type Response = paths['/auth/login']['post']['responses'][200]['content']['application/json']
    return (await apiClient.post<Response>('/auth/login', credentials, { signal })).data
  },

  async me(signal?: AbortSignal) {
    type Response = paths['/me']['get']['responses'][200]['content']['application/json']
    return (await apiClient.get<Response>('/me', { signal })).data
  },

  async refresh() {
    type Response = paths['/auth/refresh']['post']['responses'][200]['content']['application/json']
    return (await apiClient.post<Response>('/auth/refresh')).data
  },

  async logout() {
    await apiClient.post<void>('/auth/logout')
  },
}
