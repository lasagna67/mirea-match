import { expect, it } from 'vitest'

import type { components } from '@/shared/api'

import { getProfileCompletion } from './completion'

const tags: components['schemas']['Tag'][] = [
  { id: '93609ce8-ca65-405a-9516-4b584b0c02a1', title: 'IT', scope: 'GLOBAL', type: 'INTEREST' },
  { id: '93609ce8-ca65-405a-9516-4b584b0c02a2', title: 'Go', scope: 'GLOBAL', type: 'SKILL' },
]
const photos = [{ id: '93609ce8-ca65-405a-9516-4b584b0c02a3', url: '/Scream.jpg', position: 1 }]
const valid = { bio: 'Ищу команду', gender: 'FEMALE' as const, tags, photos }

it.each([
  [0, 80],
  [1, 100],
  [3, 100],
  [4, 80],
])('checks the profile completion for %i photos', (count, percentage) => {
  const result = getProfileCompletion({
    ...valid,
    photos: Array.from({ length: count }, (_, index) => ({ ...photos[0], position: index + 1 })),
  })
  expect(result.fields.filter(({ completed }) => completed).length * 20).toBe(percentage)
  expect(result.isComplete).toBe(percentage === 100)
})

it('requires gender and both categories of tags', () => {
  expect(getProfileCompletion({ ...valid, gender: null }).isComplete).toBe(false)
  expect(getProfileCompletion({ ...valid, tags: [tags[0]] }).isComplete).toBe(false)
  expect(getProfileCompletion({ ...valid, tags: [tags[1]] }).isComplete).toBe(false)
})

it('rejects whitespace and excludes event tags from global completion', () => {
  expect(getProfileCompletion({ ...valid, bio: '  ' }).isComplete).toBe(false)
  expect(
    getProfileCompletion({
      ...valid,
      tags: [
        { ...tags[0], scope: 'EVENT', eventId: '93609ce8-ca65-405a-9516-4b584b0c02a4' },
        tags[1],
      ],
    }).isComplete,
  ).toBe(false)
})
