import { http, HttpResponse } from 'msw'

import { getProfileCompletion } from '@/entities/profile'
import type { Role } from '@/entities/session'
import type { components } from '@/shared/api'

import { mockCandidates } from '../data/candidates'
import { mockEvents } from '../data/events'
import { mockMatches } from '../data/swipes'
import { mockCatalog } from '../data/catalog'
import { mockProfiles } from '../data/profiles'
import { mockPrivacy } from '../data/settings'
import { mockDemoRole, mockProfileError } from './catalog'
import { profileMediaHandlers } from './profile-media'

type OwnProfile = components['schemas']['OwnProfile']

const endpoint = '/api/v1/me/profile'
const universityFields: OwnProfile['universityManagedFields'] = [
  'firstName',
  'lastName',
  'institute',
  'course',
  'academicGroup',
]
const editable = [
  'bio',
  'tagIds',
  'goalIds',
  'interestedEventIds',
  'gender',
  'telegram',
  'portfolioUrl',
]
const unauthorized = () => mockProfileError(401, 'UNAUTHENTICATED', 'Необходимо войти в аккаунт')
const invalid = () => mockProfileError(422, 'VALIDATION_FAILED', 'Некорректные данные анкеты')

const demoUserIds = {
  student: 'd48b72dd-f191-4d2a-abb8-13213955e996',
  teacher: 'd48b72dd-f191-4d2a-abb8-13213955e997',
  admin: 'd48b72dd-f191-4d2a-abb8-13213955e998',
} satisfies Record<Role, string>

function selectedIds(role: Role) {
  const profile = mockProfiles[role]
  return {
    tagIds:
      profile.tagIds ??
      mockCatalog.tags
        .filter(
          (tag) =>
            tag.scope === 'GLOBAL' &&
            (tag.type === 'INTEREST' ? profile.interests : profile.skills).includes(tag.title),
        )
        .map(({ id }) => id),
    goalIds:
      profile.goalIds ??
      mockCatalog.goals
        .filter((goal) => goal.scope === 'GLOBAL' && profile.goals.includes(goal.title))
        .map(({ id }) => id),
  }
}

export function demoProfile(role: Role): OwnProfile {
  const profile = mockProfiles[role]
  const photos = profile.photos.map((url, index) => {
    const id = profile.photoIds[index] ?? crypto.randomUUID()
    profile.photoIds[index] = id
    return { position: index + 1, id, url }
  })
  const ids = selectedIds(role)
  const tags = mockCatalog.tags.filter((tag) => ids.tagIds.includes(tag.id))
  const { isComplete } = getProfileCompletion({
    photos,
    bio: profile.bio,
    gender: profile.gender,
    tags,
  })
  return {
    userId: demoUserIds[role],
    firstName: profile.firstName,
    lastName: profile.lastName,
    institute: profile.institute,
    ...(profile.course === null ? {} : { course: profile.course }),
    ...(profile.academicGroup === null ? {} : { academicGroup: profile.academicGroup }),
    universityManagedFields: universityFields.filter((field) => profile[field] !== null),
    gender: profile.gender,
    bio: profile.bio,
    ...ids,
    interestedEventIds: profile.interestedEventIds ?? [],
    telegram: profile.telegram || null,
    portfolioUrl: profile.github || null,
    photos,
    avatarUrl: photos[0]?.url ?? null,
    resumeUrl: profile.resumeUrl,
    privacy: mockPrivacy[role],
    state: isComplete ? 'COMPLETE' : 'INCOMPLETE',
  }
}

function validIds(
  value: unknown,
  entries: readonly { id: string }[],
  limit: number,
): value is string[] {
  return (
    Array.isArray(value) &&
    value.length <= limit &&
    new Set(value).size === value.length &&
    value.every((id: unknown) => typeof id === 'string' && entries.some((entry) => entry.id === id))
  )
}

async function save(request: Request, replace: boolean) {
  const role = mockDemoRole(request)
  if (!role) return unauthorized()
  const raw: unknown = await request.json().catch(() => null)
  if (!raw || typeof raw !== 'object' || Array.isArray(raw)) return invalid()
  if (Object.keys(raw).some((key) => universityFields.some((field) => field === key))) {
    return mockProfileError(403, 'FORBIDDEN', 'Университетские поля доступны только для чтения')
  }
  if (!Object.keys(raw).length || Object.keys(raw).some((key) => !editable.includes(key)))
    return invalid()
  const previous = demoProfile(role)
  const next = {
    bio: 'bio' in raw ? raw.bio : replace ? '' : previous.bio,
    gender: 'gender' in raw ? raw.gender : replace ? undefined : previous.gender,
    tagIds: 'tagIds' in raw ? raw.tagIds : replace ? undefined : previous.tagIds,
    goalIds: 'goalIds' in raw ? raw.goalIds : replace ? undefined : previous.goalIds,
    telegram: 'telegram' in raw ? raw.telegram : replace ? null : previous.telegram,
    interestedEventIds:
      'interestedEventIds' in raw
        ? raw.interestedEventIds
        : replace
          ? []
          : previous.interestedEventIds,
    portfolioUrl: 'portfolioUrl' in raw ? raw.portfolioUrl : replace ? null : previous.portfolioUrl,
  }
  if (
    typeof next.bio !== 'string' ||
    [...next.bio].length > 1000 ||
    (next.gender !== 'MALE' &&
      next.gender !== 'FEMALE' &&
      (replace || 'gender' in raw || next.gender !== null)) ||
    !validIds(
      next.interestedEventIds,
      mockEvents.items.map(({ eventId }) => ({ id: eventId })),
      50,
    ) ||
    !validIds(next.tagIds, mockCatalog.tags, 10) ||
    !validIds(next.goalIds, mockCatalog.goals, 3) ||
    (next.telegram !== null &&
      (typeof next.telegram !== 'string' || !next.telegram || [...next.telegram].length > 128)) ||
    (next.portfolioUrl !== null &&
      (typeof next.portfolioUrl !== 'string' ||
        next.portfolioUrl.length > 2048 ||
        !/^https?:\/\//.test(next.portfolioUrl) ||
        !URL.canParse(next.portfolioUrl)))
  )
    return invalid()
  const tags = next.tagIds.flatMap((id) => mockCatalog.tags.filter((tag) => tag.id === id))
  const goals = next.goalIds.flatMap((id) => mockCatalog.goals.filter((goal) => goal.id === id))
  Object.assign(mockProfiles[role], {
    tagIds: next.tagIds,
    goalIds: next.goalIds,
    interestedEventIds: next.interestedEventIds,
    bio: next.bio,
    gender: next.gender,
    telegram: next.telegram ?? '',
    github: next.portfolioUrl ?? '',
    interests: tags.filter((tag) => tag.type === 'INTEREST').map(({ title }) => title),
    skills: tags.filter((tag) => tag.type === 'SKILL').map(({ title }) => title),
    goals: goals.map(({ title }) => title),
  })
  return HttpResponse.json(demoProfile(role))
}

