import { apiClient } from '@/shared/api'

import type { EventDetail, EventListParams, EventPage } from '../model/types'

export const eventApi = {
  async getList(params: EventListParams = {}, signal?: AbortSignal): Promise<EventPage> {
    const { data } = await apiClient.get<EventPage>('/events', {
      params,
      signal,
    })

    return data
  },

  async getById(eventId: string, signal?: AbortSignal): Promise<EventDetail> {
    const { data } = await apiClient.get<EventDetail>(`/events/${encodeURIComponent(eventId)}`, {
      signal,
    })

    return data
  },
}
