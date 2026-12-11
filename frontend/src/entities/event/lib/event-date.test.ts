import { expect, it, vi } from 'vitest'

import { getMonthDays, getTodayKey, shiftMonth } from './event-date'

it('uses the Moscow date when UTC is still on the previous day', () => {
  vi.setSystemTime(new Date('2027-01-31T21:00:00Z'))
  expect(getTodayKey()).toBe('2027-02-01')
})

it('generates a leap month with a Monday-based offset', () => {
  const { offset, days } = getMonthDays('2028-02')
  expect(offset).toBe(1)
  expect(days).toHaveLength(29)
  expect(days.at(-1)).toEqual({ day: 29, date: '2028-02-29' })
})

it('shifts across a year boundary', () => {
  expect(shiftMonth('2027-01', -1)).toBe('2026-12')
})
