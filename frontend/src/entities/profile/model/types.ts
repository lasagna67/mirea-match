import type { Role } from '@/entities/session'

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

  firstName: string
  lastName: string
  institute: string
  course: number | null
  academicGroup: string | null
  email: string
}
