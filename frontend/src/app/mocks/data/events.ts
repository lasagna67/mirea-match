import type { EventDetail, EventPage } from '@/entities/event'

export const mockEvents: {
  items: EventDetail[]
  nextCursor: EventPage['nextCursor']
} = {
  items: [
    {
      eventId: '692eb923-518b-4b6a-9c44-71ac6727497e',
      title: 'Хакатон МИРЭА',
      description:
        'Университетский хакатон. Собери команду, разработай проект и представь своё решение экспертам.',
      date: '2027-01-20',
      isTag: false,
      updatedAt: '2027-01-01T00:00:00Z',
      organizer: {
        userId: 'd48b72dd-f191-4d2a-abb8-13213955e996',
        displayName: 'Студенческий совет',
        avatarUrl: null,
      },
      memberCount: 24,
      joined: false,
    },
    {
      eventId: '692eb923-518b-4b6a-9c44-71ac6727497f',
      title: 'IT-конференция',
      description:
        'Конференция для студентов, интересующихся разработкой и современными технологиями.',
      date: '2027-01-25',
      isTag: false,
      updatedAt: '2027-01-01T00:00:00Z',
      organizer: {
        userId: 'd48b72dd-f191-4d2a-abb8-13213955e996',
        displayName: 'Студенческий совет',
        avatarUrl: null,
      },
      memberCount: 48,
      joined: true,
    },
  ],
  nextCursor: null,
}

export const mockEventMembers = new Map<string, Map<string, string>>()
export const mockRejectedMembers = new Map<string, Set<string>>()
export const mockAutomaticEventTags = new Map<string, string>()
export const mockEventCreates = new Map<string, { body: string; event: EventDetail }>()

export function eventMembers(eventId: string) {
  let members = mockEventMembers.get(eventId)
  if (!members) {
    members = new Map()
    mockEventMembers.set(eventId, members)
  }
  return members
}
