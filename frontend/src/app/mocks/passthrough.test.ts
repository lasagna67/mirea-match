import { expect, it } from 'vitest'

import { usesMockApi } from '@/shared/api'

import { createPassthroughHandler } from './passthrough'

const endpoint = { method: 'GET', path: /^\/api\/v1\/events\/[^/]+$/ } as const
const handler = createPassthroughHandler((url, method) =>
  usesMockApi(url, method, 'hybrid', [endpoint]),
)

function resolveRequest(path: string, method: string, headers?: HeadersInit) {
  return handler.run({
    request: new Request(new URL(path, window.location.origin), { method, headers }),
    requestId: 'routing-test',
  })
}

it('passes through only the selected method and path, ignoring query parameters', async () => {
  const result = await resolveRequest('/api/v1/events/example?limit=1', 'GET')
  expect(result?.response?.headers.get('x-msw-intention')).toBe('passthrough')

  const otherMethod = await resolveRequest('/api/v1/events/example', 'PATCH')
  const otherPath = await resolveRequest('/api/v1/events/example/members', 'GET')
  expect(otherMethod?.response).toBeUndefined()
  expect(otherPath?.response).toBeUndefined()
})

it('blocks a passthrough request that still contains demo identity', async () => {
  const result = await resolveRequest('/api/v1/events/example', 'GET', { 'X-Demo-Role': 'admin' })
  expect(result?.response?.type).toBe('error')
})
