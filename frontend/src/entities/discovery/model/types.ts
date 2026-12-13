export type SearchMode = 'FRIENDS' | 'TEAM' | 'EVENTS'

export type Gender = 'MALE' | 'FEMALE'

export type SearchFilters = {
  mode: SearchMode
  interests: string[]
  skills: string[]
  gender: Gender | ''
  eventId: string
  goalIds: string[]
  institutes: string[]
  courses: string[]
}

export type Candidate = {
  userId: string

  firstName: string
  lastName: string
  institute: string
  course: number | null

  bio: string
  photos: string[]
  interests: string[]
  skills: string[]
  tags?: string[]
  goals: string[]
}

export type DiscoveryPage = {
  items: Candidate[]
  nextCursor: string | null
}

export const searchModes = [
  {
    value: 'FRIENDS',
    label: 'Друзья',
    description: 'Находи людей с общими интересами.',
  },
  {
    value: 'TEAM',
    label: 'Команда',
    description: 'Собирай команду с нужными навыками.',
  },
  {
    value: 'EVENTS',
    label: 'События',
    description: 'Находи компанию на мероприятия.',
  },
] as const
