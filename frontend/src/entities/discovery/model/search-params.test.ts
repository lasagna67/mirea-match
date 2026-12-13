import { expect, it } from 'vitest'

import { getActiveFiltersCount, getSearchPath, readSearchParams } from './search-params'

const a = 'cbd8e3dc-22a3-4f48-a0b5-000000000001'
const b = 'cbd8e3dc-22a3-4f48-a0b5-000000000002'

it.each([
  [
    `mode=invalid&gender=other&tagId=${b}&tagId=+${a}+&tagId=${a}&tagId=old-label`,
    `mode=FRIENDS&tagId=${a}&tagId=${b}`,
    2,
  ],
  ['mode=FRIENDS&gender=FEMALE&eventId=1', 'mode=FRIENDS&gender=FEMALE', 1],
  [`mode=TEAM&tagId=${a}&tagId=${a}&tagId=${b}`, `mode=TEAM&tagId=${a}&tagId=${b}`, 2],
  [`mode=EVENTS&eventId=${a}&tagId=${b}`, `mode=EVENTS&tagId=${b}&eventId=${a}`, 2],
  [
    `mode=TEAM&goalId=${a}&course=2&course=7&institute=IIT`,
    `mode=TEAM&goalId=${a}&institute=IIT&course=2`,
    3,
  ],
  ['mode=EVENTS', 'mode=EVENTS', 0],
])('normalizes search parameters %s', (input, normalized, count) => {
  const filters = readSearchParams(new URLSearchParams(input))
  expect(getSearchPath(filters)).toBe(`/search?${normalized}`)
  expect(getActiveFiltersCount(filters)).toBe(count)
})
