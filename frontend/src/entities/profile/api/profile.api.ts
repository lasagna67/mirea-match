import type { Role } from '@/entities/session'

import { apiClient } from '@/shared/api'
import { env } from '@/shared/config/env'

import type { Profile, ProfileDraft } from '../model/types'

function getDemoHeaders(role: Role) {
  if (!env.enableMocks) {
    throw new Error('Profile API ещё не подключён')
  }

  return {
    'X-Demo-Role': role,
  }
}

export const profileApi = {
  async getOwn(role: Role, signal?: AbortSignal): Promise<Profile> {
    const { data } = await apiClient.get<Profile>('/me/profile', {
      headers: getDemoHeaders(role),
      signal,
    })

    return data
  },

  async updateOwn(role: Role, draft: ProfileDraft): Promise<Profile> {
    const { data } = await apiClient.patch<Profile>('/me/profile', draft, {
      headers: getDemoHeaders(role),
    })

    return data
  },
}
