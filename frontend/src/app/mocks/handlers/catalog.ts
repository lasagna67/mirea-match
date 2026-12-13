import { http, HttpResponse } from 'msw'

import type { components } from '@/shared/api'

import { mockCatalog } from '../data/catalog'
import { mockEvents } from '../data/events'

export const uuidPattern = /^[\da-f]{8}(?:-[\da-f]{4}){3}-[\da-f]{12}$/i

export function mockProfileError(status: number, code: string, message: string) {
  return HttpResponse.json({ error: { code, message, requestId: crypto.randomUUID() } }, { status })
}

const invalid = () => mockProfileError(400, 'BAD_REQUEST', 'Некорректный фильтр или курсор')
const invalidTerm = () =>
  mockProfileError(422, 'VALIDATION_FAILED', 'Некорректное значение справочника')
const eventExists = (id: string) => mockEvents.items.some((event) => event.eventId === id)
const termTitle = (title: string) => title.trim().replace(/\s+/g, ' ')
const normalize = (title: string) => termTitle(title).toLowerCase()

type Schema = components['schemas']
type Kind = 'tags' | 'goals'
type Catalog = typeof mockCatalog
type GetRole = typeof mockDemoRole

export function mockDemoRole(request: Request) {
  const role = request.headers.get('X-Demo-Role')
  return role === 'student' || role === 'teacher' || role === 'admin' ? role : null
}

async function createTerm(kind: Kind, request: Request, catalog: Catalog, getRole: GetRole) {
  const role = getRole(request)
  if (!role) return mockProfileError(401, 'UNAUTHENTICATED', 'Необходимо войти в аккаунт')
  if (role !== 'admin') return mockProfileError(403, 'FORBIDDEN', 'Требуется роль администратора')
  const body: unknown = await request.json().catch(() => null)
  if (
    !body ||
    typeof body !== 'object' ||
    !('title' in body) ||
    typeof body.title !== 'string' ||
    !('scope' in body) ||
    (body.scope !== 'GLOBAL' && body.scope !== 'EVENT')
  )
    return invalidTerm()
  const title = termTitle(body.title)
  const eventId = 'eventId' in body ? body.eventId : undefined
  const type = 'type' in body ? body.type : undefined
  if (
    !title ||
    [...title].length > 80 ||
    Object.keys(body).some(
      (key) => !['title', 'scope', 'eventId', ...(kind === 'tags' ? ['type'] : [])].includes(key),
    )
  )
    return invalidTerm()
  if (
    body.scope === 'EVENT'
      ? typeof eventId !== 'string' || !uuidPattern.test(eventId)
      : 'eventId' in body
  )
    return invalidTerm()
  if (typeof eventId === 'string' && !eventExists(eventId))
    return mockProfileError(404, 'NOT_FOUND', 'Мероприятие не найдено')

  const term: Schema['CatalogTerm'] = {
    title,
    scope: body.scope,
    id: crypto.randomUUID(),
    origin: 'SYSTEM',
    ...(typeof eventId === 'string' ? { eventId } : {}),
  }
  const same = (item: Schema['CatalogTerm']) =>
    item.scope === term.scope &&
    item.eventId === term.eventId &&
    normalize(item.title) === normalize(title)
  if (kind === 'tags') {
    if (type !== 'INTEREST' && type !== 'SKILL') return invalidTerm()
    const previous = catalog.tags.find((item) => item.type === type && same(item))
    if (previous) return HttpResponse.json(previous)
    const tag: Schema['Tag'] = { ...term, type }
    catalog.tags.push(tag)
    return HttpResponse.json(tag, { status: 201 })
  }
  const previous = catalog.goals.find(same)
  if (previous) return HttpResponse.json(previous)
  catalog.goals.push(term)
  return HttpResponse.json(term, { status: 201 })
}

function listTerms(kind: Kind, request: Request, catalog: Catalog, getRole: GetRole) {
  if (!getRole(request))
    return mockProfileError(401, 'UNAUTHENTICATED', 'Необходимо войти в аккаунт')
  const params = new URL(request.url).searchParams
  const q = params.get('q')
  const type = params.get('type')
  const eventId = params.get('eventId')
  const limit = Number(params.get('limit') ?? 20)
  if (
    q === '' ||
    (q && [...q].length > 80) ||
    (type !== null && (kind !== 'tags' || (type !== 'INTEREST' && type !== 'SKILL'))) ||
    (eventId !== null && !uuidPattern.test(eventId)) ||
    !Number.isInteger(limit) ||
    limit < 1 ||
    limit > 100
  )
    return invalid()
  if (eventId && !eventExists(eventId))
    return mockProfileError(404, 'NOT_FOUND', 'Мероприятие не найдено')

  const cursor = params.get('cursor')
  // Cursors encode the filter tuple so they cannot be reused with a different search.
  const cursorFor = (index: number) =>
    btoa(encodeURIComponent(JSON.stringify([kind, q, type, eventId, index])))
  const items = (kind === 'tags' ? catalog.tags : catalog.goals).filter(
    (item) =>
      (item.scope === 'GLOBAL' || item.eventId === eventId) &&
      (!type || ('type' in item && item.type === type)) &&
      (!q || normalize(item.title).includes(normalize(q))),
  )
  const start = cursor === null ? 0 : items.findIndex((_, index) => cursorFor(index) === cursor)
  if (start < 0) return invalid()
  const end = start + limit
  return HttpResponse.json({
    items: items.slice(start, end),
    nextCursor: end < items.length ? cursorFor(end) : null,
  })
}

export function createCatalogHandlers(catalog: Catalog, getRole: GetRole) {
  return (['tags', 'goals'] as const).flatMap((kind) => [
    http.get(`/api/v1/${kind}`, ({ request }) => listTerms(kind, request, catalog, getRole)),
    http.post(`/api/v1/${kind}`, ({ request }) => createTerm(kind, request, catalog, getRole)),
  ])
}

export const catalogHandlers = createCatalogHandlers(mockCatalog, mockDemoRole)
