import { apiClient } from '@/shared/api'

import type { operations } from '@/shared/api'

import type { EventListParams, EventMemberParams } from '../model/types'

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

  async getMembers(
    eventId: operations['listEventMembers']['parameters']['path']['eventId'],
    params: EventMemberParams = {},
    signal?: AbortSignal,
  ) {
    const { data } = await apiClient.get<
      operations['listEventMembers']['responses'][200]['content']['application/json']
    >(`/events/${encodeURIComponent(eventId)}/members`, { params, signal })

    return data
  },

  async join(
    eventId: operations['joinEvent']['parameters']['path']['eventId'],
    signal?: AbortSignal,
  ): Promise<void> {
    await apiClient.put<void>(`/events/${encodeURIComponent(eventId)}/members/me`, undefined, {
      signal,
    })
  },

  async leave(
    eventId: operations['leaveEvent']['parameters']['path']['eventId'],
    signal?: AbortSignal,
  ): Promise<void> {
    await apiClient.delete<void>(`/events/${encodeURIComponent(eventId)}/members/me`, { signal })
  },

  async create(
    input: operations['createEvent']['requestBody']['content']['application/json'],
    role?: string,
    idempotencyKey?: string,
    signal?: AbortSignal,
  ) {
    const { data } = await apiClient.post<
      operations['createEvent']['responses'][201]['content']['application/json']
    >('/events', input, {
      headers: { 'X-Demo-Role': role, 'Idempotency-Key': idempotencyKey },
      signal,
    })

    return data
  },

  async update(
    eventId: operations['updateEvent']['parameters']['path']['eventId'],
    input: operations['updateEvent']['requestBody']['content']['application/json'],
    role?: string,
    signal?: AbortSignal,
  ) {
    const { data } = await apiClient.patch<
      operations['updateEvent']['responses'][200]['content']['application/json']
    >(`/events/${encodeURIComponent(eventId)}`, input, {
      headers: { 'X-Demo-Role': role },
      signal,
    })

    return data
  },
}
