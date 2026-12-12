import { http, HttpResponse, passthrough } from 'msw'

import { isApiRequest, usesMockApi } from '@/shared/api'

export function createPassthroughHandler(isMockRequest = usesMockApi) {
  return http.all(
    ({ request }) => {
      const url = new URL(request.url)
      return isApiRequest(url) && !isMockRequest(url, request.method)
    },
    ({ request }) => (request.headers.has('X-Demo-Role') ? HttpResponse.error() : passthrough()),
  )
}
