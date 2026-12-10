import { delay, http, HttpResponse } from 'msw'

import type { Role } from '@/entities/session'

import type { Profile, ProfileDraft } from '@/entities/profile'

import { env } from '@/shared/config/env'

import { mockProfiles } from '../data/profiles'

import { getProfileCompletion } from '@/entities/profile'

import { mockPrivacy } from '../data/settings'

const mockConfig = {
  failGet: false,
  failPatch: false,
  delay: 500,
}

const endpoint = `${env.apiUrl.replace(/\/$/, '')}/me/profile`

function getRole(request: Request): Role | null {
  const role = request.headers.get('X-Demo-Role')

  if (role === 'student' || role === 'teacher' || role === 'admin') {
    return role
  }

  return null
}

function unauthorized() {
  return HttpResponse.json(
    {
      error: {
        code: 'UNAUTHENTICATED',
        message: 'Необходимо войти в аккаунт',
      },
    },
    { status: 401 },
  )
}

function getProfileResponse(role: Role): Profile {
  const profile = mockProfiles[role]

  const completion = getProfileCompletion(profile)

  return {
    ...profile,

    privacy: mockPrivacy[role],
    state: role !== 'student' || completion.isComplete ? 'COMPLETE' : 'INCOMPLETE',
  }
}

export const profileHandlers = [
  http.get(endpoint, async ({ request }) => {
    await delay(400)

    if (mockConfig.failGet) {
      return HttpResponse.json(
        {
          error: {
            code: 'SERVICE_UNAVAILABLE',
            message: 'Сервис профилей временно недоступен',
          },
        },
        { status: 503 },
      )
    }

    const role = getRole(request)

    if (!role) {
      return unauthorized()
    }

    return HttpResponse.json(getProfileResponse(role))
  }),

  http.patch(endpoint, async ({ request }) => {
    await delay(650)

    if (mockConfig.failPatch) {
      return HttpResponse.json(
        {
          error: {
            code: 'VALIDATION_FAILED',
            message: 'Ошибка сохранения профиля',
          },
        },
        { status: 422 },
      )
    }

    const role = getRole(request)

    if (!role) {
      return unauthorized()
    }

    const body = (await request.json()) as ProfileDraft

    if (role === 'student' && !getProfileCompletion(body).isComplete) {
      return HttpResponse.json(
        {
          error: {
            code: 'VALIDATION_FAILED',
            message: 'Заполните все обязательные поля профиля',
          },
        },
        { status: 422 },
      )
    }

    mockProfiles[role] = {
      ...mockProfiles[role],

      bio: body.bio,
      interests: body.interests,
      skills: body.skills,
      goals: body.goals,
      photos: body.photos,
      telegram: body.telegram,
      github: body.github,
    }

    return HttpResponse.json(getProfileResponse(role))
  }),
]
