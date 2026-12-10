import type { Candidate, Gender } from '@/entities/discovery'

import { mockEvents } from './events'

type MockCandidate = {
  profile: Candidate
  gender: Gender
  eventIds: string[]
}

const eventIds = mockEvents.items.map((event) => event.eventId)

export const mockCandidates: MockCandidate[] = [
  {
    profile: {
      userId: 'demo-alexander',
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
      userId: 'demo-anna',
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
      userId: 'demo-dmitry',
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
      userId: 'demo-maria',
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
