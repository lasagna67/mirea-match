import { delay, http, HttpResponse } from 'msw'

import type { ProfileDraft } from '@/entities/profile'
import type { Role } from '@/entities/session'

import { env } from '@/shared/config/env'

import { mockProfiles } from '../data/profiles'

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

export const profileHandlers = [
  http.get(endpoint, async ({ request }) => {
    await delay(400)

    const role = getRole(request)

    if (!role) {
      return unauthorized()
    }

    return HttpResponse.json(mockProfiles[role])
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

    return HttpResponse.json(mockProfiles[role])
  }),
]
