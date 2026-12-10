import type { Profile } from '@/entities/profile'
import type { Role } from '@/entities/session'

export const mockProfiles: Record<Role, Omit<Profile, 'state'>> = {
  // student: {
  //   userId: 'demo-student',
  //   role: 'student',

  //   firstName: 'Алексей',
  //   lastName: 'Смирнов',
  //   institute: 'ИИТ',
  //   course: 3,
  //   academicGroup: 'ИКБО-12-24',
  //   email: 'student@example.com',

  //   bio: '',
  //   interests: [],
  //   skills: [],
  //   goals: [],
  //   photos: [],
  //   telegram: '',
  //   github: '',
  // },
  student: {
    userId: 'demo-student',
    role: 'student',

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

    photos: ['public/Scream.jpg'],

    telegram: '@demo_student',
    github: '',
  },

  teacher: {
    userId: 'demo-teacher',
    role: 'teacher',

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
    userId: 'demo-admin',
    role: 'admin',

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