const candidatePrivacy: OwnProfile['privacy'] = {
  discoveryEnabled: true,
  showAcademicGroup: false,
  profileAccess: 'MATCHES_ONLY',
}

const publicProfileHandler = http.get('/api/v1/profiles/:userId', ({ request, params }) => {
  const role = mockDemoRole(request)
  if (!role) return
  const targetRole = (['student', 'teacher', 'admin'] as const).find(
    (target) =>
      demoUserIds[target] === params.userId || mockProfiles[target].userId === params.userId,
  )
  if (targetRole) {
    const target = demoProfile(targetRole)
    const owner = role === targetRole
    if (!owner && (!target.privacy.discoveryEnabled || target.privacy.profileAccess !== 'LINKS')) {
      return mockProfileError(404, 'NOT_FOUND', 'Анкета недоступна')
    }
    return HttpResponse.json({
      userId: target.userId,
      displayName: [target.firstName, target.lastName].filter(Boolean).join(' '),
      avatarUrl: target.avatarUrl,
      institute: target.institute,
      course: target.course,
      ...(owner || target.privacy.showAcademicGroup ? { academicGroup: target.academicGroup } : {}),
      bio: target.bio,
      tags: mockCatalog.tags.filter(({ id }) => target.tagIds?.includes(id)),
      goals: mockCatalog.goals.filter(({ id }) => target.goalIds?.includes(id)),
      photos: target.photos,
      ...(owner
        ? {
            telegram: target.telegram,
            portfolioUrl: target.portfolioUrl,
            resumeUrl: target.resumeUrl,
          }
        : {}),
    } satisfies components['schemas']['PublicProfile'])
  }
  const candidate = mockCandidates.find(({ profile }) => profile.userId === params.userId)
  if (!candidate) return mockProfileError(404, 'NOT_FOUND', 'Анкета не найдена')
  const { profile, gender } = candidate
  const matched =
    role === 'student' &&
    [...mockMatches.values()].some(
      (match) => match.participant.userId === profile.userId && match.status === 'CONFIRMED',
    )
  // Demo candidates are discoverable to the student. Contacts are granted only by the match state.
  if (
    !matched &&
    (role !== 'student' ||
      !candidatePrivacy.discoveryEnabled ||
      candidate.discoveryEnabled === false ||
      candidate.complete === false)
  ) {
    return mockProfileError(404, 'NOT_FOUND', 'Анкета недоступна')
  }
  return HttpResponse.json({
    userId: profile.userId,
    displayName: `${profile.firstName} ${profile.lastName}`,
    avatarUrl: profile.photos[0] ?? null,
    institute: profile.institute,
    ...(profile.course === null ? {} : { course: profile.course }),
    bio: profile.bio,
    gender,
    tags: mockCatalog.tags.filter(
      (tag) =>
        tag.scope === 'GLOBAL' &&
        (tag.type === 'INTEREST' ? profile.interests : profile.skills).includes(tag.title),
    ),
    goals: mockCatalog.goals.filter(
      (goal) => goal.scope === 'GLOBAL' && profile.goals.includes(goal.title),
    ),
    photos: profile.photos.map((url, index) => ({
      url,
      position: index + 1,
      id: `d48b72dd-f191-4d2a-abb8-13213955e${100 + mockCandidates.indexOf(candidate) * 3 + index}`,
    })),
    ...(matched
      ? {
          telegram: `@${profile.userId.replaceAll('-', '_')}`,
          portfolioUrl: 'https://example.test/portfolio',
        }
      : {}),
  } satisfies components['schemas']['PublicProfile'])
})

export const profileHandlers = [
  publicProfileHandler,
  http.get(endpoint, ({ request }) => {
    const role = mockDemoRole(request)
    return role ? HttpResponse.json(demoProfile(role)) : unauthorized()
  }),
  http.put(endpoint, ({ request }) => save(request, true)),
  http.patch(endpoint, ({ request }) => save(request, false)),
  ...profileMediaHandlers,
]
