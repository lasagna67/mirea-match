import type { Candidate, Gender } from '@/entities/discovery'

import { eventMembers, mockEvents } from './events'

type MockCandidate = {
  profile: Candidate
  gender: Gender
  eventIds: string[]
  complete?: boolean
  discoveryEnabled?: boolean
}

const eventIds = mockEvents.items.map((event) => event.eventId)

export const mockCandidates: MockCandidate[] = [
  {
    profile: {
      userId: '267c3894-75c8-5bb3-bda8-3b6f4d519f1b',
      firstName: 'Александр',
      lastName: 'Иванов',
      institute: 'ИИТ',
      course: 3,

      bio: 'Backend-разработчик. Люблю хакатоны и настольные игры.',

      photos: [],
      interests: ['IT', 'Хакатоны', 'Игры'],
      skills: ['Go', 'SQL', 'Docker'],
      goals: ['Найти команду'],
    },

    gender: 'MALE',
    eventIds: eventIds.slice(0, 1),
  },
  {
    profile: {
      userId: 'c3c60240-64a8-56df-bedd-f255e8d95141',
      firstName: 'Анна',
      lastName: 'Петрова',
      institute: 'ИИТ',
      course: 2,

      bio: 'Frontend-разработчик. Увлекаюсь дизайном и музыкой.',

      photos: [],
      interests: ['IT', 'Музыка', 'Дизайн'],
      skills: ['React', 'TypeScript', 'Figma'],
      goals: ['Найти друзей', 'Найти команду'],
    },

    gender: 'FEMALE',
    eventIds,
  },
  {
    profile: {
      userId: 'e4425621-b0dd-52c5-a6af-cebe3d814be3',
      firstName: 'Дмитрий',
      lastName: 'Волков',
      institute: 'ИИ',
      course: 4,

      bio: 'Занимаюсь машинным обучением и люблю спорт.',

      photos: [],
      interests: ['Наука', 'Спорт', 'IT'],
      skills: ['Python', 'SQL', 'Machine Learning'],
      goals: ['Найти команду'],
    },

    gender: 'MALE',
    eventIds: [],
  },
  {
    profile: {
      userId: '4cad705e-9abf-57f2-adc5-01b7d97d0a9e',
      firstName: 'Мария',
      lastName: 'Соколова',
      institute: 'ИИТ',
      course: 2,

      bio: 'Ищу компанию на университетские мероприятия.',

      photos: [],
      interests: ['Музыка', 'Кино', 'Хакатоны'],
      skills: ['Figma', 'React'],
      goals: ['Найти компанию на мероприятие'],
    },

    gender: 'FEMALE',
    eventIds,
  },
]

const joinedAt = '2027-01-01T00:00:00Z'
for (const candidate of mockCandidates) {
  for (const eventId of candidate.eventIds)
    eventMembers(eventId).set(candidate.profile.userId, joinedAt)
}
eventMembers(eventIds[1]).set('d48b72dd-f191-4d2a-abb8-13213955e996', joinedAt)
