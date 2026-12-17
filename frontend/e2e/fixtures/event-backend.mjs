import { randomUUID } from 'node:crypto'

const events = new Map()
const requests = new Map()
const chats = new Map()

export async function handleEvents(request, response, context) {
  const { pathname, searchParams, account, profiles, tags, parseBody, send, failure } = context
  const { method, headers } = request
  const chatMatch = /^\/api\/v1\/events\/([^/]+)\/members\/([^/]+)\/chat$/.exec(pathname)
  const rejectMatch = /^\/api\/v1\/events\/([^/]+)\/members\/([a-f0-9-]{36})$/i.exec(pathname)
  const match = /^\/api\/v1\/events(?:\/([^/]+)(\/members(?:\/me)?)?)?$/.exec(pathname)
  if (method === 'GET' && /^\/api\/v1\/chats(?:\/[^/]+(?:\/messages)?)?$/.test(pathname)) {
    const [, , , , chatId, resource] = pathname.split('/')
    const prefix = `${account.userId}/`
    const allowed = [...chats].flatMap(([pair, chat]) => {
      if (pair.startsWith(prefix)) return [chat]
      if (!pair.endsWith(`/${account.userId}`)) return []
      const organizer = pair.split('/')[0]
      return [
        {
          ...chat,
          participant: {
            userId: organizer,
            displayName: profiles.get(organizer)?.firstName ?? 'Организатор',
          },
        },
      ]
    })
    if (!chatId) send(response, 200, { items: allowed, nextCursor: null })
    else {
      const chat = allowed.find((item) => item.chatId === chatId)
      if (!chat) failure(response, 404, 'NOT_FOUND')
      else if (resource === 'messages')
        send(response, 200, { items: [], nextCursor: null, syncCursor: 'empty' })
      else send(response, 200, chat)
    }
    return true
  }
  if (!match && !chatMatch && !rejectMatch) return false

  const [, id, suffix] = match ?? chatMatch ?? rejectMatch
  const { userId, role, email } = account
  const cohort = email.replace(/^events-(teacher|student|admin)-/, '')
  const canManage = role === 'TEACHER' || role === 'ADMIN'
  const today = new Intl.DateTimeFormat('sv-SE', { timeZone: 'Europe/Moscow' }).format(new Date())
  const event = events.get(id)
  const active = event && event.data.date >= today
  const detail = ({ data, members }) => ({
    ...data,
    joined: members.has(userId),
    memberCount: members.size,
  })
  const paginate = (items) => {
    const cursor = searchParams.get('cursor')
    const filters = new URLSearchParams(searchParams)
    filters.delete('cursor')
    filters.delete('limit')
    filters.sort()
    const token = (offset) =>
      Buffer.from(JSON.stringify([userId, id, suffix, filters.toString(), offset])).toString(
        'base64url',
      )
    const start = cursor === null ? 0 : items.findIndex((_, offset) => token(offset) === cursor)
    const limit = Number(searchParams.get('limit') ?? 1)
    const end = start + limit
    if (start < 0 || !Number.isInteger(limit) || limit < 1 || limit > 100) return undefined
    return { items: items.slice(start, end), nextCursor: end < items.length ? token(end) : null }
  }

  const linkedTags = (ids = []) =>
    ids.map((tagId) => tags.find(({ id: termId }) => termId === tagId))
  if (chatMatch && method === 'POST') {
    if (!active || event.cohort !== cohort || !event.members.has(suffix))
      failure(response, 404, 'NOT_FOUND')
    else if (!canManage || event.data.organizer.userId !== userId)
      failure(response, 403, 'FORBIDDEN')
    else {
      const pair = `${userId}/${suffix}`
      const previous = chats.get(pair)
      const chat = previous ?? {
        chatId: randomUUID(),
        matchId: null,
        eventId: event.data.eventId,
        createdAt: new Date().toISOString(),
        participant: { userId: suffix, displayName: profiles.get(suffix)?.firstName ?? 'Студент' },
        lastMessage: null,
        unreadCount: 0,
        peerLastReadMessageId: null,
      }
      chats.set(pair, chat)
      send(response, previous ? 200 : 201, chat)
    }
  } else if (!id && method === 'GET') {
    const relation = searchParams.get('relation')
    const from = searchParams.get('dateFrom')
    const to = searchParams.get('dateTo')
    const tagIds = searchParams.getAll('tagId')
    const items = [...events.values()]
      .filter(
        (entry) =>
          entry.cohort === cohort &&
          entry.data.date >= today &&
          (relation !== 'joined' || entry.members.has(userId)) &&
          (relation !== 'created' || entry.data.organizer.userId === userId) &&
          (!from || entry.data.date >= from) &&
          (!to || entry.data.date < to) &&
          (!tagIds.length || entry.data.tags?.some(({ id }) => tagIds.includes(id))),
      )
      .map((entry) => {
        const { description, ...card } = detail(entry)
        return { ...card, summary: description.slice(0, 250) }
      })
      .sort((a, b) => a.date.localeCompare(b.date) || a.eventId.localeCompare(b.eventId))
    const page = paginate(items)
    if (page) send(response, 200, page)
    else failure(response, 400, 'BAD_REQUEST')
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
    if (
      !name ||
      !input.title ||
      !input.description ||
      !input.date ||
      input.date < today ||
      linkedTags(input.tagIds).some((tag) => !tag)
    ) {
      failure(response, 422, 'VALIDATION_ERROR')
      return true
    }
    const eventId = randomUUID()
    const { tagIds, ...fields } = input
    const created = {
      data: {
        ...fields,
        isTag: input.isTag ?? false,
        updatedAt: new Date().toISOString(),
        tags: linkedTags(tagIds),
        eventId,
        organizer: { userId, displayName: name, avatarUrl: null },
      },
      cohort,
      members: new Map(),
      rejected: new Set(),
    }
    events.set(eventId, created)
    const result = detail(created)
    if (key) requests.set(requestId, { body: JSON.stringify(input), result })
    send(response, 201, result, { Location: `/api/v1/events/${eventId}` })
  } else if (!active || event.cohort !== cohort) {
    failure(response, 404, 'NOT_FOUND')
  } else if (!suffix && method === 'GET') {
    send(response, 200, { ...detail(event), rejected: event.rejected.has(userId) })
  } else if (!suffix && method === 'DELETE') {
    if (!canManage || event.data.organizer.userId !== userId) failure(response, 403, 'FORBIDDEN')
    else {
      events.delete(id)
      send(response, 204)
    }
  } else if (!suffix && method === 'PATCH') {
    if (!canManage || event.data.organizer.userId !== userId) {
      failure(response, 403, 'FORBIDDEN')
      return true
    }
    const patch = await parseBody(request)
    if (!Object.keys(patch).length || linkedTags(patch.tagIds).some((tag) => !tag)) {
      failure(response, 422, 'VALIDATION_ERROR')
      return true
    }
    const { tagIds, ...fields } = patch
    Object.assign(
      event.data,
      fields,
      { updatedAt: new Date().toISOString() },
      tagIds ? { tags: linkedTags(tagIds) } : {},
    )
    send(response, 200, detail(event))
  } else if (suffix === '/members/me' && method === 'PUT') {
    if (role !== 'STUDENT') {
      failure(response, 403, 'FORBIDDEN')
      return true
    }
    if (event.rejected.has(userId)) {
      failure(response, 409, 'CONFLICT')
      return true
    }
    if (!event.members.has(userId)) event.members.set(userId, new Date().toISOString())
    send(response, 204)
  } else if (suffix === '/members/me' && method === 'DELETE') {
    if (role !== 'STUDENT') {
      failure(response, 403, 'FORBIDDEN')
      return true
    }
    event.members.delete(userId)
    send(response, 204)
  } else if (rejectMatch && method === 'DELETE') {
    if (role !== 'TEACHER' || event.data.organizer.userId !== userId)
      failure(response, 403, 'FORBIDDEN')
    else {
      if (event.members.delete(suffix)) event.rejected.add(suffix)
      send(response, 204)
    }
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
    const page = paginate(items)
    if (page) send(response, 200, page)
    else failure(response, 400, 'BAD_REQUEST')
  } else {
    return false
  }
  return true
}
