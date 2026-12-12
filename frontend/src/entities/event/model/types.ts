import type { components, paths } from '@/shared/api'

export type EventCard = components['schemas']['EventCard']

export type EventDetail = components['schemas']['EventDetail']

export type EventPage = components['schemas']['EventPage']

export type EventCreate = components['schemas']['EventCreate']

export type EventListParams = NonNullable<paths['/events']['get']['parameters']['query']>

export type EventPatch = components['schemas']['EventPatch']

export type EventMemberParams = NonNullable<
  paths['/events/{eventId}/members']['get']['parameters']['query']
>
