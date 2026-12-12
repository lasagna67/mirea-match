import { randomUUID } from 'node:crypto'
import { createServer } from 'node:http'

import { handleEvents } from './event-backend.mjs'
import { handleReports } from './report-backend.mjs'

const origin = 'http://localhost:4174'
const sessions = new Map()
const profiles = new Map()
const uploads = new Map()
const eventUsers = new Map()
const storageOrigin = 'http://127.0.0.1:4175'
const catalog = {
  tags: [{ id: 'cbd8e3dc-22a3-4f48-a0b5-d35b8b8dfc92', title: 'Go', scope: 'GLOBAL' }],
  goals: [{ id: 'cbd8e3dc-22a3-4f48-a0b5-d35b8b8dfc93', title: 'Найти команду', scope: 'GLOBAL' }],
}
const account = {
  userId: 'd48b72dd-f191-4d2a-abb8-13213955e996',
  email: 'browser-auth@example.test',
  roles: ['STUDENT'],
  profileState: 'COMPLETE',
}

function send(response, status, data, headers = {}) {
  response.writeHead(status, {
    'Cache-Control': 'no-store',
    'Content-Type': 'application/json',
    ...headers,
  })
  response.end(data === undefined ? undefined : JSON.stringify(data))
}

function cookie(name, value, path, maxAge) {
  return `${name}=${value}; Path=${path}; Max-Age=${maxAge}; HttpOnly; Secure; SameSite=Lax`
}

function accountState(user) {
  return { ...user, profileState: profiles.get(user.userId)?.state ?? user.profileState }
}

async function parseBody(request) {
  const chunks = []
  for await (const chunk of request) chunks.push(chunk)
  return JSON.parse(Buffer.concat(chunks).toString())
}

function issue(response, user = account) {
  const access = randomUUID()
  const refresh = randomUUID()
  const info = { account: accountState(user), csrfToken: randomUUID(), accessExpiresIn: 900 }
  const session = { access, refresh, info }
  sessions.set(access, session)
  sessions.set(refresh, session)
  send(response, 200, info, {
    'Set-Cookie': [
      cookie('matcher_session', access, '/api/v1', 900),
      cookie('matcher_refresh', refresh, '/api/v1/auth', 2592000),
    ],
  })
}

function remove(session) {
  if (session) {
    sessions.delete(session.access)
    sessions.delete(session.refresh)
  }
}

function failure(response, status, code) {
  send(response, status, { error: { code, message: code, requestId: 'browser-test' } })
}

