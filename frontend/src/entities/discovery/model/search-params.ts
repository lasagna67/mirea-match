import type { SearchFilters, SearchMode } from './types'

export function getDefaultFilters(mode: SearchMode = 'FRIENDS'): SearchFilters {
  return {
    mode,
    interests: [],
    skills: [],
    gender: '',
    eventId: '',
    goalIds: [],
    institutes: [],
    courses: [],
  }
}

const isUuid = (value: string) => /^[\da-f]{8}(?:-[\da-f]{4}){3}-[\da-f]{12}$/i.test(value)

function normalizeValues(values: string[]) {
  return Array.from(new Set(values.map((value) => value.trim()).filter(Boolean))).sort()
}

export function readSearchParams(params: URLSearchParams): SearchFilters {
  const rawMode = params.get('mode')

  const mode: SearchMode = rawMode === 'TEAM' || rawMode === 'EVENTS' ? rawMode : 'FRIENDS'

  const filters = getDefaultFilters(mode)

  if (mode === 'FRIENDS') {
    filters.interests = normalizeValues(params.getAll('tagId')).filter(isUuid)

    const gender = params.get('gender')

    if (gender === 'MALE' || gender === 'FEMALE') {
      filters.gender = gender
    }
  }

  if (mode === 'TEAM') {
    filters.skills = normalizeValues(params.getAll('tagId')).filter(isUuid)
  }

  if (mode === 'EVENTS') {
    filters.eventId = params.get('eventId') ?? ''
    filters.interests = normalizeValues(params.getAll('tagId')).filter(isUuid)
  }

  filters.goalIds = normalizeValues(params.getAll('goalId')).filter(isUuid)
  filters.institutes = normalizeValues(params.getAll('institute'))
  filters.courses = normalizeValues(params.getAll('course')).filter((course) =>
    /^[1-6]$/.test(course),
  )
  return filters
}

export function writeSearchParams(filters: SearchFilters): URLSearchParams {
  const params = new URLSearchParams()

  params.set('mode', filters.mode)

  if (filters.mode !== 'TEAM') {
    normalizeValues(filters.interests).forEach((interest) => {
      params.append('tagId', interest)
    })

    if (filters.mode === 'FRIENDS' && filters.gender) {
      params.set('gender', filters.gender)
    }
  }

  if (filters.mode === 'TEAM') {
    normalizeValues(filters.skills).forEach((skill) => {
      params.append('tagId', skill)
    })
  }

  if (filters.mode === 'EVENTS' && filters.eventId) {
    params.set('eventId', filters.eventId)
  }

  for (const [key, values] of [
    ['goalId', filters.goalIds],
    ['institute', filters.institutes],
    ['course', filters.courses],
  ] as const) {
    normalizeValues(values).forEach((value) => params.append(key, value))
  }
  return params
}

export function getActiveFiltersCount(filters: SearchFilters) {
  const shared = filters.goalIds.length + filters.institutes.length + filters.courses.length
  switch (filters.mode) {
    case 'FRIENDS':
      return shared + filters.interests.length + Number(Boolean(filters.gender))

    case 'TEAM':
      return shared + filters.skills.length

    case 'EVENTS':
      return shared + Number(Boolean(filters.eventId)) + filters.interests.length
  }
}

export function getSearchPath(filters: SearchFilters) {
  return `/search?${writeSearchParams(filters)}`
}
