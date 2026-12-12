import { randomUUID } from 'node:crypto'
import { createServer } from 'node:http'

const origin = 'http://localhost:4174'
const sessions = new Map()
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

function issue(response) {
  const access = randomUUID()
  const refresh = randomUUID()
  const info = { account, csrfToken: randomUUID(), accessExpiresIn: 900 }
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
    const chunks = []
    for await (const chunk of request) {
      chunks.push(chunk)
    }
    const body = JSON.parse(Buffer.concat(chunks).toString())
    if (body.email !== account.email || body.password !== 'browser-test-password') {
      failure(response, 401, 'UNAUTHENTICATED')
      return
    }
    issue(response)
  } else if (
    method === 'GET' &&
    url === '/api/v1/me' &&
    accessSession &&
    accessSession.access === access
  ) {
    send(response, 200, accessSession.info)
  } else if (
    method === 'POST' &&
    url === '/api/v1/auth/refresh' &&
    refreshSession &&
    refreshSession.refresh === refresh
  ) {
    remove(refreshSession)
    issue(response)
  } else if (method === 'POST' && url === '/api/v1/auth/logout' && (access || refresh)) {
    remove(accessSession)
    remove(refreshSession)
    send(response, 204, undefined, {
      'Set-Cookie': [
        cookie('matcher_session', '', '/api/v1', 0),
        cookie('matcher_refresh', '', '/api/v1/auth', 0),
      ],
    })
  } else {
    failure(response, 401, 'UNAUTHENTICATED')
  }
}).listen(4175, '127.0.0.1')
