import { apiClient } from '@/shared/api'

import type { operations } from '@/shared/api'

import type { EventListParams } from '../model/types'

export const eventApi = {
  async getList(params: EventListParams = {}, signal?: AbortSignal) {
    const { data } = await apiClient.get<
      operations['listEvents']['responses'][200]['content']['application/json']
    >('/events', {
      params,
      signal,
    })

    return data
  },

  async getById(
    eventId: operations['getEvent']['parameters']['path']['eventId'],
    signal?: AbortSignal,
  ) {
    const { data } = await apiClient.get<
      operations['getEvent']['responses'][200]['content']['application/json']
    >(`/events/${encodeURIComponent(eventId)}`, {
      signal,
    })

    return data
  },

  async join(eventId: operations['joinEvent']['parameters']['path']['eventId']): Promise<void> {
    await apiClient.put<void>(`/events/${encodeURIComponent(eventId)}/members/me`)
  },

  async leave(eventId: operations['leaveEvent']['parameters']['path']['eventId']): Promise<void> {
    await apiClient.delete<void>(`/events/${encodeURIComponent(eventId)}/members/me`)
  },

  async create(
    input: operations['createEvent']['requestBody']['content']['application/json'],
    role: string,
  ) {
    const { data } = await apiClient.post<
      operations['createEvent']['responses'][201]['content']['application/json']
    >('/events', input, {
      headers: { 'X-Demo-Role': role },
    })

    return data
  },

  async update(
    eventId: operations['updateEvent']['parameters']['path']['eventId'],
    input: operations['updateEvent']['requestBody']['content']['application/json'],
    role: string,
  ) {
    const { data } = await apiClient.patch<
      operations['updateEvent']['responses'][200]['content']['application/json']
    >(`/events/${encodeURIComponent(eventId)}`, input, {
      headers: { 'X-Demo-Role': role },
    })

    return data
  },
}
