import { useDemoSessionStore } from '@/entities/session'

import { apiClient } from '@/shared/api'
import { env } from '@/shared/config/env'

import type { operations } from '@/shared/api'

import type { EventListParams, EventMemberParams } from '../model/types'

const demoHeaders = () => ({ 'X-Demo-Role': useDemoSessionStore.getState().role ?? undefined })

export const eventApi = {
  async getList(params: EventListParams = {}, signal?: AbortSignal) {
    const { data } = await apiClient.get<
      operations['listEvents']['responses'][200]['content']['application/json']
    >('/events', {
      params,
      headers: demoHeaders(),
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
      headers: demoHeaders(),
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
    >(`/events/${encodeURIComponent(eventId)}/members`, { params, signal, headers: demoHeaders() })

    return data
  },

  async join(
    eventId: operations['joinEvent']['parameters']['path']['eventId'],
    signal?: AbortSignal,
  ): Promise<void> {
    await apiClient.put<void>(`/events/${encodeURIComponent(eventId)}/members/me`, undefined, {
      headers: demoHeaders(),
      signal,
    })
  },

  async leave(
    eventId: operations['leaveEvent']['parameters']['path']['eventId'],
    signal?: AbortSignal,
  ): Promise<void> {
    await apiClient.delete<void>(`/events/${encodeURIComponent(eventId)}/members/me`, {
      signal,
      headers: demoHeaders(),
    })
  },

  async rejectMember(
    eventId: operations['rejectEventMember']['parameters']['path']['eventId'],
    studentId: operations['rejectEventMember']['parameters']['path']['studentId'],
    signal?: AbortSignal,
  ): Promise<void> {
    await apiClient.delete<void>(
      `/events/${encodeURIComponent(eventId)}/members/${encodeURIComponent(studentId)}`,
      { signal, headers: demoHeaders() },
    )
  },

  async create(
    input: operations['createEvent']['requestBody']['content']['application/json'],
    role?: string,
    idempotencyKey?: string,
    signal?: AbortSignal,
  ) {
    const body =
      env.apiMode === 'real'
        ? {
            title: input.title,
            description: input.description,
            date: input.date,
            tagIds: input.tagIds,
          }
        : input
    const { data } = await apiClient.post<
      operations['createEvent']['responses'][201]['content']['application/json']
    >('/events', body, {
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
    const body =
      env.apiMode === 'real'
        ? {
            title: input.title,
            description: input.description,
            date: input.date,
            tagIds: input.tagIds,
          }
        : input
    const { data } = await apiClient.patch<
      operations['updateEvent']['responses'][200]['content']['application/json']
    >(`/events/${encodeURIComponent(eventId)}`, body, {
      headers: { 'X-Demo-Role': role },
      signal,
    })

    return data
  },
  async remove(eventId: string, signal?: AbortSignal) {
    await apiClient.delete<void>(`/events/${encodeURIComponent(eventId)}`, {
      signal,
      headers: demoHeaders(),
    })
  },
  async openMemberChat(eventId: string, studentId: string, signal?: AbortSignal) {
    type Response =
      operations['createEventMemberChat']['responses'][200]['content']['application/json']
    return (
      await apiClient.post<Response>(
        `/events/${encodeURIComponent(eventId)}/members/${encodeURIComponent(studentId)}/chat`,
        undefined,
        { signal, headers: demoHeaders() },
      )
    ).data
  },
}
