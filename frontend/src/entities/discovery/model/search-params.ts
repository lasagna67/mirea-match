import type { SearchFilters, SearchMode } from './types'

export function getDefaultFilters(mode: SearchMode = 'FRIENDS'): SearchFilters {
  return {
    mode,
    interests: [],
    skills: [],
    gender: '',
    eventId: '',
  }
}

function normalizeValues(values: string[]) {
  return Array.from(new Set(values.map((value) => value.trim()).filter(Boolean))).sort()
}

export function readSearchParams(params: URLSearchParams): SearchFilters {
  const rawMode = params.get('mode')

  const mode: SearchMode = rawMode === 'TEAM' || rawMode === 'EVENTS' ? rawMode : 'FRIENDS'

  const filters = getDefaultFilters(mode)

  if (mode === 'FRIENDS') {
    filters.interests = normalizeValues(params.getAll('interest'))

    const gender = params.get('gender')

    if (gender === 'MALE' || gender === 'FEMALE') {
      filters.gender = gender
    }
  }

  if (mode === 'TEAM') {
    filters.skills = normalizeValues(params.getAll('skill'))
  }

  if (mode === 'EVENTS') {
    filters.eventId = params.get('eventId') ?? ''
  }

  return filters
}

export function writeSearchParams(filters: SearchFilters): URLSearchParams {
  const params = new URLSearchParams()

  params.set('mode', filters.mode)

  if (filters.mode === 'FRIENDS') {
    normalizeValues(filters.interests).forEach((interest) => {
      params.append('interest', interest)
    })

    if (filters.gender) {
      params.set('gender', filters.gender)
    }
  }

  if (filters.mode === 'TEAM') {
    normalizeValues(filters.skills).forEach((skill) => {
      params.append('skill', skill)
    })
  }

  if (filters.mode === 'EVENTS' && filters.eventId) {
    params.set('eventId', filters.eventId)
  }

  return params
}

export function getActiveFiltersCount(filters: SearchFilters) {
  switch (filters.mode) {
    case 'FRIENDS':
      return filters.interests.length + Number(Boolean(filters.gender))

    case 'TEAM':
      return filters.skills.length

    case 'EVENTS':
      return Number(Boolean(filters.eventId))
  }
}

export function getSearchPath(filters: SearchFilters) {
  return `/search?${writeSearchParams(filters)}`
}
