import { http, HttpResponse } from 'msw'

import { getTodayKey } from '@/entities/event'
import type { EventCreate, EventDetail } from '@/entities/event'

import { mockCatalog } from '../data/catalog'
import { mockCandidates } from '../data/candidates'
import { createMockChat } from '../data/chats'
import {
  eventMembers,
  mockAutomaticEventTags,
  mockEventCreates,
  mockEventMembers,
  mockEvents,
  mockRejectedMembers,
} from '../data/events'
import { notifyMockUser } from '../data/notifications'
import { mockPage } from '../data/page'
import { mockProfiles } from '../data/profiles'
import { mockDemoRole, mockProfileError, uuidPattern } from './catalog'

const endpoint = '/api/v1/events'
const notFound = () => mockProfileError(404, 'NOT_FOUND', 'Мероприятие не найдено')
const forbidden = () =>
  mockProfileError(403, 'FORBIDDEN', 'Недостаточно прав для выполнения действия')
const invalid = () => mockProfileError(422, 'VALIDATION_ERROR', 'Проверьте данные мероприятия')
const datePattern = /^\d{4}-\d{2}-\d{2}$/

export function findActiveEvent(eventId: string) {
  return mockEvents.items.find((event) => event.eventId === eventId && event.date >= getTodayKey())
}

function view(event: EventDetail, viewerId: string) {
  const members = eventMembers(event.eventId)
  return { ...event, joined: members.has(viewerId), memberCount: members.size }
}

function eventInput(raw: unknown, current?: EventDetail): EventCreate | undefined {
  if (
    !raw ||
    typeof raw !== 'object' ||
    Array.isArray(raw) ||
    !Object.keys(raw).length ||
    Object.keys(raw).some(
      (key) => !['title', 'description', 'date', 'isTag', 'tagIds'].includes(key),
    )
  )
    return
  const defaults = current
    ? { ...current, tagIds: current.tags?.map(({ id }) => id) ?? [] }
    : { isTag: false, tagIds: [] }
  const data = { ...defaults, ...raw }
  if (
    !('title' in data) ||
    typeof data.title !== 'string' ||
    !('description' in data) ||
    typeof data.description !== 'string' ||
    !('date' in data) ||
    typeof data.date !== 'string' ||
    typeof data.isTag !== 'boolean'
  )
    return
  const title = data.title.trim()
  const description = data.description.trim()
  const date = data.date
  const parsed = new Date(`${date}T00:00:00Z`)
  const tags: unknown = data.tagIds
  if (
    !title ||
    [...title].length > 120 ||
    !description ||
    [...description].length > 1500 ||
    !datePattern.test(date) ||
    date < getTodayKey() ||
    !Number.isFinite(parsed.getTime()) ||
    parsed.toISOString().slice(0, 10) !== date ||
    !Array.isArray(tags) ||
    tags.length > 10 ||
    new Set(tags).size !== tags.length ||
    !tags.every(
      (id: unknown): id is string =>
        typeof id === 'string' &&
        uuidPattern.test(id) &&
        mockCatalog.tags.some(
          (tag) => tag.id === id && (tag.scope === 'GLOBAL' || tag.eventId === current?.eventId),
        ),
    )
  )
    return
  return { title, description, date, isTag: data.isTag, tagIds: tags }
}

function syncEventTag(event: EventDetail) {
  const previous = mockCatalog.tags.find(
    (tag) => tag.id === mockAutomaticEventTags.get(event.eventId),
  )
  // Mock-only proposal until the automatic event-tag type is settled.
  if (previous && event.isTag) previous.title = event.title
  else if (previous) {
    mockCatalog.tags.splice(mockCatalog.tags.indexOf(previous), 1)
    mockAutomaticEventTags.delete(event.eventId)
  } else if (event.isTag) {
    const id = crypto.randomUUID()
    mockAutomaticEventTags.set(event.eventId, id)
    mockCatalog.tags.push({
      id,
      title: event.title,
      type: 'INTEREST',
      scope: 'EVENT',
      eventId: event.eventId,
      origin: 'SYSTEM',
    })
  }
}

