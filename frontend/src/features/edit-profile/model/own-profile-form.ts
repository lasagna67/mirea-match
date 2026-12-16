import type { Tag } from '@/entities/catalog'

import { validateProfileContacts } from '@/entities/profile'
import type { OwnProfile, ProfilePatch, ProfileReplace } from '@/entities/profile'

export const profileBioLimit = 1000

export const universityFields = [
  { name: 'firstName', label: 'Имя' },
  { name: 'lastName', label: 'Фамилия' },
  { name: 'institute', label: 'Институт' },
  { name: 'academicGroup', label: 'Учебная группа' },
  { name: 'course', label: 'Курс' },
] as const

type FormValues = Pick<ProfileReplace, 'tagIds' | 'goalIds'> & {
  bio: string
  telegram: string
  portfolioUrl: string
}
export type ProfileFormErrors = Partial<Record<keyof FormValues, string>>

export function toForm(profile: OwnProfile | null): FormValues {
  return {
    bio: profile?.bio ?? '',
    telegram: profile?.telegram ?? '',
    portfolioUrl: profile?.portfolioUrl ?? '',
    tagIds: profile?.tagIds ?? [],
    goalIds: profile?.goalIds ?? [],
  }
}

export function toReplace(values: FormValues): ProfileReplace {
  return {
    bio: values.bio.trim(),
    telegram: values.telegram || null,
    portfolioUrl: values.portfolioUrl || null,
    tagIds: values.tagIds,
    goalIds: values.goalIds,
  }
}

export function toPatch(values: FormValues, profile: OwnProfile): ProfilePatch {
  const previous = toForm(profile)
  const patch: ProfilePatch = {}
  if (values.bio.trim() !== previous.bio.trim()) patch.bio = values.bio.trim()
  for (const name of ['telegram', 'portfolioUrl'] as const) {
    if (values[name] !== previous[name]) patch[name] = values[name] || null
  }
  for (const name of ['tagIds', 'goalIds'] as const) {
    if (
      values[name].length !== previous[name].length ||
      values[name].some((id, index) => id !== previous[name][index])
    ) {
      patch[name] = values[name]
    }
  }
  return patch
}

export function validateProfile(values: FormValues, tags: readonly Tag[] = []): ProfileFormErrors {
  const errors: ProfileFormErrors = {}
  if ([...values.bio.trim()].length > profileBioLimit) errors.bio = 'Максимум 1000 символов.'
  Object.assign(
    errors,
    validateProfileContacts({
      telegram: values.telegram || null,
      portfolioUrl: values.portfolioUrl || null,
    }),
  )
  for (const [name, max] of [
    ['tagIds', 20],
    ['goalIds', 3],
  ] as const) {
    const ids = values[name]
    if (ids.length > max) errors[name] = `Выберите не более ${max} значений.`
    else if (
      new Set(ids.map((id) => id.toLowerCase())).size !== ids.length ||
      ids.some((id) => !/^[0-9a-f]{8}(?:-[0-9a-f]{4}){3}-[0-9a-f]{12}$/i.test(id))
    ) {
      errors[name] = 'Выберите уникальные значения из справочника.'
    }
  }
  if (
    ['INTEREST', 'SKILL'].some(
      (type) =>
        tags.filter((tag) => values.tagIds.includes(tag.id) && tag.type === type).length > 10,
    )
  ) {
    errors.tagIds = 'Выберите не более 10 интересов и 10 навыков.'
  }
  return errors
}
