import { randomUUID } from 'node:crypto'

const events = new Map()
const requests = new Map()

export async function handleEvents(request, response, context) {
  const { pathname, searchParams, account, profiles, parseBody, send, failure } = context
  const { method, headers } = request
  const match = /^\/api\/v1\/events(?:\/([^/]+)(\/members(?:\/me)?)?)?$/.exec(pathname)
  if (!match) return false

  const [, id, suffix] = match
  const { userId, roles, email } = account
  const cohort = email.replace(/^events-(teacher|student|admin)-/, '')
  const canManage = roles.includes('TEACHER') || roles.includes('ADMIN')
  const event = events.get(id)
  const detail = ({ data, members }) => ({
    ...data,
    joined: members.has(userId),
    memberCount: members.size,
  })
  const paginate = (items) => {
    const start = Number(searchParams.get('cursor') ?? 0)
    const limit = Number(searchParams.get('limit') ?? 1)
    const end = start + limit
    return { items: items.slice(start, end), nextCursor: end < items.length ? String(end) : null }
  }

  if (!id && method === 'GET') {
    const relation = searchParams.get('relation')
    const from = searchParams.get('dateFrom')
    const to = searchParams.get('dateTo')
    const items = [...events.values()]
      .filter(
        (entry) =>
          entry.cohort === cohort &&
          (relation !== 'joined' || entry.members.has(userId)) &&
          (relation !== 'created' || entry.data.organizer.userId === userId) &&
          (!from || entry.data.date >= from) &&
          (!to || entry.data.date < to),
      )
      .map((entry) => {
        const { description, ...card } = detail(entry)
        return { ...card, summary: description.slice(0, 250) }
      })
      .sort((a, b) => a.date.localeCompare(b.date) || a.eventId.localeCompare(b.eventId))
    send(response, 200, paginate(items))
  } else if (!id && method === 'POST') {
    if (!canManage) {
      failure(response, 403, 'FORBIDDEN')
      return true
    }
    const input = await parseBody(request)
    const key = headers['idempotency-key']
    const requestId = `${userId}/${key}`
    const previous = key && requests.get(requestId)
    if (previous) {
      if (previous.body === JSON.stringify(input)) send(response, 201, previous.result)
      else failure(response, 409, 'CONFLICT')
      return true
    }
    const name = profiles.get(userId)?.firstName
    if (!name || !input.title || !input.description || !input.date || input.tagIds?.length) {
      failure(response, 422, 'VALIDATION_ERROR')
      return true
    }
    const eventId = randomUUID()
    const created = {
      data: { ...input, eventId, organizer: { userId, displayName: name, avatarUrl: null } },
      cohort,
      members: new Map(),
    }
    events.set(eventId, created)
    const result = detail(created)
    if (key) requests.set(requestId, { body: JSON.stringify(input), result })
    send(response, 201, result, { Location: `/api/v1/events/${eventId}` })
  } else if (!event || event.cohort !== cohort) {
    failure(response, 404, 'NOT_FOUND')
  } else if (!suffix && method === 'GET') {
    send(response, 200, detail(event))
  } else if (!suffix && method === 'PATCH') {
    if (!canManage || event.data.organizer.userId !== userId) {
      failure(response, 403, 'FORBIDDEN')
      return true
    }
    const patch = await parseBody(request)
    if (!Object.keys(patch).length || patch.tagIds?.length) {
      failure(response, 422, 'VALIDATION_ERROR')
      return true
    }
    Object.assign(event.data, patch)
    send(response, 200, detail(event))
  } else if (suffix === '/members/me' && method === 'PUT') {
    if (!event.members.has(userId)) event.members.set(userId, new Date().toISOString())
    send(response, 204)
  } else if (suffix === '/members/me' && method === 'DELETE') {
    event.members.delete(userId)
    send(response, 204)
  } else if (suffix === '/members' && method === 'GET') {
    const items = [...event.members].flatMap(([memberId, joinedAt]) => {
      const profile = profiles.get(memberId)
      return profile?.firstName
        ? [
            {
              user: { userId: memberId, displayName: profile.firstName, avatarUrl: null },
              joinedAt,
            },
          ]
        : []
    })
    send(response, 200, paginate(items))
  } else {
    return false
  }
  return true
}