async function changeMembership(request: Request, id: string, joined: boolean) {
  if (mockDemoRole(request) !== 'student') return forbidden()
  const event = findActiveEvent(id)
  if (!event) return notFound()
  const members = eventMembers(id)
  const student = mockProfiles.student.userId
  if (joined && mockRejectedMembers.get(id)?.has(student)) {
    return mockProfileError(409, 'CONFLICT', 'Организатор отклонил вашу заявку')
  }
  if (joined && !members.has(student)) {
    members.set(student, new Date().toISOString())
  } else if (!joined) {
    members.delete(student)
  }
  return new HttpResponse(null, { status: 204 })
}

async function saveEvent(request: Request, id?: string) {
  const role = mockDemoRole(request)
  if (role !== 'admin' && role !== 'teacher') return forbidden()
  const organizer = mockProfiles[role]
  const current = id ? findActiveEvent(id) : undefined
  if (id && !current) return notFound()
  if (current && current.organizer.userId !== organizer.userId) return forbidden()
  const raw: unknown = await request.json().catch(() => null)
  const key = !id && request.headers.get('Idempotency-Key')
  const scopedKey = key ? `${organizer.userId}:${key}` : undefined
  const body = JSON.stringify(raw)
  const previous = scopedKey ? mockEventCreates.get(scopedKey) : undefined
  if (previous)
    return previous.body === body
      ? HttpResponse.json(previous.event, { status: 201 })
      : mockProfileError(409, 'CONFLICT', 'Ключ уже использован для другого запроса')
  const input = eventInput(raw, current)
  if (!input) return invalid()
  const { tagIds, ...fields } = input
  const event: EventDetail = {
    ...current,
    ...fields,
    eventId: current?.eventId ?? crypto.randomUUID(),
    updatedAt: new Date().toISOString(),
    organizer: current?.organizer ?? {
      userId: organizer.userId,
      displayName: `${organizer.firstName} ${organizer.lastName}`,
      avatarUrl: organizer.photos[0] ?? null,
    },
    joined: false,
    memberCount: current?.memberCount ?? 0,
    tags: (tagIds ?? []).flatMap((tagId) =>
      mockCatalog.tags.filter(({ id: termId }) => termId === tagId),
    ),
  }
  if (current) mockEvents.items[mockEvents.items.indexOf(current)] = event
  else mockEvents.items.push(event)
  if (!current) {
    for (const recipient of Object.values(mockProfiles)) {
      if (recipient.userId !== organizer.userId)
        notifyMockUser(recipient.userId, `event:${event.eventId}`, {
          categoryCode: 'new_event',
          title: 'Новое мероприятие',
          content: event.title,
          payload: { eventId: event.eventId, userId: organizer.userId },
        })
    }
  }
  syncEventTag(event)
  if (scopedKey) mockEventCreates.set(scopedKey, { body, event: structuredClone(event) })
  return HttpResponse.json(event, { status: current ? 200 : 201 })
}

