import { describe, expect, it } from 'vitest'

import type { OwnProfile } from '@/entities/profile'
import { contactErrors } from '@/entities/profile'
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
  photos: [],
  resumeUrl: null,
  telegram: '@anna_dev',
  portfolioUrl: 'https://github.com/anna',
  universityManagedFields: ['firstName', 'lastName', 'institute', 'academicGroup', 'course'],
  privacy: { discoveryEnabled: true, showAcademicGroup: false, profileAccess: 'MATCHES_ONLY' },
}

describe('profile form mapping', () => {
  it('hydrates optional values, skips unchanged fields and omits university fields from writes', () => {
    const values = toForm(profile)
    expect(values).toMatchObject({ bio: '', tagIds: [], goalIds: [] })
    expect(toPatch(values, profile)).toEqual({})
    expect(toPatch({ ...values, bio: '' }, { ...profile, bio: 'Биография' })).toEqual({ bio: '' })
    expect(
      toPatch(
        { ...values, goalIds: [], telegram: '', portfolioUrl: '' },
        { ...profile, goalIds: [profile.userId] },
      ),
    ).toEqual({
      goalIds: [],
      telegram: null,
      portfolioUrl: null,
    })
    expect(toReplace(values)).toEqual({
      bio: '',
      tagIds: [],
      goalIds: [],
      telegram: '@anna_dev',
      portfolioUrl: 'https://github.com/anna',
    })
    expect(toReplace(toForm(null))).toEqual({
      bio: '',
      tagIds: [],
      goalIds: [],
      telegram: null,
      portfolioUrl: null,
    })
    expect(toReplace(toForm(null))).not.toHaveProperty('gender')
  })

  it('validates Unicode lengths, portfolio URLs and catalog UUIDs', () => {
    expect(validateProfile({ ...toForm(profile), bio: '🧑'.repeat(1000) })).toEqual({})
    expect(
      validateProfile({
        ...toForm(profile),
        bio: '🧑'.repeat(1001),
        portfolioUrl: 'javascript:alert(1)',
        tagIds: [profile.userId, profile.userId.toUpperCase()],
        goalIds: ['demo'],
      }),
    ).toEqual({
      bio: 'Максимум 1000 символов.',
      portfolioUrl: contactErrors.portfolioUrl,
      tagIds: 'Выберите уникальные значения из справочника.',
      goalIds: 'Выберите уникальные значения из справочника.',
    })
  })
})

it('clears empty form contacts with null without trimming nonempty values', () => {
  const values = {
    ...toForm(profile),
    telegram: ' @anna_dev ',
    portfolioUrl: ' https://github.com/anna ',
  }
  expect(validateProfile(values)).toMatchObject(contactErrors)
  expect(toPatch(values, profile)).toEqual({
    telegram: values.telegram,
    portfolioUrl: values.portfolioUrl,
  })
  expect(toReplace(values)).toMatchObject({
    telegram: values.telegram,
    portfolioUrl: values.portfolioUrl,
  })
  expect(validateProfile({ ...values, telegram: '', portfolioUrl: '' })).toEqual({})
})
