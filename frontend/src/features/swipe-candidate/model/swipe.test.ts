import { expect, it } from 'vitest'

import { getSwipeDecision } from './swipe'

it.each([
  [100, 0, 'LIKE'],
  [-100, 0, 'DISLIKE'],
  [99, 699, null],
  [45, 700, 'LIKE'],
  [-45, -700, 'DISLIKE'],
  [44, 900, null],
  [45, -700, null],
  [0, 1000, null],
])('interprets a swipe with offset %i and velocity %i', (offset, velocity, decision) => {
  expect(getSwipeDecision(offset, velocity)).toBe(decision)
})
