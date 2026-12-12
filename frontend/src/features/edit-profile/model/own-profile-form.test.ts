import { describe, expect, it } from 'vitest'

import type { OwnProfile } from '@/entities/profile'
import { toForm, toPatch, toReplace, validateProfile } from './own-profile-form'

const profile: OwnProfile = {
  userId: 'cbd8e3dc-22a3-4f48-a0b5-d35b8b8dfc92',
  firstName: 'Анна',
  lastName: 'Петрова',
  institute: 'ИИТ',
  academicGroup: 'ИКБО-10-25',
  course: 2,
  state: 'COMPLETE',
  avatarUrl: null,
  privacy: { discoveryEnabled: true, showAcademicGroup: false },
}

describe('profile form mapping', () => {
  it('hydrates optional values and skips unchanged fields', () => {
    const values = toForm(profile)
    expect(values).toMatchObject({ bio: '', tagIds: [], goalIds: [], course: '2' })
    expect(toPatch(values, profile)).toEqual({})
    expect(toPatch({ ...values, bio: '' }, { ...profile, bio: 'Биография' })).toEqual({ bio: '' })
    expect(toPatch({ ...values, goalIds: [] }, { ...profile, goalIds: [profile.userId] })).toEqual({
      goalIds: [],
    })
    expect(toReplace({ ...values, firstName: ' Анна ' })).toEqual({
      firstName: 'Анна',
      lastName: 'Петрова',
      institute: 'ИИТ',
      academicGroup: 'ИКБО-10-25',
      course: 2,
      bio: '',
      tagIds: [],
      goalIds: [],
    })
  })

  it('validates required fields, Unicode lengths, course and catalog IDs', () => {
    expect(validateProfile(toForm(null))).toHaveProperty('firstName')
    expect(validateProfile({ ...toForm(profile), firstName: '🧑'.repeat(80) })).toEqual({})
    expect(
      validateProfile({
        ...toForm(profile),
        bio: '🧑'.repeat(1001),
        course: '7',
        tagIds: [profile.userId, profile.userId.toUpperCase()],
        goalIds: ['demo'],
      }),
    ).toEqual({
      bio: 'Максимум 1000 символов.',
      course: 'Укажите курс от 1 до 6.',
      tagIds: 'Выберите уникальные значения из справочника.',
      goalIds: 'Выберите уникальные значения из справочника.',
    })
  })
})
