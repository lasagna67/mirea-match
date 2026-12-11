import { expect, it } from 'vitest'

import { getActiveFiltersCount, getSearchPath, readSearchParams } from './search-params'

it.each([
  [
    'mode=invalid&gender=other&interest=B&interest=+A+&interest=A&interest=+&skill=Go',
    'mode=FRIENDS&interest=A&interest=B',
    2,
  ],
  ['mode=FRIENDS&gender=FEMALE&eventId=1', 'mode=FRIENDS&gender=FEMALE', 1],
  ['mode=TEAM&skill=Go&skill=Go&skill=React&interest=IT', 'mode=TEAM&skill=Go&skill=React', 2],
  ['mode=EVENTS&eventId=123&skill=Go', 'mode=EVENTS&eventId=123', 1],
  ['mode=EVENTS', 'mode=EVENTS', 0],
])('normalizes search parameters %s', (input, normalized, count) => {
  const filters = readSearchParams(new URLSearchParams(input))
  expect(getSearchPath(filters)).toBe(`/search?${normalized}`)
  expect(getActiveFiltersCount(filters)).toBe(count)
})
