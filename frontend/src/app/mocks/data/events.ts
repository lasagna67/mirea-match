import type { EventPage } from '@/entities/event'

export const mockEvents = {
  items: [
    {
      eventId: '692eb923-518b-4b6a-9c44-71ac6727497e',
      title: 'Хакатон МИРЭА',
      date: '2027-01-20',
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
      date: '2027-01-25',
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
} satisfies EventPage
