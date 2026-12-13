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
  gender: ProfileReplace['gender'] | ''
  telegram: string
  portfolioUrl: string
}
export type ProfileFormErrors = Partial<Record<keyof FormValues, string>>

export function toForm(profile: OwnProfile | null): FormValues {
  return {
    bio: profile?.bio ?? '',
    gender: profile?.gender ?? '',
    telegram: profile?.telegram ?? '',
    portfolioUrl: profile?.portfolioUrl ?? '',
    tagIds: profile?.tagIds ?? [],
    goalIds: profile?.goalIds ?? [],
  }
}

export function toReplace(values: FormValues): ProfileReplace | undefined {
  if (!values.gender) return
  return {
    gender: values.gender,
    bio: values.bio.trim(),
    telegram: values.telegram.trim() || null,
    portfolioUrl: values.portfolioUrl.trim() || null,
    tagIds: values.tagIds,
    goalIds: values.goalIds,
  }
}

export function toPatch(values: FormValues, profile: OwnProfile): ProfilePatch {
  const previous = toForm(profile)
  const patch: ProfilePatch = {}
  if (values.bio.trim() !== previous.bio.trim()) patch.bio = values.bio.trim()
  if (values.gender && values.gender !== previous.gender) patch.gender = values.gender
  for (const name of ['telegram', 'portfolioUrl'] as const) {
    if (values[name].trim() !== previous[name].trim()) patch[name] = values[name].trim() || null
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

export function validateProfile(values: FormValues): ProfileFormErrors {
  const errors: ProfileFormErrors = {}
  if ([...values.bio.trim()].length > profileBioLimit) errors.bio = 'Максимум 1000 символов.'
  if ([...values.telegram.trim()].length > 128) errors.telegram = 'Максимум 128 символов.'
  const portfolio = values.portfolioUrl.trim()
  if (
    portfolio &&
    (!/^https?:\/\//.test(portfolio) || !URL.canParse(portfolio) || portfolio.length > 2048)
  ) {
    errors.portfolioUrl = 'Укажите ссылку HTTP или HTTPS.'
  }
  for (const [name, max] of [
    ['tagIds', 10],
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
  return errors
}
