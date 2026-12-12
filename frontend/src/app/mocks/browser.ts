import { http, HttpResponse } from 'msw'
import { setupWorker } from 'msw/browser'

import { usesMockApi } from '@/shared/api'

import { handlers } from './handlers'
import { createPassthroughHandler } from './passthrough'

export const worker = setupWorker(
  createPassthroughHandler(),
  ...handlers,
  http.all(
    ({ request }) => usesMockApi(new URL(request.url), request.method),
    ({ request, requestId }) =>
      HttpResponse.json(
        {
          error: {
            code: 'MOCK_HANDLER_MISSING',
            message: `Нет MSW-обработчика для ${request.method} ${new URL(request.url).pathname}`,
            requestId,
          },
        },
        { status: 501 },
      ),
  ),
)
