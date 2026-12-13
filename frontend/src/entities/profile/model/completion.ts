import type { components } from '@/shared/api'
import type { DemoGender } from '../api/own-profile.api'

type Tag = components['schemas']['Tag']
type OwnProfile = components['schemas']['OwnProfile']

export function getProfileCompletion({
  photos,
  bio,
  gender,
  tags,
}: {
  photos: OwnProfile['photos']
  bio?: string
  gender?: DemoGender | '' | null
  tags: readonly Tag[]
}) {
  const hasGlobal = (type: Tag['type']) =>
    tags.some((tag) => tag.type === type && tag.scope === 'GLOBAL')
  const fields = [
    { id: 'photos', label: 'Фотография', completed: photos.length >= 1 && photos.length <= 3 },
    { id: 'bio', label: 'О себе', completed: Boolean(bio?.trim()) },
    ...(gender === undefined ? [] : [{ id: 'gender', label: 'Пол', completed: Boolean(gender) }]),
    { id: 'interests', label: 'Интересы', completed: hasGlobal('INTEREST') },
    { id: 'skills', label: 'Hard skills', completed: hasGlobal('SKILL') },
  ]
  return { fields, isComplete: fields.every((field) => field.completed) }
}