createServer(async (request, response) => {
  const { method, url, headers } = request
  if (url.startsWith('/profile-media/')) {
    const { pathname, searchParams } = new URL(url, storageOrigin)
    const objectKey = pathname.slice('/profile-media/'.length)
    const item = uploads.get(objectKey)
    const cors = {
      'Access-Control-Allow-Origin': origin,
      'Access-Control-Allow-Methods': 'GET, PUT, OPTIONS',
    }
    if (method === 'OPTIONS' && headers.origin === origin) {
      response.writeHead(204, cors).end()
    } else if (method === 'GET' && item?.body) {
      response
        .writeHead(200, { 'Content-Type': 'image/png', 'Cache-Control': 'no-store' })
        .end(item.body)
    } else if (
      method === 'PUT' &&
      headers.origin === origin &&
      !headers.cookie &&
      !headers.authorization &&
      !headers['x-csrf-token'] &&
      !headers['x-demo-role'] &&
      !headers['content-type'] &&
      item?.signature === searchParams.get('signature') &&
      Number(headers['content-length']) === item?.size
    ) {
      const chunks = []
      for await (const chunk of request) chunks.push(chunk)
      item.body = Buffer.concat(chunks)
      response.writeHead(200, cors).end()
    } else response.writeHead(403, cors).end()
    return
  }
  if (url === '/health') {
    send(response, 200, { status: 'ok' })
    return
  }
  if (url.startsWith('/api/v1/auth/') && method === 'POST' && headers.origin !== origin) {
    failure(response, 403, 'FORBIDDEN')
    return
  }
  const cookies = new Map(headers.cookie?.split('; ').map((entry) => entry.split('=')))
  const access = cookies.get('matcher_session')
  const refresh = cookies.get('matcher_refresh')
  const accessSession = sessions.get(access)
  const refreshSession = sessions.get(refresh)

  if (method === 'POST' && url === '/api/v1/auth/login') {
    const body = await parseBody(request)
    const eventRole = /^events-(teacher|student|admin)-[a-z0-9-]+@example\.test$/.exec(
      body.email,
    )?.[1]
    const avatar = /^avatar-[a-z0-9-]+@example\.test$/.test(body.email)
    const onboarding = /^onboarding-[a-z0-9-]+@example\.test$/.test(body.email)
    if (
      (!onboarding && !avatar && !eventRole && body.email !== account.email) ||
      body.password !== 'browser-test-password'
    ) {
      failure(response, 401, 'UNAUTHENTICATED')
      return
    }
    if (eventRole) {
      let user = eventUsers.get(body.email)
      if (!user) {
        user = {
          ...account,
          email: body.email,
          userId: randomUUID(),
          roles: [eventRole.toUpperCase()],
        }
        eventUsers.set(body.email, user)
        profiles.set(user.userId, {
          state: 'COMPLETE',
          firstName: eventRole === 'student' ? 'Студент' : 'Организатор',
        })
      }
      issue(response, user)
      return
    }
    const user = onboarding
      ? { ...account, email: body.email, userId: randomUUID(), profileState: 'INCOMPLETE' }
      : avatar
        ? { ...account, email: body.email, userId: randomUUID() }
        : account
    if (avatar)
      profiles.set(user.userId, {
        userId: user.userId,
        state: 'COMPLETE',
        avatarUrl: null,
        firstName: 'Анна',
        lastName: 'Петрова',
        privacy: {
          discoveryEnabled: true,
          showAcademicGroup: false,
          profileAccess: 'MATCHES_ONLY',
        },
      })
    issue(response, user)
  } else if (
    method === 'GET' &&
    url === '/api/v1/me' &&
    accessSession &&
    accessSession.access === access
  ) {
    send(response, 200, {
      ...accessSession.info,
      account: accountState(accessSession.info.account),
    })
  } else if (
    method === 'POST' &&
    url === '/api/v1/auth/refresh' &&
    refreshSession &&
    refreshSession.refresh === refresh
  ) {
    remove(refreshSession)
    issue(response, refreshSession.info.account)
  } else if (method === 'POST' && url === '/api/v1/auth/logout' && (access || refresh)) {
    remove(accessSession)
    remove(refreshSession)
    send(response, 204, undefined, {
      'Set-Cookie': [
        cookie('matcher_session', '', '/api/v1', 0),
        cookie('matcher_refresh', '', '/api/v1/auth', 0),
      ],
    })
  } else if (accessSession && accessSession.access === access) {
    const { userId } = accessSession.info.account
    const { pathname, searchParams } = new URL(url, origin)
    if (
      method !== 'GET' &&
      (headers.origin !== origin || headers['x-csrf-token'] !== accessSession.info.csrfToken)
    ) {
      failure(response, 403, 'FORBIDDEN')
      return
    }
    const context = {
      pathname,
      searchParams,
      account: accessSession.info.account,
      profiles,
      parseBody,
      send,
      failure,
    }
    if (await handleEvents(request, response, context)) return
    if (await handleReports(request, response, context)) return
    const stored = profiles.get(userId)
    const empty = {
      userId,
      state: 'INCOMPLETE',
      avatarUrl: null,
      privacy: {
        discoveryEnabled: true,
        showAcademicGroup: false,
        profileAccess: 'MATCHES_ONLY',
      },
    }
    if (pathname === '/api/v1/me/profile/avatar/upload-url' && method === 'POST') {
      const { sizeBytes } = await parseBody(request)
      if (!Number.isInteger(sizeBytes) || sizeBytes < 1 || sizeBytes > 10485760) {
        failure(response, 422, 'VALIDATION_ERROR')
        return
      }
      const signature = randomUUID()
      const objectKey = `avatars/user-${userId}/${randomUUID()}`
      uploads.set(objectKey, { size: sizeBytes, signature })
      send(response, 200, {
        objectKey,
        uploadUrl: `${storageOrigin}/profile-media/${objectKey}?signature=${signature}`,
      })
    } else if (pathname === '/api/v1/me/profile/avatar' && method === 'PUT') {
      const { objectKey } = await parseBody(request)
      if (
        !stored ||
        !objectKey.startsWith(`avatars/user-${userId}/`) ||
        !uploads.get(objectKey)?.body
      ) {
        failure(response, 404, 'NOT_FOUND')
        return
      }
      stored.avatarUrl = `${storageOrigin}/profile-media/${objectKey}`
      send(response, 204)
    } else if (pathname === '/api/v1/me/profile/avatar' && method === 'DELETE' && stored) {
      stored.avatarUrl = null
      send(response, 204)
    } else if (pathname === '/api/v1/me/profile' && method === 'GET') {
      send(response, 200, stored ?? empty)
    } else if (pathname === '/api/v1/me/profile' && (method === 'PUT' || method === 'PATCH')) {
      if (!stored && method === 'PATCH') {
        failure(response, 404, 'NOT_FOUND')
        return
      }
      const next = { ...empty, ...stored, ...(await parseBody(request)) }
      if (next.firstName && next.lastName && next.institute && next.course && next.academicGroup) {
        next.state = 'COMPLETE'
      }
      profiles.set(userId, next)
      send(response, stored ? 200 : 201, next)
    } else if (pathname === '/api/v1/me/profile/privacy' && method === 'PATCH' && stored) {
      stored.privacy = { ...stored.privacy, ...(await parseBody(request)) }
      send(response, 200, stored.privacy)
    } else if (pathname === '/api/v1/tags' || pathname === '/api/v1/goals') {
      const items = pathname.endsWith('/tags') ? catalog.tags : catalog.goals
      if (method === 'GET') {
        if (searchParams.get('q') === '' || searchParams.get('cursor') === '') {
          failure(response, 400, 'BAD_REQUEST')
          return
        }
        const q = searchParams.get('q')?.toLowerCase() ?? ''
        const cursor = Number(searchParams.get('cursor') ?? 0)
        const limit = Number(searchParams.get('limit') ?? 20)
        const filtered = items.filter(({ title }) => title.toLowerCase().includes(q))
        const next = cursor + limit
        send(response, 200, {
          items: filtered.slice(cursor, next),
          nextCursor: next < filtered.length ? String(next) : null,
        })
      } else if (method === 'POST') {
        const { title, scope } = await parseBody(request)
        const previous = items.find((item) => item.title.toLowerCase() === title.toLowerCase())
        const item = previous ?? { id: randomUUID(), title, scope, origin: 'USER' }
        if (!previous) items.push(item)
        send(response, previous ? 200 : 201, item)
      } else failure(response, 404, 'NOT_FOUND')
    } else failure(response, 404, 'NOT_FOUND')
  } else {
    failure(response, 401, 'UNAUTHENTICATED')
  }
}).listen(4175, '127.0.0.1')
