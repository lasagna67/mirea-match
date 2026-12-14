import { expect, it } from 'vitest'

import { getCreateAttempt, getEventPatch, validateEventDraft } from './event-draft'

import type { EventDetail } from '@/entities/event'

const draft = { title: 'Встреча', description: 'Описание', date: '2099-03-01', isTag: false }
const event: EventDetail = {
  ...draft,
  eventId: '44dcef0d-4987-4a14-9cbe-74fcf3dc34be',
  organizer: { userId: '395e036f-1dae-4210-851c-adf67e9bbaa8', displayName: 'Организатор' },
  memberCount: 0,
  updatedAt: '2027-01-01T00:00:00Z',
  joined: false,
}

it('maps a draft to only changed fields even when optional response fields are absent', () => {
  expect(getEventPatch(draft, event)).toEqual({})
  expect(getEventPatch({ ...draft, title: 'Обновлено' }, event)).toEqual({ title: 'Обновлено' })
})

it('validates Moscow dates and Unicode character limits', () => {
  expect(validateEventDraft({ ...draft, title: '🎉'.repeat(120) })).toEqual({})
  expect(
    validateEventDraft({ title: '🎉'.repeat(121), description: ' ', date: '2099-02-29' }),
  ).toMatchObject({
    title: expect.any(String),
    description: expect.any(String),
    date: expect.any(String),
  })
  expect(validateEventDraft({ ...draft, date: '2000-01-01' })).toHaveProperty('date')
})

it('keeps the creation key for an identical retry and rotates it for a changed payload', () => {
  const first = getCreateAttempt(draft)
  expect(getCreateAttempt({ ...draft }, first)).toBe(first)
  expect(getCreateAttempt({ ...draft, title: 'Другой заголовок' }, first).key).not.toBe(first.key)
  expect(getCreateAttempt(draft).key).not.toBe(first.key)
})

it('does not send an unsupported false isTag when the Real response omits it', () => {
  const realEvent = structuredClone(event)
  Reflect.deleteProperty(realEvent, 'isTag')
  expect(realEvent).not.toHaveProperty('isTag')
  expect(getEventPatch(draft, realEvent)).toEqual({})
  expect(getEventPatch({ ...draft, title: 'Изменено' }, realEvent)).toEqual({ title: 'Изменено' })
})
