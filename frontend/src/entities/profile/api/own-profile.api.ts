import type { Role } from '@/entities/session'

import { apiClient } from '@/shared/api'

import type { components, operations } from '@/shared/api'

export type DemoGender = 'MALE' | 'FEMALE'
export type OwnProfile = components['schemas']['OwnProfile'] & { gender?: DemoGender | null }
export type ProfileReplace = components['schemas']['ProfileReplace'] & { gender?: DemoGender }
export type ProfilePatch = components['schemas']['ProfilePatch'] & { gender?: DemoGender }
export type ProfilePrivacy = components['schemas']['ProfilePrivacy']
export type ProfilePrivacyPatch = components['schemas']['ProfilePrivacyPatch']

export function profileRequest(signal?: AbortSignal, demoRole?: Role) {
  return { signal, headers: demoRole ? { 'X-Demo-Role': demoRole } : undefined }
}

export const ownProfileApi = {
  async getOwn(signal?: AbortSignal, demoRole?: Role) {
    type Response = operations['getOwnProfile']['responses'][200]['content']['application/json']
    return (await apiClient.get<Response>('/me/profile', profileRequest(signal, demoRole))).data
  },
  async replaceOwn(input: ProfileReplace, signal?: AbortSignal, demoRole?: Role) {
    const { bio, tagIds, goalIds, interestedEventIds, gender, telegram, portfolioUrl } = input
    return (
      await apiClient.put<OwnProfile>(
        '/me/profile',
        {
          bio,
          tagIds,
          goalIds,
          interestedEventIds,
          gender: demoRole ? gender : undefined,
          telegram,
          portfolioUrl,
        },
        profileRequest(signal, demoRole),
      )
    ).data
  },
  async updateOwn(input: ProfilePatch, signal?: AbortSignal, demoRole?: Role) {
    const { bio, tagIds, goalIds, interestedEventIds, gender, telegram, portfolioUrl } = input
    return (
      await apiClient.patch<OwnProfile>(
        '/me/profile',
        {
          bio,
          tagIds,
          goalIds,
          interestedEventIds,
          gender: demoRole ? gender : undefined,
          telegram,
          portfolioUrl,
        },
        profileRequest(signal, demoRole),
      )
    ).data
  },
  async updatePrivacy(input: ProfilePrivacyPatch, signal?: AbortSignal, demoRole?: Role) {
    return (
      await apiClient.patch<ProfilePrivacy>(
        '/me/profile/privacy',
        input,
        profileRequest(signal, demoRole),
      )
    ).data
  },
}
