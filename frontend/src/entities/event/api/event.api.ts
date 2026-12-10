import { apiClient } from '@/shared/api'

import { env } from '@/shared/config/env'

import type { EventCreate, EventDetail, EventListParams, EventPage } from '../model/types'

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

  async join(eventId: string): Promise<void> {
    await apiClient.put(`/events/${encodeURIComponent(eventId)}/members/me`)
  },

  async leave(eventId: string): Promise<void> {
    await apiClient.delete(`/events/${encodeURIComponent(eventId)}/members/me`)
  },

  async create(input: EventCreate, role: string): Promise<EventDetail> {
    const { data } = await apiClient.post<EventDetail>('/events', input, {
      headers: env.enableMocks ? { 'X-Demo-Role': role } : undefined,
    })

    return data
  },

  async update(eventId: string, input: EventCreate, role: string): Promise<EventDetail> {
    const { data } = await apiClient.patch<EventDetail>(
      `/events/${encodeURIComponent(eventId)}`,
      input,
      {
        headers: env.enableMocks ? { 'X-Demo-Role': role } : undefined,
      },
    )

    return data
  },
}