export const eventHandlers = [
  http.get(endpoint, ({ request }) => {
    const url = new URL(request.url)
    const role = mockDemoRole(request) ?? 'student'
    const viewer = mockProfiles[role].userId
    const from = url.searchParams.get('dateFrom')
    const to = url.searchParams.get('dateTo')
    const relation = url.searchParams.get('relation')
    const tags = url.searchParams.getAll('tagId')
    if (
      (from && !datePattern.test(from)) ||
      (to && !datePattern.test(to)) ||
      (from && to && from >= to) ||
      (relation !== null && relation !== 'joined' && relation !== 'created')
    ) {
      return mockProfileError(400, 'BAD_REQUEST', 'Некорректный диапазон или фильтр')
    }
    const items = mockEvents.items
      .filter(
        (event) =>
          event.date >= getTodayKey() &&
          (!from || event.date >= from) &&
          (!to || event.date < to) &&
          (relation !== 'joined' || eventMembers(event.eventId).has(viewer)) &&
          (relation !== 'created' || event.organizer.userId === viewer) &&
          (!tags.length || event.tags?.some(({ id }) => tags.includes(id))),
      )
      .sort((a, b) => a.date.localeCompare(b.date) || a.eventId.localeCompare(b.eventId))
      .map((event) => {
        const { description, ...card } = view(event, viewer)
        return { ...card, summary: description.slice(0, 250) }
      })
    return mockPage(items, url, viewer, ({ eventId }) => eventId)
  }),
  http.get(`${endpoint}/:eventId`, ({ request, params }) => {
    const event = findActiveEvent(String(params.eventId))
    if (!event) return notFound()
    const viewer = mockProfiles[mockDemoRole(request) ?? 'student'].userId
    return HttpResponse.json({
      ...view(event, viewer),
      rejected: mockRejectedMembers.get(event.eventId)?.has(viewer),
    })
  }),
  http.get(`${endpoint}/:eventId/members`, ({ request, params }) => {
    const event = findActiveEvent(String(params.eventId))
    if (!event) return notFound()
    const own = mockProfiles.student
    const people = [
      own,
      ...mockCandidates
        .filter((candidate) => candidate.discoveryEnabled !== false)
        .map(({ profile }) => profile),
    ]
    const items = people
      .flatMap((person) => {
        const joinedAt = eventMembers(event.eventId).get(person.userId)
        return joinedAt
          ? [
              {
                joinedAt,
                user: {
                  userId: person.userId,
                  displayName: `${person.firstName} ${person.lastName}`,
                  avatarUrl: person.photos[0] ?? null,
                },
              },
            ]
          : []
      })
      .sort(
        (a, b) =>
          a.joinedAt.localeCompare(b.joinedAt) || a.user.userId.localeCompare(b.user.userId),
      )
    return mockPage(items, new URL(request.url), event.eventId, ({ user }) => user.userId)
  }),
  http.put(`${endpoint}/:eventId/members/me`, ({ request, params }) =>
    changeMembership(request, String(params.eventId), true),
  ),
  http.delete(`${endpoint}/:eventId/members/me`, ({ request, params }) =>
    changeMembership(request, String(params.eventId), false),
  ),
  http.delete(`${endpoint}/:eventId/members/:studentId`, ({ request, params }) => {
    if (mockDemoRole(request) !== 'teacher') return forbidden()
    const event = findActiveEvent(String(params.eventId))
    if (!event) return notFound()
    if (event.organizer.userId !== mockProfiles.teacher.userId) return forbidden()
    const studentId = String(params.studentId)
    if (eventMembers(event.eventId).delete(studentId)) {
      const rejected = mockRejectedMembers.get(event.eventId) ?? new Set<string>()
      rejected.add(studentId)
      mockRejectedMembers.set(event.eventId, rejected)
    }
    return new HttpResponse(null, { status: 204 })
  }),
  http.post(endpoint, ({ request }) => saveEvent(request)),
  http.patch(`${endpoint}/:eventId`, ({ request, params }) =>
    saveEvent(request, String(params.eventId)),
  ),
  http.delete(`${endpoint}/:eventId`, ({ request, params }) => {
    const role = mockDemoRole(request)
    if (role !== 'admin' && role !== 'teacher') return forbidden()
    const event = findActiveEvent(String(params.eventId))
    if (!event) return notFound()
    if (event.organizer.userId !== mockProfiles[role].userId) return forbidden()
    mockEvents.items.splice(mockEvents.items.indexOf(event), 1)
    mockEventMembers.delete(event.eventId)
    mockRejectedMembers.delete(event.eventId)
    syncEventTag({ ...event, isTag: false })
    return new HttpResponse(null, { status: 204 })
  }),
  http.post(`${endpoint}/:eventId/members/:studentId/chat`, ({ request, params }) => {
    const role = mockDemoRole(request)
    if (role !== 'admin' && role !== 'teacher') return forbidden()
    const event = findActiveEvent(String(params.eventId))
    if (!event) return notFound()
    if (event.organizer.userId !== mockProfiles[role].userId) return forbidden()
    const person = [mockProfiles.student, ...mockCandidates.map(({ profile }) => profile)].find(
      ({ userId }) => userId === params.studentId,
    )
    if (!person || !eventMembers(event.eventId).has(person.userId)) return notFound()
    const { chat, created } = createMockChat(
      role,
      {
        userId: person.userId,
        displayName: `${person.firstName} ${person.lastName}`,
        avatarUrl: person.photos[0] ?? null,
      },
      { eventId: event.eventId },
    )
    return HttpResponse.json(chat, { status: created ? 201 : 200 })
  }),
]
