import type { Role } from '@/entities/session'

import type { components } from '@/shared/api/generated/schema'

export type ProfilePrivacy = components['schemas']['ProfilePrivacy']

export type ProfilePrivacyPatch = components['schemas']['ProfilePrivacyPatch']

export type ProfileState = 'INCOMPLETE' | 'COMPLETE'

export type ProfileDraft = {
  bio: string
  interests: string[]
  skills: string[]
  goals: string[]
  photos: string[]
  telegram: string
  github: string
}

export type Profile = ProfileDraft & {
  userId: string
  role: Role
  state: ProfileState

  firstName: string
  lastName: string
  institute: string
  course: number | null
  academicGroup: string | null
  email: string
  privacy?: ProfilePrivacy
}
