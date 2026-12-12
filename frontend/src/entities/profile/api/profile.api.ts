import type { Role } from '@/entities/session'

import { apiClient, requireDemoApi } from '@/shared/api'

import type { operations } from '@/shared/api'

import type { Profile, ProfileDraft } from '../model/types'

// Demo profile editing uses labels, photos and social links from the demo fixture.
export const profileApi = {
  async getOwn(role: Role, signal?: AbortSignal): Promise<Profile> {
    requireDemoApi('GET', '/me/profile')

    const { data } = await apiClient.get<Profile>('/me/profile', {
      headers: { 'X-Demo-Role': role },
      signal,
    })

    return data
  },

  async updateOwn(role: Role, draft: ProfileDraft): Promise<Profile> {
    requireDemoApi('PATCH', '/me/profile')

    const { data } = await apiClient.patch<Profile>('/me/profile', draft, {
      headers: { 'X-Demo-Role': role },
    })

    return data
  },

  async updatePrivacy(
    role: string,
    input: operations['updateProfilePrivacy']['requestBody']['content']['application/json'],
  ) {
    const { data } = await apiClient.patch<
      operations['updateProfilePrivacy']['responses'][200]['content']['application/json']
    >('/me/profile/privacy', input, {
      headers: { 'X-Demo-Role': role },
    })

    return data
  },
}
