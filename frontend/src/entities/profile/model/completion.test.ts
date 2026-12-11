import { expect, it } from 'vitest'

import { mockProfiles } from '@/app/mocks/data/profiles'

import { getProfileCompletion } from './completion'

it.each([
  [0, 75],
  [1, 100],
  [3, 100],
  [4, 75],
])('checks the profile completion for %i photos', (count, percentage) => {
  expect(
    getProfileCompletion({
      ...mockProfiles.student,
      photos: Array<string>(count).fill('/photo.png'),
    }),
  ).toMatchObject({ percentage, isComplete: percentage === 100 })
})

it('ignores whitespace-only required fields', () => {
  expect(
    getProfileCompletion({ ...mockProfiles.student, bio: '  ', interests: [' '], skills: ['\n'] }),
  ).toMatchObject({ percentage: 25, isComplete: false })
})
