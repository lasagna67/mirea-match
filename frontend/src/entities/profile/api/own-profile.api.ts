import { apiClient } from '@/shared/api'

import type { components, operations } from '@/shared/api'

export type OwnProfile = components['schemas']['OwnProfile']
export type ProfileReplace = components['schemas']['ProfileReplace']
export type ProfilePatch = components['schemas']['ProfilePatch']
export type ProfilePrivacy = components['schemas']['ProfilePrivacy']
export type ProfilePrivacyPatch = components['schemas']['ProfilePrivacyPatch']

export const ownProfileApi = {
  async getOwn(signal?: AbortSignal) {
    type Response = operations['getOwnProfile']['responses'][200]['content']['application/json']
    return (await apiClient.get<Response>('/me/profile', { signal })).data
  },
  async replaceOwn(input: ProfileReplace, signal?: AbortSignal) {
    return (await apiClient.put<OwnProfile>('/me/profile', input, { signal })).data
  },
  async updateOwn(input: ProfilePatch, signal?: AbortSignal) {
    return (await apiClient.patch<OwnProfile>('/me/profile', input, { signal })).data
  },
  async updatePrivacy(input: ProfilePrivacyPatch, signal?: AbortSignal) {
    return (await apiClient.patch<ProfilePrivacy>('/me/profile/privacy', input, { signal })).data
  },
}
