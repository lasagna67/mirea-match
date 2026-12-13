import { getCatalogTitles } from '@/entities/catalog'
import type { Role } from '@/entities/session'

import { requireDemoApi } from '@/shared/api'

import type { Profile } from '../model/types'
import { ownProfileApi } from './own-profile.api'
import type { ProfilePatch, ProfilePrivacyPatch } from './own-profile.api'

// Keep view data for demo consumers whose API migrations are still pending.
export const profileApi = {
  async getOwn(role: Role, signal?: AbortSignal): Promise<Profile> {
    requireDemoApi('GET', '/me/profile')
    const profile = await ownProfileApi.getOwn(signal, role)
    const [tags, goals] = await Promise.all([
      getCatalogTitles('tags', profile.tagIds ?? [], signal, role),
      getCatalogTitles('goals', profile.goalIds ?? [], signal, role),
    ])
    return {
      role,
      userId: profile.userId,
      email: `${role}@example.com`,
      state: profile.state,
      privacy: profile.privacy,
      firstName: profile.firstName ?? '',
      lastName: profile.lastName ?? '',
      institute: profile.institute ?? '',
      course: profile.course ?? null,
      academicGroup: profile.academicGroup ?? null,
      photos: profile.photos.map(({ url }) => url),
      bio: profile.bio ?? '',
      telegram: profile.telegram ?? '',
      github: profile.portfolioUrl ?? '',
      interests: tags.flatMap((tag) =>
        'type' in tag && tag.type === 'INTEREST' ? [tag.title] : [],
      ),
      skills: tags.flatMap((tag) => ('type' in tag && tag.type === 'SKILL' ? [tag.title] : [])),
      goals: goals.map(({ title }) => title),
    }
  },

  updateOwn(role: Role, patch: ProfilePatch) {
    requireDemoApi('PATCH', '/me/profile')
    return ownProfileApi.updateOwn(patch, undefined, role)
  },

  updatePrivacy(role: Role, input: ProfilePrivacyPatch) {
    return ownProfileApi.updatePrivacy(input, undefined, role)
  },
}
