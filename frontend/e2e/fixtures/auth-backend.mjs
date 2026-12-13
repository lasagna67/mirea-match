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
const mediaProfiles = new Map()
const catalog = {
  tags: [
    { id: 'cbd8e3dc-22a3-4f48-a0b5-d35b8b8dfc92', title: 'Go', scope: 'GLOBAL', type: 'SKILL' },
    { id: 'cbd8e3dc-22a3-4f48-a0b5-d35b8b8dfc91', title: 'IT', scope: 'GLOBAL', type: 'INTEREST' },
  ],
  goals: [{ id: 'cbd8e3dc-22a3-4f48-a0b5-d35b8b8dfc93', title: 'Найти команду', scope: 'GLOBAL' }],
}

function profileState(profile) {
  return profile.gender &&
    profile.bio?.trim() &&
    profile.photos?.length &&
    catalog.tags.some((tag) => tag.type === 'INTEREST' && profile.tagIds?.includes(tag.id)) &&
    catalog.tags.some((tag) => tag.type === 'SKILL' && profile.tagIds?.includes(tag.id))
    ? 'COMPLETE'
    : 'INCOMPLETE'
}
const account = {
  userId: 'd48b72dd-f191-4d2a-abb8-13213955e996',
  email: 'browser-auth@example.test',
  role: 'STUDENT',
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
        .writeHead(200, { 'Content-Type': item.mime ?? 'image/png', 'Cache-Control': 'no-store' })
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
          role: eventRole.toUpperCase(),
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
      tags: catalog.tags,
      parseBody,
      send,
      failure,
    }
    if (await handleEvents(request, response, context)) return
    if (await handleReports(request, response, context)) return
    if (
      method === 'GET' &&
      ['/api/v1/discovery', '/api/v1/matches', '/api/v1/me/incoming-likes'].includes(pathname)
    ) {
      send(response, 200, { items: [], nextCursor: null })
      return
    }
    const stored = profiles.get(userId)
    const media = mediaProfiles.get(userId) ?? { photos: [], resumeUrl: null }
    const empty = {
      userId,
      state: 'INCOMPLETE',
      firstName: 'Анна',
      lastName: 'Петрова',
      institute: 'ИИТ',
      academicGroup: 'ИКБО-10-25',
      course: 2,
      universityManagedFields: ['firstName', 'lastName', 'institute', 'academicGroup', 'course'],
      gender: null,
      telegram: null,
      portfolioUrl: null,
      photos: [],
      resumeUrl: null,
      avatarUrl: null,
      privacy: {
        discoveryEnabled: true,
        showAcademicGroup: false,
        profileAccess: 'MATCHES_ONLY',
      },
    }
    const photoPath = /^\/api\/v1\/me\/profile\/photos\/(\d+)$/.exec(pathname)
    const avatarPath = pathname === '/api/v1/me/profile/avatar'
    const resumePath = pathname === '/api/v1/me/profile/resume'
    if (
      method === 'POST' &&
      [
        '/api/v1/me/profile/avatar/upload-url',
        '/api/v1/me/profile/photos/upload-url',
        '/api/v1/me/profile/resume/upload-url',
      ].includes(pathname)
    ) {
      const body = await parseBody(request)
      const { sizeBytes } = body
      const slot = pathname.includes('/resume/')
        ? 'resume'
        : pathname.includes('/avatar/')
          ? 1
          : body.position
      if (
        !Number.isInteger(sizeBytes) ||
        sizeBytes < 1 ||
        sizeBytes > 10485760 ||
        (slot !== 'resume' && (![1, 2, 3].includes(slot) || slot > media.photos.length + 1))
      ) {
        failure(response, 422, 'VALIDATION_ERROR')
        return
      }
      const signature = randomUUID()
      const objectKey = `${pathname.includes('/avatar/') ? 'avatars' : 'profile'}/user-${userId}/${randomUUID()}`
      uploads.set(objectKey, {
        size: sizeBytes,
        signature,
        userId,
        slot,
        mime: slot === 'resume' ? 'application/pdf' : 'image/png',
      })
      send(response, 200, {
        objectKey,
        uploadUrl: `${storageOrigin}/profile-media/${objectKey}?signature=${signature}`,
      })
    } else if (
      (avatarPath || photoPath || resumePath) &&
      (method === 'PUT' || method === 'DELETE')
    ) {
      const slot = resumePath ? 'resume' : avatarPath ? 1 : Number(photoPath[1])
      if (slot !== 'resume' && ![1, 2, 3].includes(slot)) {
        failure(response, 422, 'VALIDATION_ERROR')
        return
      }
      if (method === 'PUT') {
        const { objectKey } = await parseBody(request)
        const upload = uploads.get(objectKey)
        if (!upload?.body || upload.userId !== userId || upload.slot !== slot) {
          failure(response, 404, 'NOT_FOUND')
          return
        }
        if (slot !== 'resume' && slot > media.photos.length + 1) {
          failure(response, 422, 'VALIDATION_ERROR')
          return
        }
        const fileUrl = `${storageOrigin}/profile-media/${objectKey}`
        if (slot === 'resume') media.resumeUrl = fileUrl
        else media.photos[slot - 1] = { id: randomUUID(), position: slot, url: fileUrl }
      } else if (slot === 'resume') media.resumeUrl = null
      else
        media.photos = media.photos
          .filter((photo) => photo.position !== slot)
          .map((photo, index) => ({ ...photo, position: index + 1 }))
      mediaProfiles.set(userId, media)
      if (stored) {
        stored.avatarUrl = media.photos[0]?.url ?? null
        // Event/report fixture personas are pre-completed. Onboarding personas track the profile state.
        if (accessSession.info.account.email.startsWith('onboarding-')) {
          stored.state = profileState({ ...stored, ...media })
        }
      }
      send(response, 204)
    } else if (pathname === '/api/v1/me/profile' && method === 'GET') {
      send(response, 200, {
        ...empty,
        ...stored,
        ...media,
        avatarUrl: media.photos[0]?.url ?? stored?.avatarUrl ?? null,
      })
    } else if (pathname === '/api/v1/me/profile' && (method === 'PUT' || method === 'PATCH')) {
      if (!stored && method === 'PATCH') {
        failure(response, 404, 'NOT_FOUND')
        return
      }
      const body = await parseBody(request)
      if (Object.keys(body).some((key) => empty.universityManagedFields.includes(key))) {
        failure(response, 403, 'FORBIDDEN')
        return
      }
      const next = {
        ...empty,
        ...stored,
        ...(method === 'PUT' ? { bio: '', telegram: null, portfolioUrl: null } : {}),
        ...body,
        ...media,
      }
      next.state = profileState(next)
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
        const type = searchParams.get('type')
        const filtered = items.filter(
          (term) => (!type || term.type === type) && term.title.toLowerCase().includes(q),
        )
        const next = cursor + limit
        send(response, 200, {
          items: filtered.slice(cursor, next),
          nextCursor: next < filtered.length ? String(next) : null,
        })
      } else if (method === 'POST') {
        if (accessSession.info.account.role !== 'ADMIN') {
          failure(response, 403, 'FORBIDDEN')
          return
        }
        const { title, scope, type } = await parseBody(request)
        const tags = pathname.endsWith('/tags')
        if (tags && !['INTEREST', 'SKILL'].includes(type)) {
          failure(response, 422, 'VALIDATION_ERROR')
          return
        }
        const previous = items.find(
          (item) => item.title.toLowerCase() === title.toLowerCase() && item.type === type,
        )
        const item = previous ?? {
          id: randomUUID(),
          title,
          scope,
          origin: 'SYSTEM',
          ...(tags ? { type } : {}),
        }
        if (!previous) items.push(item)
        send(response, previous ? 200 : 201, item)
      } else failure(response, 404, 'NOT_FOUND')
    } else failure(response, 404, 'NOT_FOUND')
  } else {
    failure(response, 401, 'UNAUTHENTICATED')
  }
}).listen(4175, '127.0.0.1')
