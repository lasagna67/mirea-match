import { getTodayKey } from '@/entities/event'
import type { EventCreate, EventDetail, EventPatch } from '@/entities/event'

export type EventDraft = Pick<EventCreate, 'title' | 'description' | 'date' | 'isTag' | 'tagIds'>

export function validateEventDraft(draft: Partial<EventDraft>) {
  const errors: Partial<Record<keyof EventDraft, string>> = {}
  if (draft.title !== undefined && !validLength(draft.title, 120)) {
    errors.title = 'Введите от 1 до 120 символов.'
  }
  if (draft.description !== undefined && !validLength(draft.description, 1500)) {
    errors.description = 'Введите от 1 до 1500 символов.'
  }
  if (draft.date !== undefined && !validDate(draft.date)) {
    errors.date = 'Выберите сегодняшнюю или будущую дату по Москве.'
  }
  return errors
}

function validLength(value: string, maxLength: number) {
  const length = [...value.trim()].length
  return length > 0 && length <= maxLength
}

function validDate(value: string) {
  const date = new Date(`${value}T00:00:00Z`)
  return (
    /^\d{4}-\d{2}-\d{2}$/.test(value) &&
    value >= getTodayKey() &&
    Number.isFinite(date.getTime()) &&
    date.toISOString().slice(0, 10) === value
  )
}

export function getEventPatch(draft: EventDraft, original: EventDetail): EventPatch {
  const patch: EventPatch = {}
  for (const field of ['title', 'description', 'date'] as const) {
    if (draft[field] !== original[field] && draft[field] !== original[field].trim()) {
      patch[field] = draft[field]
    }
  }
  if (draft.isTag !== (original.isTag ?? false)) patch.isTag = draft.isTag
  const previous = original.tags?.map(({ id }) => id) ?? []
  const next = draft.tagIds ?? []
  if (next.length !== previous.length || next.some((id, index) => id !== previous[index]))
    patch.tagIds = next
  return patch
}

export function getCreateAttempt(payload: EventCreate, previous?: { body: string; key: string }) {
  const body = JSON.stringify(payload)
  return previous?.body === body ? previous : { body, key: crypto.randomUUID() }
}
