import { http } from 'msw'

import { readSearchParams } from '@/entities/discovery'
import type { components } from '@/shared/api'

import { mockCatalog } from '../data/catalog'
import { mockCandidates } from '../data/candidates'
import { eventMembers } from '../data/events'
import { mockPage } from '../data/page'
import { activeSwipe, findMatchByUserId } from '../data/swipes'
import { mockDemoRole, mockProfileError } from './catalog'
import { findActiveEvent } from './events'
import { demoProfile } from './profile'

export const discoveryHandlers = [
  http.get('/api/v1/discovery', ({ request }) => {
    const role = mockDemoRole(request)
    const own = demoProfile('student')
    if (role !== 'student' || own.state !== 'COMPLETE' || !own.privacy.discoveryEnabled) {
      return mockProfileError(403, 'FORBIDDEN', 'Поиск недоступен')
    }
    const url = new URL(request.url)
    const query = url.searchParams
    const filters = readSearchParams(query)
    const { mode, eventId, gender } = filters
    if (mode === 'EVENTS') {
      if (!eventId) return mockProfileError(422, 'VALIDATION_FAILED', 'Выберите мероприятие')
      if (!findActiveEvent(eventId))
        return mockProfileError(404, 'NOT_FOUND', 'Мероприятие не найдено')
      if (!eventMembers(eventId).has(own.userId))
        return mockProfileError(403, 'FORBIDDEN', 'Отметьте участие в мероприятии')
    }
    const tagIds = query.getAll('tagId')
    const goalIds = query.getAll('goalId')
    const tagType = mode === 'FRIENDS' ? 'INTEREST' : mode === 'TEAM' ? 'SKILL' : null
    if (
      tagIds.some((id) => !mockCatalog.tags.some((tag) => tag.id === id && tag.type === tagType)) ||
      goalIds.some((id) => !mockCatalog.goals.some((goal) => goal.id === id)) ||
      (query.has('gender') && !gender) ||
      ['tagId', 'goalId', 'course', 'institute'].some((key) => {
        const values = query.getAll(key)
        return values.length > 20 || new Set(values).size !== values.length || values.includes('')
      }) ||
      query.getAll('course').length !== filters.courses.length
    ) {
      return mockProfileError(422, 'VALIDATION_FAILED', 'Некорректные фильтры')
    }
    const ownIds = new Set(own.tagIds)
    const ranked = mockCandidates
      .filter(
        (candidate) =>
          candidate.complete !== false &&
          candidate.discoveryEnabled !== false &&
          candidate.profile.userId !== own.userId,
      )
      .map(({ profile, gender: candidateGender }) => {
        const tags = mockCatalog.tags.filter(
          (tag) =>
            tag.scope === 'GLOBAL' &&
            (tag.type === 'INTEREST' ? profile.interests : profile.skills).includes(tag.title),
        )
        return {
          userId: profile.userId,
          displayName: `${profile.firstName} ${profile.lastName}`,
          firstName: profile.firstName,
          lastName: profile.lastName,
          avatarUrl: profile.photos[0] ?? null,
          institute: profile.institute,
          ...(profile.course === null ? {} : { course: profile.course }),
          bio: profile.bio,
          gender: candidateGender,
          tags,
          goals: mockCatalog.goals.filter(
            (goal) => goal.scope === 'GLOBAL' && profile.goals.includes(goal.title),
          ),
          sharedTagIds: tags.filter((tag) => ownIds.has(tag.id)).map(({ id }) => id),
        } satisfies components['schemas']['ProfileCard'] & { gender: typeof candidateGender }
      })
      .filter(
        (profile) =>
          (!gender || profile.gender === gender) &&
          (!tagIds.length || profile.tags.some(({ id }) => tagIds.includes(id))) &&
          (!goalIds.length || profile.goals.some(({ id }) => goalIds.includes(id))) &&
          (!filters.institutes.length || filters.institutes.includes(profile.institute)) &&
          (!filters.courses.length || filters.courses.includes(String(profile.course))) &&
          (mode !== 'EVENTS' || eventMembers(eventId).has(profile.userId)),
      )
    function rank(profile: (typeof ranked)[number]) {
      if (mode === 'FRIENDS')
        return profile.tags.filter((tag) => tag.type === 'INTEREST' && ownIds.has(tag.id)).length
      if (mode === 'EVENTS')
        return Number(profile.goals.some(({ title }) => title === 'Найти компанию на мероприятие'))
      return 0
    }
    ranked.sort((a, b) => rank(b) - rank(a) || a.userId.localeCompare(b.userId))
    return mockPage(
      ranked,
      url,
      own.userId,
      ({ userId }) => userId,
      ({ userId }) => !activeSwipe(userId) && !findMatchByUserId(userId),
    )
  }),
]
