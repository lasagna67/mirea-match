import type { ProfileDraft } from './types'

export function getProfileCompletion(profile: ProfileDraft) {
  const fields = [
    {
      id: 'photos',
      label: 'Фотография',
      completed: profile.photos.length >= 1 && profile.photos.length <= 3,
    },
    {
      id: 'bio',
      label: 'О себе',
      completed: profile.bio.trim().length > 0,
    },
    {
      id: 'interests',
      label: 'Интересы',
      completed: profile.interests.some((interest) => interest.trim().length > 0),
    },
    {
      id: 'skills',
      label: 'Hard skills',
      completed: profile.skills.some((skill) => skill.trim().length > 0),
    },
  ]

  const completed = fields.filter((field) => field.completed).length

  const total = fields.length

  return {
    fields,
    completed,
    total,
    percentage: Math.round((completed / total) * 100),
    isComplete: completed === total,
  }
}
