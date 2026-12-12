import type { OwnProfile, ProfilePatch, ProfileReplace } from '@/entities/profile'

export const profileBioLimit = 1000

export const textFields = [
  { name: 'firstName', label: 'Имя', max: 80, required: true },
  { name: 'lastName', label: 'Фамилия', max: 80, required: true },
  { name: 'institute', label: 'Институт', max: 120, required: true },
  { name: 'academicGroup', label: 'Учебная группа', max: 32, required: true },
  { name: 'bio', label: 'О себе', max: profileBioLimit, required: false },
] as const

const courseField = { name: 'course', label: 'Курс' } as const
const requiredFields = [...textFields.filter(({ required }) => required), courseField]

export function getRequiredProfileFields(errors: ProfileFormErrors) {
  return requiredFields.map(({ name, label }) => ({ id: name, label, completed: !errors[name] }))
}

type TextField = (typeof textFields)[number]['name']
type FormValues = Record<TextField | 'course', string> & Pick<ProfileReplace, 'tagIds' | 'goalIds'>
export type ProfileFormErrors = Partial<Record<keyof FormValues, string>>

export function toForm(profile: OwnProfile | null): FormValues {
  return {
    firstName: profile?.firstName ?? '',
    lastName: profile?.lastName ?? '',
    institute: profile?.institute ?? '',
    academicGroup: profile?.academicGroup ?? '',
    bio: profile?.bio ?? '',
    course: profile?.course?.toString() ?? '',
    tagIds: profile?.tagIds ?? [],
    goalIds: profile?.goalIds ?? [],
  }
}

export function toReplace(values: FormValues): ProfileReplace {
  return {
    firstName: values.firstName.trim(),
    lastName: values.lastName.trim(),
    institute: values.institute.trim(),
    academicGroup: values.academicGroup.trim(),
    bio: values.bio,
    course: Number(values.course),
    tagIds: values.tagIds,
    goalIds: values.goalIds,
  }
}

export function toPatch(values: FormValues, profile: OwnProfile | null): ProfilePatch {
  const next = toReplace(values)
  const previous = toForm(profile)
  const patch: ProfilePatch = {}
  for (const { name } of textFields) {
    if (values[name] !== previous[name] && next[name] !== previous[name]) patch[name] = next[name]
  }
  if (next.course !== profile?.course) patch.course = next.course
  for (const name of ['tagIds', 'goalIds'] as const) {
    if (
      next[name].length !== previous[name].length ||
      next[name].some((id, index) => id !== previous[name][index])
    ) {
      patch[name] = next[name]
    }
  }
  return patch
}

export function validateProfile(values: FormValues): ProfileFormErrors {
  const errors: ProfileFormErrors = {}
  const input = toReplace(values)
  for (const { name, max, required } of textFields) {
    const length = [...(input[name] ?? '')].length
    if (required && !length) errors[name] = 'Заполните поле.'
    else if (length > max) errors[name] = `Максимум ${max} символов.`
  }
  if (!Number.isInteger(input.course) || input.course < 1 || input.course > 6) {
    errors.course = 'Укажите курс от 1 до 6.'
  }
  for (const [name, max] of [
    ['tagIds', 10],
    ['goalIds', 3],
  ] as const) {
    const ids = input[name]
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
