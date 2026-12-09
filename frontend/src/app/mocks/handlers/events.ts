import { delay, http, HttpResponse } from 'msw'

import { mockEvents } from '../data/events'

export const eventHandlers = [
  http.get('/api/v1/events', async () => {
    await delay(500)

    return HttpResponse.json(mockEvents)
  }),
]
