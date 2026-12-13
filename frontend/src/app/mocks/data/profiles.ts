import type { Profile } from '@/entities/profile'
import type { components } from '@/shared/api'
import type { Role } from '@/entities/session'

export const mockProfiles: Record<
  Role,
  Omit<Profile, 'state'> & {
    gender: components['schemas']['Gender'] | null
    photoIds: string[]
    resumeUrl: string | null
    tagIds?: string[]
    goalIds?: string[]
    interestedEventIds?: string[]
  }
> = {
  student: {
    userId: 'd48b72dd-f191-4d2a-abb8-13213955e996',
    role: 'student',
    gender: 'MALE',
    photoIds: [],
    resumeUrl: null,

    firstName: 'Алексей',
    lastName: 'Смирнов',
    institute: 'ИИТ',
    course: 3,
    academicGroup: 'ИКБО-12-24',
    email: 'student@example.com',

    bio: 'Занимаюсь разработкой на Go и React. Люблю хакатоны и ищу команду для новых проектов.',

    interests: ['IT', 'Хакатоны', 'Музыка'],
    skills: ['Go', 'React', 'SQL', 'Docker'],
    goals: ['Найти друзей', 'Найти команду'],

    photos: ['/Scream.jpg'],

    telegram: '@demo_student',
    github: '',
  },

  teacher: {
    userId: 'd48b72dd-f191-4d2a-abb8-13213955e997',
    role: 'teacher',
    gender: 'MALE',
    photoIds: [],
    resumeUrl: null,

    firstName: 'Андрей',
    lastName: 'Волков',
    institute: 'ИИТ',
    course: null,
    academicGroup: null,
    email: 'teacher@example.com',

    bio: 'Преподаватель. Занимаюсь научными проектами и помогаю студентам развиваться.',

    interests: ['Наука', 'IT'],
    skills: ['Python', 'Machine Learning'],
    goals: [],

    photos: [],

    telegram: '',
    github: '',
  },

  admin: {
    userId: 'd48b72dd-f191-4d2a-abb8-13213955e998',
    role: 'admin',
    gender: 'FEMALE',
    photoIds: [],
    resumeUrl: null,

    firstName: 'Мария',
    lastName: 'Орлова',
    institute: 'РТУ МИРЭА',
    course: null,
    academicGroup: null,
    email: 'admin@example.com',

    bio: 'Организую университетские мероприятия.',

    interests: ['Дизайн', 'Хакатоны'],
    skills: ['Figma'],
    goals: [],

    photos: [],

    telegram: '',
    github: '',
  },
}
